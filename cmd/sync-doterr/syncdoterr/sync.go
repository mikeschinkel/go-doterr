package syncdoterr

import (
	"bytes"
	"fmt"
	"os"
	"sort"

	"github.com/mikeschinkel/go-cliutil"
	"github.com/mikeschinkel/go-dt"
)

type SyncArgs struct {
	SourceDir dt.DirPath
	RootDir   dt.DirPath
	Writer    cliutil.Writer
	Prompter  Prompter
}

type SyncResult struct {
	Updated   int
	Skipped   int
	Cancelled bool
	Targets   int

	// Unresolved counts targets left unchanged because no package name could
	// be determined for them.
	Unresolved int
}

func SyncDoterr(args *SyncArgs) (result *SyncResult, err error) {
	var sourceFile dt.Filepath
	var sourceExists bool
	var rootExists bool
	var targets []dt.Filepath
	var resolved []resolvedTarget
	var writable []resolvedTarget
	var confirm bool
	var kvs []ErrKV

	if args == nil {
		panic("Missing SyncArgs")
	}
	if args.Writer == nil {
		panic("Missing SyncArgs.Writer")
	}
	if args.Prompter == nil {
		panic("Missing SyncArgs.Prompter")
	}

	sourceFile = dt.FilepathJoin(args.SourceDir, DotErrFilename)
	kvs = AppendKV(kvs, func() ErrKV {
		return AnyKV("doterr_file", toTilde(sourceFile))
	})

	sourceExists, err = sourceFile.Exists()
	if err != nil {
		err = NewErr(ErrSync, ErrSource, err)
		goto end
	}
	if !sourceExists {
		err = NewErr(ErrSource, dt.ErrFileNotExist)
		goto end
	}

	kvs = AppendKV(kvs, func() ErrKV {
		return AnyKV("target_dir", toTilde(args.RootDir))
	})
	rootExists, err = args.RootDir.Exists()
	if err != nil {
		err = NewErr(ErrTarget, err)
		goto end
	}
	if !rootExists {
		err = NewErr(ErrTarget, dt.ErrDirNotExist)
		goto end
	}

	args.Writer.Printf("\nScanning %s for %s files...\n",
		toTilde(args.RootDir),
		DotErrFilename,
	)
	targets, err = scanTargets(args.RootDir, sourceFile)
	if err != nil {
		err = NewErr(ErrScan, err)
		goto end
	}

	result = &SyncResult{
		Targets: len(targets),
	}

	if len(targets) == 0 {
		args.Writer.Printf("No doterr.go files found under %s\n", args.RootDir)
		goto end
	}

	resolved, err = resolveTargets(targets)
	if err != nil {
		goto end
	}

	args.Writer.Printf("\nSource file:\n  %s\n", toTilde(sourceFile))
	args.Writer.Printf("\nTarget files (%d):\n", len(targets))
	for _, rt := range resolved {
		args.Writer.Printf("  %s  %s\n", toTilde(rt.Target), rt.describe())
		if rt.Package.Source == pkgNameUnresolved {
			result.Unresolved++
			continue
		}
		writable = append(writable, rt)
	}

	for _, rt := range resolved {
		switch rt.Package.Source {
		case pkgNameGuessed:
			warning(args.Writer, "Guessed 'package %s' for %s from import path %s.\n\t- If that is wrong, edit the package line in that file; sync keeps it from then on.",
				rt.Package.Name,
				toTilde(rt.Target),
				rt.Package.ImportPath,
			)
		case pkgNameUnresolved:
			warning(args.Writer, "Will not update %s:\n\t- REASON: %s.\n\t- FIX:    add a 'package <name>' line to that file, then sync again.",
				toTilde(rt.Target),
				rt.refusalReason(),
			)
		default:
		}
	}

	if len(writable) == 0 {
		args.Writer.Printf("\nNo target files can be updated.\n")
		goto end
	}

	confirm, err = args.Prompter.Confirm(fmt.Sprintf("\nUpdate the %d file(s) not marked 'will skip'? (y/N): ", len(writable)))
	if err != nil {
		err = NewErr(ErrPrompt, err)
		goto end
	}
	if !confirm {
		args.Writer.Printf("Cancelled.\n\n")
		result.Cancelled = true
		goto end
	}

	result.Updated, result.Skipped, err = updateTargets(&updateArgs{
		SourceFile: sourceFile,
		Targets:    writable,
		Writer:     args.Writer,
	})
	if err != nil {
		goto end
	}

end:
	if err != nil {
		err = WithErr(err, ErrSync, kvs)
	}
	return result, err
}

