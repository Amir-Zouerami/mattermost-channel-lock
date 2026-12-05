# Contributing

Bug reports and pull requests are welcome.

1. Install the Go version named in `go.mod`, and Node.js 22 or later.
2. Make your change, with a test for it in `server/` or `webapp/`. The web app is plain JavaScript with no build step.
3. Run `make all`. It checks formatting, vets, tests and builds the bundle.

Please keep pull requests small and say how you tried the change on a real server.
