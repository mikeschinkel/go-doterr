module github.com/mikeschinkel/go-doterr/cmd/sync-doterr/test

go 1.27.0

replace github.com/mikeschinkel/go-doterr/cmd/sync-doterr => ../

require (
	github.com/mikeschinkel/go-cliutil v0.4.0
	github.com/mikeschinkel/go-doterr/cmd/sync-doterr v0.0.0
	github.com/mikeschinkel/go-dt v0.6.1
)

require (
	github.com/mikeschinkel/go-dt/appinfo v0.3.0 // indirect
	github.com/mikeschinkel/go-dt/dtx v0.2.2 // indirect
	golang.org/x/mod v0.43.0 // indirect
	golang.org/x/sys v0.41.0 // indirect
	golang.org/x/term v0.40.0 // indirect
)
