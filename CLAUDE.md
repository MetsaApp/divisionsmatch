# CLAUDE.md

The README covers the rulebook and the golden races. CONTRIBUTING.md has the rules for a change.

## Local validation

`.github/workflows/ci.yml` runs the checks on every pull request on GitHub-hosted runners, and `ci-ok` is the one check to wait for. Run `scripts/check.sh` before you push; it runs the same checks locally: golangci-lint v2.13.2 (built with `go run`, as CI built it), `go build`, `go vet` and `go test ./...`. The tests are fast, so there is no `--full` mode. Commit messages and pull request titles still have to follow Conventional Commits for release-please.

The pre-push hook in `.githooks/pre-push` runs `scripts/check.sh`. Claude Code sessions enable it on start; humans enable it with `git config core.hooksPath .githooks`.
