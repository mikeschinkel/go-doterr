# Agent Rules for go-doterr

## doterr.go is a published interface

`doterr.go` is not imported; it is copied into other packages as a drop-in
source file (see [README.md](README.md)). Every copy in the wild depends on
its interface, so:

- **Do not modify `doterr.go` unless the user asks you to.** You may suggest a
  change, with the reason for it, and let the user decide.
- **Any change must stay backward compatible.** A package must always be able
  to take the latest `doterr.go` without changing its own code. A copy becomes
  part of its host package, so even unexported identifiers are visible to the
  host's code: do not remove or rename any identifier, change a signature, or
  change existing behavior or output. A new identifier can collide with one in
  a host package, which is the one caveat in the README's compatibility
  guarantee; raise it with the user before adding one.

## Copies of doterr.go are written by sync-doterr

`test/doterr.go` and `cmd/sync-doterr/syncdoterr/doterr.go` are copies of the
root `doterr.go`, identical apart from their `package` line, as is every
`doterr.go` in another repo. They are written by `sync-doterr` (`make sync
DIR=<path>`) and never edited by hand. Change the root `doterr.go`, then sync.

## Modules and versions

- The root module (`github.com/mikeschinkel/go-doterr`) is tagged `vX.Y.Z`.
- `cmd/sync-doterr` is its own module, versioned separately and tagged
  `cmd/sync-doterr/vX.Y.Z`. It requires its dependencies by published version
  and carries no `replace` directive, so `go install` works anywhere.
- `test/` and `examples/*` are not versioned and may keep a `replace` pointing
  at `../`.
- For local development against sibling checkouts, use an uncommitted
  `go.work` (it is in `.gitignore`). CI runs with `GOWORK=off`.
- Tags are created by the Release workflow, not by hand.
