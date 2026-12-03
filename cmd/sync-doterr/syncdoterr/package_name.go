package syncdoterr

import (
	"bufio"
	"errors"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/mikeschinkel/go-dt"
	"golang.org/x/mod/modfile"
)

// ErrNoGoModFound reports that no go.mod was found in or above a target's
// directory, so its package name cannot be guessed from an import path.
var ErrNoGoModFound = errors.New("no go.mod found in or above its directory")

// ErrInvalidPackageGuess reports that the package name guessed from a target's
// import path is not a valid Go identifier.
var ErrInvalidPackageGuess = errors.New("package name guessed from import path is not a valid Go identifier")

const goModFilename = "go.mod"

// packageNameSource says where a resolved package name came from.
type packageNameSource int

const (
	pkgNameUnresolved packageNameSource = iota
	pkgNameFromSibling
	pkgNameFromTarget
	pkgNameGuessed
)

// packageName is the package name resolved for one target doterr.go, or the
// reason none could be resolved.
type packageName struct {
	Name       string
	Source     packageNameSource
	ImportPath string // set when the name was guessed, or a guess was refused
	Refusal    error  // set when Source is pkgNameUnresolved
}

// resolvePackageName works out the package line to write into dotErrFile. It
// tries, in order: a package declared by another non-test .go file in the same
// directory; the package line already in dotErrFile; and a guess from the
// directory's import path. When none yields a valid identifier, it returns a
// packageName carrying a Refusal. A non-nil err is an I/O failure.
func resolvePackageName(dotErrFile dt.Filepath) (pn packageName, err error) {
	var name string
	var ok bool

	name, ok, err = packageNameFromSiblings(dotErrFile)
	if err != nil {
		goto end
	}
	if ok {
		pn = packageName{Name: name, Source: pkgNameFromSibling}
		goto end
	}

	name, ok, err = packageNameFromFile(dotErrFile)
	if err != nil {
		goto end
	}
	if ok {
		pn = packageName{Name: name, Source: pkgNameFromTarget}
		goto end
	}

	pn, err = guessPackageNameForDir(dotErrFile.Dir())

end:
	return pn, err
}

// packageNameFromSiblings returns the first package name declared by a .go file
// in dotErrFile's directory other than dotErrFile itself, skipping _test
// packages.
func packageNameFromSiblings(dotErrFile dt.Filepath) (name string, ok bool, err error) {
	var entries []os.DirEntry
	var entry os.DirEntry
	var entryFilename dt.Filename
	var candidate string

	dir := dotErrFile.Dir()
	entries, err = dir.ReadDir()
	if err != nil {
		goto end
	}

	for _, entry = range entries {
		if entry.IsDir() {
			continue
		}
		entryFilename = dt.Filename(entry.Name())
		if entryFilename.Ext() != GoFileExt {
			continue
		}
		if entryFilename == dotErrFile.Base() {
			continue
		}

		candidate, ok, err = packageNameFromFile(dt.FilepathJoin(dir, entryFilename))
		if err != nil {
			goto end
		}
		if !ok {
			continue
		}
		if strings.HasSuffix(candidate, "_test") {
			ok = false
			continue
		}

		name = candidate
		goto end
	}

end:
	return name, ok, err
}

// guessPackageNameForDir guesses dir's package name from its import path: the
// module path of the nearest go.mod in or above dir, joined with dir's path
// relative to that go.mod.
func guessPackageNameForDir(dir dt.DirPath) (pn packageName, err error) {
	var absDir string
	var modDir string
	var modulePath string
	var rel string

	absDir, err = filepath.Abs(string(dir))
	if err != nil {
		goto end
	}

	modDir, modulePath, err = findModule(absDir)
	if err != nil {
		goto end
	}
	if modDir == "" {
		pn = packageName{Refusal: ErrNoGoModFound}
		goto end
	}

	rel, err = filepath.Rel(modDir, absDir)
	if err != nil {
		goto end
	}

	pn.ImportPath = modulePath
	if rel != "." {
		pn.ImportPath = modulePath + "/" + filepath.ToSlash(rel)
	}

	pn.Name = assumedPackageName(pn.ImportPath)
	if !isIdent(pn.Name) {
		pn.Name = ""
		pn.Refusal = ErrInvalidPackageGuess
		goto end
	}
	pn.Source = pkgNameGuessed

end:
	return pn, err
}

// findModule walks up from absDir to the nearest directory holding a go.mod
// that declares a module path. It returns an empty modDir when there is none.
func findModule(absDir string) (modDir string, modulePath string, err error) {
	var data []byte
	var parent string

	dir := absDir
	for {
		data, err = os.ReadFile(filepath.Join(dir, goModFilename))
		switch {
		case err == nil:
			modulePath = modfile.ModulePath(data)
			if modulePath != "" {
				modDir = dir
				goto end
			}
		case errors.Is(err, os.ErrNotExist):
			err = nil
		default:
			goto end
		}

		parent = filepath.Dir(dir)
		if parent == dir {
			goto end
		}
		dir = parent
	}

end:
	return modDir, modulePath, err
}

// assumedPackageName returns the package name conventionally assumed for an
// import path, by the same rule goimports uses: the last element, or the one
// before it when the last is a major version (v2, v3, ...); then without a
// "go-" prefix; then cut at the first character that cannot appear in an
// identifier. The result may still not be a valid identifier.
func assumedPackageName(importPath string) (name string) {
	var i int

	name = path.Base(importPath)
	if isMajorVersionElement(name) {
		dir := path.Dir(importPath)
		if dir != "." {
			name = path.Base(dir)
		}
	}

	name = strings.TrimPrefix(name, "go-")

	for i = 0; i < len(name); i++ {
		if !isIdentPart(name[i]) {
			name = name[:i]
			break
		}
	}

	return name
}

// isMajorVersionElement reports whether elem is "v" followed by one or more
// decimal digits.
func isMajorVersionElement(elem string) (ok bool) {
	var i int

	if len(elem) < 2 || elem[0] != 'v' {
		goto end
	}
	for i = 1; i < len(elem); i++ {
		if elem[i] < '0' || elem[i] > '9' {
			goto end
		}
	}
	ok = true

end:
	return ok
}

func packageNameFromFile(goFile dt.Filepath) (name string, ok bool, err error) {
	var file *os.File
	var scanner *bufio.Scanner
	var line string
	var fields []string
	var closeErr error

	file, err = goFile.Open()
	if err != nil {
		goto end
	}

	scanner = bufio.NewScanner(file)
	for scanner.Scan() {
		line = strings.TrimSpace(scanner.Text())
		if !strings.HasPrefix(line, "package ") {
			continue
		}

		fields = strings.Fields(line)
		if len(fields) != 2 {
			continue
		}
		if fields[0] != "package" {
			continue
		}
		if !isIdent(fields[1]) {
			continue
		}

		name = fields[1]
		ok = true
		goto end
	}

	err = scanner.Err()

end:
	if file != nil {
		closeErr = file.Close()
		if closeErr != nil && err == nil {
			err = closeErr
		}
	}
	return name, ok, err
}

func isIdent(s string) (ok bool) {
	var i int
	var b byte

	if s == "" {
		goto end
	}

	b = s[0]
	if !isIdentStart(b) {
		goto end
	}

	for i = 1; i < len(s); i++ {
		b = s[i]
		if !isIdentPart(b) {
			goto end
		}
	}

	ok = true

end:
	return ok
}

func isIdentStart(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || b == '_'
}

func isIdentPart(b byte) bool {
	return isIdentStart(b) || (b >= '0' && b <= '9')
}
