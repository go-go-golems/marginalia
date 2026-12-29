# marginalia

Read a repository's texts and source together, with comments that people and an LLM answer

## What it does

- TODO: 3–6 bullets describing the tool/library

## Install

### Homebrew

This repo is intended to be released via GoReleaser and published to the go-go-golems Homebrew tap.

```bash
brew tap go-go-golems/go-go-go
brew install marginalia
```

### Go install (from source)

```bash
go install github.com/go-go-golems/marginalia/cmd/marginalia@latest
```

## Quick start

```bash
marginalia --help
marginalia <subcommand> --help
```

Add concrete examples once subcommands stabilize.

## Development

```bash
make lint
make test
make build
```

Pre-commit hooks are managed via `lefthook.yml`:

```bash
lefthook install
```

Snapshot release:

```bash
make goreleaser
```

## Security notes

Treat CLI output, logs, and exported data as sensitive until you’ve reviewed what the tool emits.

## License

MIT. See `LICENSE`.
