# cmd

My Go toolbox. Each tool has its own directory and Go module.

## Tools

| Tool | What it does | Docs |
|---|---|---|
| [agent-plugin-marketplace](agent-plugin-marketplace/) | Author and validate plugin marketplaces | [docs](docs/agent-plugin-marketplace/) |
| [gh-bookmarks](gh-bookmarks/) | Import GitHub projects into browser bookmarks | [docs](docs/gh-bookmarks/) |

## Layout

| Path | Holds |
|---|---|
| `<tool>/` | Source, `go.mod` and a short README: what the tool is and how to build it |
| `docs/<tool>/` | Design, how-to and review documents. See [docs](docs/) |
| `.github/workflows/` | CI, one workflow per tool that has one |

## Adding a tool

1. Create `<tool>/` with its own `go.mod` and README.
2. Create `docs/<tool>/README.md`.
3. Add a row to the table above and to [docs](docs/README.md).

## License

[Apache 2.0](LICENSE)
