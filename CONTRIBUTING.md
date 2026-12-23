# Contributing to ilert-go

Thank you for helping improve ilert-go. This guide explains how to report problems, propose changes and get a pull request merged.

Everyone taking part is expected to follow our [Code of Conduct](CODE_OF_CONDUCT.md).

## Questions and support

For questions about your ilert account or the ilert platform, contact [ilert support](https://docs.ilert.com/knowledge-base/contact). GitHub issues are for bugs and feature requests in this repository.

## Reporting bugs and requesting features

[Open an issue](https://github.com/iLert/ilert-go/issues/new/choose) and pick the bug report or feature request template. A good bug report names the ilert-go and Go versions and includes a minimal code snippet and the error output, with keys removed.

Do not report security vulnerabilities in issues. Follow the [security policy](SECURITY.md) instead.

## Development

### Prerequisites

- Go 1.26 or later
- [golangci-lint](https://golangci-lint.run/docs/welcome/install/) v2 (CI uses v2.16.0)

### Build, test and lint

These are the checks CI runs on every pull request:

```sh
go build ./...                                         # the library and the examples
go test -race ./...
go mod tidy -diff
golangci-lint run
go run golang.org/x/vuln/cmd/govulncheck@v1.11.0 ./...
```

CI runs the tests with both Go versions that the [Go team supports](https://go.dev/doc/devel/release#policy). To run them with another version than yours, set `GOTOOLCHAIN`, for example `GOTOOLCHAIN=go1.26.12 go test ./...`.

The tests run against local servers and need no ilert account. One of them compiles the Go examples in the README. To try the client against your account, set your keys in one of the programs in `examples/` and run it, for example `go run ./examples/alert`. Use a test account: some of them create, change and delete resources.

### Project layout

| Path | Contents |
| --- | --- |
| `client.go` | The client: options, retries, error types, API routes |
| `redact.go` | Keeps integration keys out of errors and logs |
| `alert.go`, `service.go`, ... | One file per API resource, with its types and operations |
| `version.go` | The version, which is also sent in the `User-Agent` header |
| `examples/` | Runnable examples |

## Pull requests

1. Fork the repository and create a branch from `master`.
2. Keep each pull request to one topic. Add or update tests for behavior changes, document new exported names, and add an entry to `CHANGELOG.md` for user-visible changes.
3. Removing or changing an exported name breaks the code of users and needs a new major version; call it out in the pull request. Keep the Go version in `go.mod` at the oldest supported one: every project that uses ilert-go needs at least that version.
4. Operations that send an integration key in the URL use `sendWithKeys`, which keeps it out of errors and logs.
5. Write commit subjects in the imperative mood with a [Conventional Commits](https://www.conventionalcommits.org) type, for example `fix: handle empty response bodies`.
6. Make sure the checks above pass, then open the pull request and fill in the template.

A maintainer reviews every pull request and merges it only after CI has passed.

## Releases

Maintainers set the new version in `version.go`, add the dated `CHANGELOG.md` entry and merge to `master`. They then run the release workflow on `master` with that version, for example `4.4.0`: from the Actions tab, or with `gh workflow run release.yml --ref master -f version=4.4.0`.

The tag is what publishes a Go module: `go get` can install a version as soon as its tag exists, and the [Go module proxy](https://proxy.golang.org) keeps the code it first saw, so a version cannot be replaced. That is why the workflow creates the tag, and only at the end. It checks that the version matches `version.go`, the first entry in `CHANGELOG.md` and the major version in `go.mod`, and that it was never published before. Then it runs CI, creates the tag, for example `v4.4.0`, and the GitHub release on the commit it tested, and asks the proxy for the new version, so that it is available at once. Do not push version tags by hand. Releases run one at a time. A release is marked as GitHub's latest release only if it is the highest version released so far.

If the last job fails, use **Re-run failed jobs**: it leaves a release that exists already as it is. If GitHub refuses to create the release with a 403 or 404, a workflow file has probably changed on `master` since the run started: the token of a workflow [may not release](https://docs.github.com/en/rest/releases/releases#create-a-release) the older commit then. Nothing is published yet in that case, so start a new run.

If a released version has a bug, release a new one, and if nobody should use the old one, [retract](https://go.dev/ref/mod#go-mod-file-retract) it in `go.mod` with that release.

## License

Contributions are licensed under the project's license, the [Apache License 2.0](LICENSE).