func scanTargets(rootDir dt.DirPath, sourceFile dt.Filepath) (targets []dt.Filepath, err error) {
	var entry dt.DirEntry
	var entryErr error
	var file dt.Filepath
	var sourceAbs dt.Filepath
	var targetAbs dt.Filepath

	sourceAbs, err = sourceFile.Abs()
	if err != nil {
		goto end
	}

	for entry, entryErr = range rootDir.WalkFiles() {
		if entryErr != nil {
			err = entryErr
			goto end
		}

		if entry.Filename() != DotErrFilename {
			continue
		}

		file = entry.Filepath()
		targetAbs, err = file.Abs()
		if err != nil {
			goto end
		}

		if targetAbs == sourceAbs {
			continue
		}

		targets = append(targets, file)
	}

	sort.Slice(targets, func(i, j int) bool {
		return string(targets[i]) < string(targets[j])
	})

end:
	return targets, err
}

func updateTargets(args *updateArgs) (updated, skipped int, err error) {
	var sourceData []byte
	var targetData []byte
	var target dt.Filepath
	var pkgName string
	var transformed []byte
	var info os.FileInfo

	sourceData, err = args.SourceFile.ReadFile()
	if err != nil {
		err = NewErr(ErrSource,
			"path", args.SourceFile,
			err,
		)
		goto end
	}

	for _, rt := range args.Targets {
		var perm os.FileMode

		target = rt.Target
		pkgName = rt.Package.Name

		transformed, err = replacePackageLine(sourceData, pkgName)
		if err != nil {
			err = NewErr(ErrSource,
				"path", args.SourceFile,
				err,
			)
			goto end
		}

		targetData, err = target.ReadFile()
		if err != nil {
			warning(args.Writer, "Could not read target %s", toTilde(target))
			err = nil
		}

		if bytes.Equal(transformed, targetData) {
			args.Writer.Printf("\n  %s skipped", toTilde(target))
			skipped++
			continue
		}

		info, err = target.Stat()
		switch {
		case err != nil:
			warning(args.Writer, "Could not stat target %s", toTilde(target))
			perm = os.ModePerm
		default:
			perm = info.Mode().Perm()
		}

		err = target.WriteFile(transformed, perm)
		if err != nil {
			err = NewErr(ErrTarget,
				"path", target,
				err,
			)
			goto end
		}

		args.Writer.Printf("\n  %s updated", toTilde(target))

		updated++
	}

end:
	return updated, skipped, err
}

type updateArgs struct {
	SourceFile dt.Filepath
	Targets    []resolvedTarget
	Writer     cliutil.Writer
}

// resolvedTarget pairs a target doterr.go with the package name resolved for
// it, or the reason none was.
type resolvedTarget struct {
	Target  dt.Filepath
	Package packageName
}

// resolveTargets resolves every target's package name. It fails only on an
// I/O error; a target whose name cannot be determined is returned unresolved.
func resolveTargets(targets []dt.Filepath) (resolved []resolvedTarget, err error) {
	var pn packageName

	resolved = make([]resolvedTarget, 0, len(targets))
	for _, target := range targets {
		pn, err = resolvePackageName(target)
		if err != nil {
			err = NewErr(ErrPackageName,
				"doterr_file", toTilde(target),
				err,
			)
			goto end
		}
		resolved = append(resolved, resolvedTarget{Target: target, Package: pn})
	}

end:
	return resolved, err
}

// describe returns how the target list shows this target's package name.
func (rt resolvedTarget) describe() (s string) {
	switch rt.Package.Source {
	case pkgNameGuessed:
		s = fmt.Sprintf("(package %s, guessed from import path %s)", rt.Package.Name, rt.Package.ImportPath)
	case pkgNameUnresolved:
		s = fmt.Sprintf("(will skip: %s)", rt.refusalReason())
	default:
		s = fmt.Sprintf("(package %s)", rt.Package.Name)
	}
	return s
}

// refusalReason explains why no package name was resolved.
func (rt resolvedTarget) refusalReason() (s string) {
	s = "no package declared in it or in other .go files beside it, and " + rt.Package.Refusal.Error()
	if rt.Package.ImportPath != "" {
		s += fmt.Sprintf(" (import path %s)", rt.Package.ImportPath)
	}
	return s
}
