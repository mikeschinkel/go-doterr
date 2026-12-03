package test

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mikeschinkel/go-cliutil"
	"github.com/mikeschinkel/go-doterr/cmd/sync-doterr/syncdoterr"
	"github.com/mikeschinkel/go-dt"
)

// sourceDoterr stands in for the canonical doterr.go: what matters to sync is
// its package line, which sync replaces in each copy it writes.
const sourceDoterr = "// doterr source\n\npackage doterr\n\nvar marker = 1\n"

func TestMain(m *testing.M) {
	// SyncDoterr shows paths with ~, which needs the home dir that RunCLI
	// sets up before calling it.
	err := dt.EnsureUserHomeDir()
	if err != nil {
		fmt.Fprintf(os.Stderr, "EnsureUserHomeDir: %v\n", err)
		os.Exit(1)
	}
	os.Exit(m.Run())
}

// bufWriter is a cliutil.Writer that collects everything written to it.
type bufWriter struct {
	out bytes.Buffer
}

var _ cliutil.Writer = (*bufWriter)(nil)

func (w *bufWriter) Printf(format string, args ...any) { _, _ = fmt.Fprintf(&w.out, format, args...) }
func (w *bufWriter) Errorf(format string, args ...any) { _, _ = fmt.Fprintf(&w.out, format, args...) }
func (w *bufWriter) Loud() cliutil.Writer              { return w }
func (w *bufWriter) V2() cliutil.Writer                { return w }
func (w *bufWriter) V3() cliutil.Writer                { return w }
func (w *bufWriter) Writer() io.Writer                 { return &w.out }
func (w *bufWriter) ErrWriter() io.Writer              { return &w.out }

// stubPrompter answers every prompt with answer and records the output
// written before the first prompt.
type stubPrompter struct {
	answer       bool
	writer       *bufWriter
	beforePrompt string
	prompted     bool
}

func (p *stubPrompter) Confirm(string) (bool, error) {
	p.prompted = true
	p.beforePrompt = p.writer.out.String()
	return p.answer, nil
}

// syncRun is one SyncDoterr run over a fixture tree.
type syncRun struct {
	root     dt.DirPath
	result   *syncdoterr.SyncResult
	err      error
	output   string
	prompter *stubPrompter
}

// writeFile writes content to rel under root, creating parent directories.
func writeFile(t *testing.T, root dt.DirPath, rel, content string) {
	t.Helper()
	path := filepath.Join(string(root), filepath.FromSlash(rel))
	err := os.MkdirAll(filepath.Dir(path), 0o755)
	if err != nil {
		t.Fatalf("mkdir for %s: %v", rel, err)
	}
	err = os.WriteFile(path, []byte(content), 0o644)
	if err != nil {
		t.Fatalf("write %s: %v", rel, err)
	}
}

// runSync builds a tree holding src/doterr.go plus files (relative path →
// content) under targets/, then syncs src into targets/.
func runSync(t *testing.T, answer bool, files map[string]string) *syncRun {
	t.Helper()

	root := dt.DirPath(t.TempDir())
	writeFile(t, root, "src/doterr.go", sourceDoterr)
	for name, content := range files {
		writeFile(t, root, "targets/"+name, content)
	}

	w := &bufWriter{}
	p := &stubPrompter{answer: answer, writer: w}
	run := &syncRun{root: root, prompter: p}
	run.result, run.err = syncdoterr.SyncDoterr(&syncdoterr.SyncArgs{
		SourceDir: dt.DirPathJoin(root, "src"),
		RootDir:   dt.DirPathJoin(root, "targets"),
		Writer:    w,
		Prompter:  p,
	})
	run.output = w.out.String()
	if run.err != nil {
		t.Fatalf("SyncDoterr failed: %v\noutput:\n%s", run.err, run.output)
	}
	return run
}

// read returns the content of a file under targets/.
func (r *syncRun) read(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(string(r.root), "targets", filepath.FromSlash(name)))
	if err != nil {
		t.Fatalf("read %s: %v", name, err)
	}
	return string(data)
}

// synced is what sync writes for package pkg.
func synced(pkg string) string {
	return strings.Replace(sourceDoterr, "package doterr", "package "+pkg, 1)
}

func goMod(module string) string {
	return "module " + module + "\n\ngo 1.27.0\n"
}

// TestSync_KeepsTargetPackageLineInNonIdentifierDir reproduces E-2730: an
// Endless worktree root named e-2730 that holds only go.mod and a doterr.go
// already declaring package secrets.
func TestSync_KeepsTargetPackageLineInNonIdentifierDir(t *testing.T) {
	run := runSync(t, true, map[string]string{
		"e-2730/go.mod":    goMod("github.com/example/go-secrets"),
		"e-2730/doterr.go": "package secrets\n",
	})

	if got := run.read(t, "e-2730/doterr.go"); got != synced("secrets") {
		t.Errorf("doterr.go = %q, want package secrets", got)
	}
	if strings.Contains(run.output, "e-2730'") || strings.Contains(run.output, "package e-2730") {
		t.Errorf("output mentions the directory name as a package:\n%s", run.output)
	}
	if strings.Contains(run.output, "WARNING") {
		t.Errorf("keeping the target's own package line should not warn:\n%s", run.output)
	}
	if run.result.Updated != 1 || run.result.Unresolved != 0 {
		t.Errorf("result = %+v, want Updated 1, Unresolved 0", *run.result)
	}
}

