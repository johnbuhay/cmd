# agent-plugin-marketplace

Author and validate plugin marketplaces.

## Author a plugin marketplace

Build with Go 1.25 or newer. Run these commands from this directory to
create a separate marketplace in a temporary directory.

```sh
make build
cli="$PWD/bin/agent-plugin-marketplace"
cd "$(mktemp -d)"
"$cli" init team-tools --owner "Platform Engineering"
cd team-tools
"$cli" plugin-init example --description "Example plugin" --with skills,agents
"$cli" plugin-validate plugins/example
"$cli" plugin-add ./plugins/example
"$cli" validate --strict
```

The catalog lives in `.claude-plugin/marketplace.json` and each plugin has a
`.claude-plugin/plugin.json`. Use a marketplace name such as
`team-tools` because Claude reserves `agent-skills`. The CLI works offline
and leaves installed plugins and user settings alone.

| Command | Behavior |
|---|---|
| `init [directory] --owner NAME` | Create the catalog and `plugins/`. The directory defaults to the current directory. Override its basename with `--name`. Optional flags include `--email`, `--description` and `--version`. |
| `plugin-init NAME` | Create `plugins/NAME` without registration. Accepts `--description`, `--version` and `--with skills agents commands hooks mcp lsp output-styles` (choose any subset). |
| `plugin-add LOCATION` | Register a local path relative to the marketplace root or specify a remote source below. |
| `plugin-remove NAME` | Remove the entry and keep the files. **`--delete` recursively deletes the matching unshared `plugins/NAME` directory**, including uncommitted files. Preview with `--dry-run`. |
| `plugin-validate [directory]` | Check the plugin manifest and hooks, MCP and LSP files against the schemas, plus component paths and the frontmatter of skills, commands and agents. |
| `validate [directory]` | Check layout, owner, names, duplicate entries, local and remote sources, plugin metadata, the marketplace schema and plugins under `plugins/`. |

Run plugin creation and registration commands from the marketplace root.
Use lowercase kebab-case names. Neither initializer overwrites an existing
manifest. Catalog updates preserve unknown fields and replace the file
atomically. A `marketplace.json.lock` file makes concurrent writers wait; if a
killed run leaves it behind, delete it.

Both validators default to the current directory. Missing descriptions,
unregistered plugin folders, metadata differences and existing command
sources produce warnings. Use `--strict` to fail on warnings. Local plugins
require explicit paths, and plugin manifests unless the entry sets `strict: false`. The CLI does not support
`metadata.pluginRoot`.
Validation covers the local conventions above and the embedded
[schemas](internal/cli/schemas/README.md), and does not execute plugins.

Use `--dry-run` to check an operation without writing, `--json` for command
results on stdout, and `--help` for usage. Exit codes are 0 for success,
1 for validation or operation failures and 2 for usage errors.

Run `make test` for tests and vet. With Claude Code installed, run
`make test-claude` to check a generated marketplace and plugin with Claude's
validator. CI does not run it.

### Remote plugin sources

Run these examples from a marketplace root. Replace the example locations with your own.

```sh
"$cli" plugin-add org/tool --source github --name tool --ref main
"$cli" plugin-add https://git.example.org/team/ops.git --source url --name ops
"$cli" plugin-add org/mono --source git-subdir --path plugins/docs --name docs
"$cli" plugin-add @org/checks --source npm --name checks --version 1.2.3
"$cli" plugin-add https://example.org/lint.zip --source archive --name lint
"$cli" validate --strict
```

Remote entries require `--name` and accept `--description`. The CLI writes
[Claude source objects](https://code.claude.com/docs/en/plugins/marketplace-reference)
to the catalog. Registration and validation check metadata offline. They do
not fetch files, verify remote availability or check downloaded contents.

- Git sources accept `--ref` and `--sha` (40 lowercase hex characters).
  Use HTTPS or `git@host:org/repo.git` for Git URLs. For `git-subdir`,
  provide a Git URL or GitHub shorthand and a repository-relative `--path`.
- npm accepts a package name or HTTPS tarball and an optional HTTPS
  `--registry`. Use `--version` for a package pin.
- HTTPS ZIP archives accept `--sha256` (64 hex characters).
- Supply URLs without embedded credentials, queries or fragments.
  Remove a remote entry with `plugin-remove NAME`. The CLI rejects
  `--delete` for remote entries.

## Layout

The entry point is `main.go`. Command routing, manifest editing and validation
live in `internal/cli`. Keep changes covered by temporary-directory tests.
