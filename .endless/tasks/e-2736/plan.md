# Fix sync-doterr writing an invalid package name

## Name resolution (`cmd/sync-doterr/syncdoterr/package_name.go`)

Replace `detectPackageName` with a resolver that returns, for one target `doterr.go`, either a package name and where it came from, or a refusal with its reason. The resolver tries these in order and stops at the first that yields a valid Go identifier:

1. **Other `.go` files in the target's directory.** Unchanged from today: skip the target itself, skip subdirectories and non-`.go` files, skip `_test` package names, and take the first valid `package` line (`packageNameFromFile`).
2. **The target's own package line**, read with `packageNameFromFile` on the target.
3. **A guess from the import path.** Walk up from the target's directory to the nearest `go.mod` and read its module path (with `golang.org/x/mod/modfile.ModulePath`). Join the module path with the target directory's slash-separated path relative to that `go.mod`. Guess the name the way goimports does: take the last element; if it is a major-version element (`v` followed by digits) and a previous element exists, take the previous one; drop a leading `go-`; cut at the first character that is not a letter, digit or underscore. Accept the result only if `isIdent` passes.
4. **Refuse** when no `go.mod` is found above the target or the guess is not a valid identifier. The reason names the target file and, when one was found, the import path.

The directory-name fallback is removed. The `ErrOnlyDotErrFilesFound` and `ErrPackageNameNotFound` signalling between `detectPackageName` and `updateTargets` goes away with it; read and parse errors still abort the run as `ErrPackageName`.

## Run flow (`sync.go`, `run_cli.go`)

`SyncDoterr` resolves every target's package name after `scanTargets` and before the prompt. The target list then shows each target with:
- `package <name>` when the name came from other files or the target's own line;
- `package <name> (guessed from import path <path>)` for a guess, plus a warning telling the reader that if the guess is wrong, they should edit that file's package line and sync will keep it from then on;
- `will skip: <reason>` for a refusal, with a message telling the reader to add a `package <name>` line to that file.

The y/N prompt covers the resolved targets only. If no target resolves, sync prints the list and does not prompt. `updateTargets` takes the resolved names instead of detecting them itself, and never writes to a skipped target. `SyncResult` gains an exported count of unresolved targets, and `RunCLI` exits with a non-zero status when that count is greater than zero, after printing its summary. A run answered N writes nothing, as today.

## Tests (`cmd/sync-doterr/test/`)

Create a new module with its own `go.mod`, which requires `github.com/mikeschinkel/go-doterr/cmd/sync-doterr` and has a `replace` pointing it at `../`. Tests drive the exported `SyncDoterr` with a stub `Prompter` and a `cliutil.Writer` that writes to buffers, building directory trees with go-fsfix. Cases:
- the E-2730 case: a directory named `e-2730` whose `go.mod` declares `.../go-secrets` and holds only a `doterr.go` with `package secrets` → it is written with `package secrets` and nothing is guessed;
- the same directory with a `doterr.go` that has no package line → `package secrets` is written and the output reports the guess;
- a nested `.../sub/v2/doterr.go` with no package line → guessed `sub`;
- no `go.mod`, no package line, directory `e-2730` → listed as will-skip, left unchanged, the other targets in the run are still written, and the unresolved count is 1;
- another `.go` file declares `foo` while the target says `bar` → `foo`;
- the only other file declares `foo_test` → the target's own line is kept;
- prompt answered N with a guessed target → no file changes.

Wire the module into `make test` (`test-unit`) and into the CI test job.

## README (`cmd/sync-doterr/README.md`)

Rewrite "Package name detection" to describe the order above, the import-path guess, the pre-prompt listing, skipped targets and the non-zero exit, and how to correct a wrong guess (edit the target's package line). Update the error-handling list to match.

## Baseline (go-pkgs CLAUDE.md)

- Every `go.mod` (root, `test/`, `examples/*`, `cmd/sync-doterr`, the new `cmd/sync-doterr/test`) says `go 1.27.0`.
- Remove `GOEXPERIMENT=jsonv2` from the `Makefile` and `test/infinite-fuzz.sh`.
- Set `GO_VERSION` to 1.27 in `.github/workflows/test.yml` and `release.yml`, and pin golangci-lint in CI to v2.15.0 instead of `latest`.
- Root module and `cmd/sync-doterr` lint clean with golangci-lint v2.15.0.

The release-notes `':(exclude).endless'` pathspec, `/bin` ignore and `.endless/` per-checkout ignores are already in place.
