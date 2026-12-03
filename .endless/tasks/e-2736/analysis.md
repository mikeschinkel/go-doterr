## Why the bug happens

`detectPackageName` reads only the target's sibling `.go` files. When there are none, `updateTargets` falls back to the directory's base name, warns, and writes it without checking it is an identifier. Endless worktree roots are named `e-<id>`, so any package synced in a worktree before its other files exist gets `package e-<id>`. The target's own package line, which already said `package secrets` in the go-secrets E-2730 run, is never consulted.

## Decisions taken with the owner while planning

- **Resolution order:** other `.go` files, then the target's own package line, then a guess from the import path. Other files win over the target because they are what the package is compiled as; a target that disagrees with them is the copy that is wrong.
- **Fallback (Q1 → C):** guess from go.mod's module path plus the relative directory, using goimports' rule, rather than refusing outright or using the directory name. The directory name is wrong at every worktree root; the import path is right there and for any package laid out by convention. It is still a guess, so it ranks below any declaration and is reported. It applies only to a `doterr.go` with no package line, so it happens at most once per file: after the first write, the target's own line is kept.
- **No override file (Q4 → A):** a `.doterr.toml`/`.json` naming the package was considered and rejected. The target's package line already persists the corrected name, and a second store could disagree with the code.
- **Refusals (Q2 → D):** resolve every target before the prompt, list guesses and skips, prompt for the rest, exit non-zero if anything was skipped. This avoids one bad target blocking the run (all-or-nothing), avoids finding skips only after writing (skip-while-writing), and avoids today's stop-partway behaviour. Answering N lets the reader fix a wrong guess before anything is written.
- **Test location (Q3 → A):** a new `cmd/sync-doterr/test/` module, per ED-1650's package-level `test/` module, rather than adding sync-doterr and its dependencies to the root doterr test module.

## Other choices

- `golang.org/x/mod/modfile.ModulePath` parses the `module` line, including quoted paths and comments, so the code does not hand-parse go.mod.
- Tests go through the exported `SyncDoterr`, so no unexported function needs a build-tagged wrapper.
- The type stays `bugfix`: sync writes a package name that does not compile, and fixing that is the task.
