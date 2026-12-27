# ghfx

<!-- One sentence: what this repo is for. -->
TODO: purpose of ghfx.

## Commands

- go format: `gofmt -w {file}`
- go lint_file: `golangci-lint run ./{dir}/...`
- go lint: `golangci-lint run ./...`
- go typecheck: `go vet ./...`
- go test: `go test ./...`
- go audit: `govulncheck ./...`
- All gates at once: `wizard check --all`

## Architecture
<!-- 5-10 lines: main directories and how they fit together. -->
TODO

## Status
<!-- Keep current after every finished step: date, what works, what is open/paused/undecided. -->
TODO: Status (YYYY-MM-DD)

## Pitfalls
- Never read or write `.env*`, keys or `~/.ssh`; use the Secret Provider's run command (`wizard doctor` shows it; default `op run --`).
- Conventional Commits, English, signed, with `Co-Authored-By:` trailer.
- Same mistake twice: add a check (`rules/`, test), not another line here.

## Docs
- Specs: `docs/specs/`
- Decisions: `docs/decisions/`
