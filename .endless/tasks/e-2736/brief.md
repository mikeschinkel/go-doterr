Objective: make sync-doterr (`make sync DIR=<path>`) write the right `package` line into a target doterr.go in every case, instead of falling back to a name that may not compile.

What happened (2026-12-02, go-secrets E-2730): in the worktree `.endless/worktrees/e-2730`, the root held only doterr.go (already carrying `package secrets`) when sync ran. sync wrote `package e-2730`, which is not a valid Go identifier, and only printed a warning.

Where it comes from: `detectPackageName` in cmd/sync-doterr/syncdoterr/package_name.go skips the target doterr.go itself, reads sibling .go files, and when there are none (ErrOnlyDotErrFilesFound) or none declares a package (ErrPackageNameNotFound), `sync.go` falls back to the directory's base name. It never consults the package line already in the target doterr.go, and it never checks that the fallback is a valid identifier. Every Endless worktree is named `e-<id>`, so this hits any package synced in a worktree before its other files exist.

Success: sync keeps the target's existing package line when siblings give none, and never writes a package name that is not a valid Go identifier (it refuses, naming the file, rather than guessing). Tests in the repo's test module cover the only-doterr.go case and a directory whose name is not an identifier. Root doterr.go is not changed.
