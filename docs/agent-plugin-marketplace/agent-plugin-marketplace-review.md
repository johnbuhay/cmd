# agent-plugin-marketplace: review

What was wrong with version 0.2.0, how it was established and how it was fixed.

See also: [design](agent-plugin-marketplace-design.md) | [how-to](agent-plugin-marketplace-howto.md) | [source](../../agent-plugin-marketplace/)

This is a functional review, not a security review.

> **Status:** all ten findings are addressed as of version 0.4.0. The findings
> below describe version 0.2.0 as reviewed and are kept as a record.

## Summary

| ID | Finding | Fix |
|---|---|---|
| H1 | Validation passes plugins that Claude Code rejects | Parses referenced JSON, custom skill paths, and command and agent frontmatter, and checks pinned Claude schemas |
| M1 | Concurrent writers lose entries, and all report success | Lock file around read and rename |
| M2 | Validation rejects catalogs that Claude Code accepts | `plugins/` optional; `strict: false` needs no manifest |
| M3 | A catalog update rewrites more than the entry | Keeps key order and `<>&`, rejects duplicate keys. Layout is still reformatted |
| L1 | A dry run can pass when the real run fails | File type checked in dry runs. Permissions are still not tested |
| L2 | A failed `--delete` leaves the plugin unlisted and partly on disk | Message names the directory to remove |
| L3 | A catalog update can narrow file permissions | Mode set explicitly |
| L4 | `SKILL.md` name is not compared with its directory | Warns, so `--strict` fails |
| L5 | `--json` output depends on flag position | `--json` honoured after a flag error |
| L6 | CI leaves gaps | Path filter and format check. The compatibility test stays local (`make test-claude`). CI passed on `main` with [#6](https://github.com/johnbuhay/cmd/pull/6) |

The build, tests and vet passed, `gofmt -l` reported nothing, and statement coverage of `internal/cli` was 83.2%. The opt-in `TestClaudeCompatibility` passed with Claude Code 2.1.358.

## Verified after the fix

| Check | Result |
|---|---|
| New tests for H1 to L5 (`review_test.go`) | Failed before, pass after |
| `go test -race`, `TestClaudeCompatibility` | Passed |
| 20 parallel `plugin-add` processes | 20 entries, `claude plugin validate` passed |
| `go vet` for Linux and Windows | Passed. Tests run on macOS, and on Linux in CI |

## H1: validation passes plugins that Claude Code rejects

A test plugin had a manifest naming `"hooks": "./h.json"` and `"skills": "./more"`, where `h.json` was not JSON and `more/bad/SKILL.md` had no frontmatter. It also had a command with unparseable frontmatter and an agent with none.

`plugin-validate --strict` printed `OK` and exited 0. `claude plugin validate` on a copy in the `.claude-plugin` layout failed: invalid JSON in the hooks file ("breaks the entire plugin load") and a frontmatter parse error in the command. It warned about the agent. It did not report on the custom skills directory.

The cause: paths named in the manifest are only checked for existence, and command and agent files are never read. A CI job that trusts `validate --strict` can publish a plugin that does not load.

Fix: parse referenced JSON files, validate skills in custom paths, and parse agent and command frontmatter.

## M1: concurrent writers lose entries, and all report success

Three runs of 20 parallel `plugin-add` calls all reported `OK` 20 times. The catalogs held 20, 17 and 16 entries. Each writer reads the file, appends and renames over it, with no lock.

The tool's README says to run one writer at a time, but nothing enforces it. Fix: hold a lock file across read and rename, or fail if the catalog changed since it was read.

## M2: validation rejects catalogs that Claude Code accepts

| Catalog | `claude plugin validate` | `validate` |
|---|---|---|
| Only a remote entry, no `plugins/` directory | Passed | `statat plugins: no such file or directory` |
| Local entry with `strict: false`, no `plugin.json` | Passed | `openat .claude-plugin/plugin.json: no such file or directory` |

`init` creates `plugins/`, so the first case affects catalogs written by hand or by other tools. Fix: require `plugins/` only when something uses it, and allow a missing manifest when `strict` is `false`.

## M3: a catalog update rewrites more than the entry

After one `plugin-add` on a hand-written catalog:

- Keys were reordered alphabetically and the layout reformatted.
- `"R&D <team>"` became `"R\u0026D \u003cteam\u003e"`.
- A duplicated key `"a"` was reduced to its last value without a warning.

The escaped strings mean the same in JSON, but they make noisy diffs and are hard to read. Fix: turn off HTML escaping, and reject duplicate keys. Preserving key order needs a different editing approach.

## L1: a dry run can pass when the real run fails

With `marketplace.json` as a symlink, `plugin-add --dry-run` passed and the real run failed with `must be a regular file`. With a read-only directory inside a plugin, `plugin-remove --delete --dry-run` passed and the deletion failed. Fix: run the file type check before the dry-run return, and document that permissions are not tested.

## L2: a failed `--delete` leaves the plugin unlisted and partly on disk

The catalog is saved before the directory is removed. In the read-only case the entry was gone, a file remained and the exit code was 1. Rerunning says the plugin is not registered, so cleanup is manual. The error message does say `unregistered but deletion failed`. Fix: add the recovery step to the message.

## L3: a catalog update can narrow file permissions

A catalog with mode 664 became 644 after `plugin-add` under `umask 022`, because the replacement file is created with the old mode and then masked. Fix: set the mode explicitly before the rename.

## L4: `SKILL.md` name is not compared with its directory

`skills/empty/SKILL.md` with `name: other` passed `--strict`. The [Agent Skills specification](https://agentskills.io/specification) requires the two to match (from prior knowledge, not rechecked for this review).

## L5: `--json` output depends on flag position

`validate --json --bogus` printed a JSON error. `validate --bogus --json` printed plain text on stderr and nothing on stdout. Both exited 2. A script parsing stdout should put `--json` first.

## L6: CI leaves gaps

Read from the [workflow](../../.github/workflows/agent-plugin-marketplace.yaml), which had not run because it was not committed:

- No path filter, so it runs for changes to other tools.
- The Claude compatibility test is skipped, so drift from Claude's validator goes unnoticed.
- No format check.

## Fix order

1. H1, because it gives a false pass.
2. M1, because it loses data with a success message.
3. M2, which blocks valid catalogs.
4. M3 and L3 together, since both are in the save function.
5. The rest.
