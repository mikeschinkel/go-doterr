# Plan: Clean up go-doterr in one pass

## Decisions (2026-10-29)
- cmd/sync-doterr requires go-cliutil by a published version (v0.4.0) and drops its local replace, so it builds and installs anywhere.
- This task pushes no tags. Both modules are left ready to tag (root `vX.Y.Z`, `cmd/sync-doterr/vX.Y.Z`) through the repo's Release workflow.
- The hand-written release.yml is fixed here, so the next release's notes leave out commits that change only .endless/, even though the generated-workflows task will later replace the file.
- Agent rules go in AGENTS.md; CLAUDE.md imports it with `@AGENTS.md`.

## The pending changes on main (2026-10-29), .endless/ aside
1. Lint fix in `entry.Error()` in doterr.go and its two copies (test/doterr.go, cmd/sync-doterr/syncdoterr/doterr.go): `fmt.Fprintf(&meta, ...)` instead of `meta.WriteString(fmt.Sprintf(...))`. Output is identical.
2. cmd/sync-doterr follows go-dt's renames in syncdoterr/sync.go: `ErrFileNotExists` -> `ErrFileNotExist`, `ErrDirDoesNotExist` -> `ErrDirNotExist`. Committed main does not build without it.
3. cmd/sync-doterr/go.mod moves go-dt from v0.3.3 to v0.6.1 and bumps appinfo, dtx, x/sys and x/term to match. Its go.sum is incomplete (only the new go.mod-hash lines), so it needs `go mod tidy`.

## Steps
1. From this task's worktree, snapshot main's working tree onto `wip/e-2383` (no stash, no writes to main) and confirm it matches file for file.
2. Commit, each as its own commit on the task branch:
   a. the lint fix in all three copies of doterr.go;
   b. the go-dt v0.6.1 move with the renamed sentinels;
   c. go-cliutil v0.4.0 in place of the local replace, then `GOWORK=off go mod tidy` in cmd/sync-doterr;
   d. `go.work` in .gitignore;
   e. golangci-lint v2.15.0 in the Makefile (v2.6.2 cannot type-check under Go 1.27);
   f. AGENTS.md with the rules, and CLAUDE.md containing `@AGENTS.md`;
   g. in release.yml's "Generate release notes" step, add the pathspec `-- . ':(exclude).endless'` to each `git log`, so commits that change only .endless/ are left out.
3. Build, vet and test every module with GOWORK=off; run `make lint`.
4. Build and vet Endless against the worktree through a scratch go.work, and compare with main.
5. Hand the user the command that clears main's working tree, to run after landing.