func TestSync_GuessesFromModulePathWhenNoPackageLine(t *testing.T) {
	run := runSync(t, true, map[string]string{
		"e-2730/go.mod":    goMod("github.com/example/go-secrets"),
		"e-2730/doterr.go": "// no package line\n",
	})

	if got := run.read(t, "e-2730/doterr.go"); got != synced("secrets") {
		t.Errorf("doterr.go = %q, want package secrets", got)
	}
	want := "(package secrets, guessed from import path github.com/example/go-secrets)"
	if !strings.Contains(run.prompter.beforePrompt, want) {
		t.Errorf("output before prompt lacks %q:\n%s", want, run.prompter.beforePrompt)
	}
	if !strings.Contains(run.prompter.beforePrompt, "edit the package line") {
		t.Errorf("guess warning does not say how to correct it:\n%s", run.prompter.beforePrompt)
	}
}

func TestSync_GuessSkipsMajorVersionElement(t *testing.T) {
	run := runSync(t, true, map[string]string{
		"mod/go.mod":           goMod("example.com/mod"),
		"mod/sub/v2/doterr.go": "// no package line\n",
	})

	if got := run.read(t, "mod/sub/v2/doterr.go"); got != synced("sub") {
		t.Errorf("doterr.go = %q, want package sub", got)
	}
	if !strings.Contains(run.output, "guessed from import path example.com/mod/sub/v2") {
		t.Errorf("output lacks the import path:\n%s", run.output)
	}
}

func TestSync_SkipsUnresolvableTargetAndWritesOthers(t *testing.T) {
	const unresolvable = "// no package line\n"
	run := runSync(t, true, map[string]string{
		"e-2730/doterr.go": unresolvable,
		"good/doterr.go":   "package good\n",
	})

	if got := run.read(t, "e-2730/doterr.go"); got != unresolvable {
		t.Errorf("unresolvable target was changed: %q", got)
	}
	if got := run.read(t, "good/doterr.go"); got != synced("good") {
		t.Errorf("good/doterr.go = %q, want package good", got)
	}
	if !strings.Contains(run.prompter.beforePrompt, "(will skip: ") ||
		!strings.Contains(run.prompter.beforePrompt, "no go.mod found") {
		t.Errorf("output before prompt does not mark the skip and its reason:\n%s", run.prompter.beforePrompt)
	}
	if run.result.Unresolved != 1 || run.result.Updated != 1 {
		t.Errorf("result = %+v, want Unresolved 1, Updated 1", *run.result)
	}
}

func TestSync_RefusesGuessThatIsNotAnIdentifier(t *testing.T) {
	const unresolvable = "// no package line\n"
	run := runSync(t, true, map[string]string{
		"m/go.mod":    goMod("example.com/123"),
		"m/doterr.go": unresolvable,
	})

	if got := run.read(t, "m/doterr.go"); got != unresolvable {
		t.Errorf("target was changed: %q", got)
	}
	if !strings.Contains(run.output, "not a valid Go identifier") {
		t.Errorf("output lacks the refusal reason:\n%s", run.output)
	}
	if run.prompter.prompted {
		t.Errorf("prompted although no target could be updated")
	}
	if run.result.Unresolved != 1 {
		t.Errorf("Unresolved = %d, want 1", run.result.Unresolved)
	}
}

func TestSync_SiblingPackageOverridesTargetLine(t *testing.T) {
	run := runSync(t, true, map[string]string{
		"p/foo.go":    "package foo\n",
		"p/doterr.go": "package bar\n",
	})

	if got := run.read(t, "p/doterr.go"); got != synced("foo") {
		t.Errorf("doterr.go = %q, want package foo", got)
	}
}

func TestSync_IgnoresTestPackageSibling(t *testing.T) {
	run := runSync(t, true, map[string]string{
		"p/foo_test.go": "package foo_test\n",
		"p/doterr.go":   "package foo\n",
	})

	if got := run.read(t, "p/doterr.go"); got != synced("foo") {
		t.Errorf("doterr.go = %q, want package foo", got)
	}
}

func TestSync_DecliningWritesNothing(t *testing.T) {
	const original = "// no package line\n"
	run := runSync(t, false, map[string]string{
		"e-2730/go.mod":    goMod("github.com/example/go-secrets"),
		"e-2730/doterr.go": original,
	})

	if got := run.read(t, "e-2730/doterr.go"); got != original {
		t.Errorf("declined run changed doterr.go: %q", got)
	}
	if !run.result.Cancelled || run.result.Updated != 0 {
		t.Errorf("result = %+v, want Cancelled with no updates", *run.result)
	}
}
