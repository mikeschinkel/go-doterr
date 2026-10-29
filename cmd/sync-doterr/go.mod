module github.com/mikeschinkel/go-doterr/cmd/sync-doterr

go 1.25.3

require (
	github.com/mikeschinkel/go-cliutil v0.0.0-00010101000000-000000000000
	github.com/mikeschinkel/go-dt v0.6.1
)

require (
	github.com/mikeschinkel/go-dt/appinfo v0.3.0 // indirect
	github.com/mikeschinkel/go-dt/dtx v0.2.2 // indirect
	golang.org/x/sys v0.41.0 // indirect
	golang.org/x/term v0.40.0 // indirect
)

replace github.com/mikeschinkel/go-cliutil => ../../../go-cliutil

replace github.com/mikeschinkel/go-dt => ../../../go-dt

replace github.com/mikeschinkel/go-dt/appinfo => ../../../go-dt/appinfo

replace github.com/mikeschinkel/go-dt/dtx => ../../../go-dt/dtx
