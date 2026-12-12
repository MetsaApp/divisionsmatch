# CLAUDE.md

The README covers the rulebook and the golden races. CONTRIBUTING.md has the rules for a change.

## Validation

CI runs on GitHub Actions (`.github/workflows/ci.yml`): golangci-lint v2.13.2, `go build`, `go vet` and `go test ./...`. `ci-ok` is the check to wait for on a pull request. Commit messages and pull request titles still have to follow Conventional Commits for release-please.
