# gh-bookmarks how-to

Export GitHub repositories to a file your browser can import.
See also: [design](gh-bookmarks-design.md), [review](gh-bookmarks-review.md), [source](../../gh-bookmarks/).

Keep this on internal versions until a human has reviewed and verified it.

_Created using Anthropic Claude._

Updated 2026-12-31. The tool has not yet made a real GitHub request; it was tested with a fake `gh`.

## The one thing to know

The tool runs `gh api`, so it sees what your GitHub CLI sign-in sees. You get the repositories of one
owner (you, by default) plus everything that account has starred.

## Set up

You need Go 1.26 or later to build, and the [GitHub CLI](https://cli.github.com) to run. From a clone
of this repository:

```sh
gh auth login
```

```sh
cd gh-bookmarks
make build
```

`gh` keeps the credentials. Its help says it uses the system credential store, and falls back to a
plain text file if none is usable. `gh auth status` shows which one you have.

If you sign in with `gh auth login --with-token`, the help lists `repo`, `read:org` and `gist` as the
minimum scopes for a classic token. For a fine-grained token it advises setting `GH_TOKEN` instead.

## Run

Your repositories and stars, into `bookmarks.html` in the current directory:

```sh
bin/gh-bookmarks
```

Another user or organization, plus your stars:

```sh
bin/gh-bookmarks <owner>
```

Another output file. Flags go before the owner:

```sh
bin/gh-bookmarks -o <file> <owner>
```

| Flag | What it does |
|---|---|
| `-o <file>` | Writes to `<file>` instead of `bookmarks.html`, replacing it |
| `-timeout <duration>` | Limit for the whole run, such as `10m`. Default `5m` |
| `--help` | Prints usage |

Do not set a very short `-timeout`. The tool stops `gh` at the deadline, and `gh` warns that stopping
it during a token refresh can lose your sign-in.

The file can name private repositories. On macOS and Linux only you can read it (mode 0600). Git
ignores `bookmarks.html` in this repository, but not other names you pass to `-o`.

## What to expect

1. **Success:** `Wrote <n> repositories to <file>`. There is no prompt and no progress output.
2. **Import:** use your browser's bookmark import for HTML files. Folders are named
   `github.com/<owner>`. Importing again will probably add a second copy rather than update the first
   (unverified).

## If you used an earlier version

Earlier versions stored a token themselves. This one does not use it. On macOS, remove the old
Keychain item (unverified):

```sh
security delete-generic-password -s github.com -a token
```

Removing the item does not revoke the token. If you no longer need it, revoke it on GitHub.
`-reset-token` no longer exists.

## Messages

`<...>` marks text that varies. Errors start with `gh-bookmarks:`.

| Message | What it means | Exit |
|---|---|---|
| `Wrote <n> repositories to <file>` | Success | 0 |
| `the GitHub CLI (gh) is not installed: ...` | Install `gh`, or put it on `PATH`. The text follows `listing repositories:` | 1 |
| `listing repositories: gh api ...: exit status <n>: <text from gh>` | The owner's list failed. Read the text from `gh` | 1 |
| `listing starred repositories: gh api ...` | The starred list failed | 1 |
| `... gh did not finish in time (see -timeout): ...` | The run reached its deadline. Try `-timeout 10m` | 1 |
| `... decoding the reply from gh: ...` | The reply was not the expected JSON | 1 |
| `writing <file>: ...` | No new file; an older one is unchanged | 1 |
| `building the bookmarks: ...` | The file could not be generated | 1 |
| `unexpected arguments [...]: give one owner, with flags before it` | Too many arguments, or a flag after the owner | 2 |
| `flag provided but not defined: <flag>` | Unknown flag. Run `--help` | 2 |
| `invalid owner name "<name>"` | Give a user or organization name, not a URL or path | 2 |
| `-o needs a file name`, `-timeout must be positive` | Fix the flag value | 2 |

## Exit codes

| Exit | What to do |
|---|---|
| 0 | Import the file |
| 1 | Find the message above. No new file was written |
| 2 | Fix the command line |

`gh` has its own exit status, shown inside the message. `gh help exit-codes` explains it.

## Common problems

**It fails and mentions `gh auth login`.**
You are not signed in, or the token is no longer accepted. Check with `gh auth status`, then sign in.

**It uses the wrong account or token.**
`GH_TOKEN` or `GITHUB_TOKEN` in your environment overrides the stored login. Otherwise `gh` uses the
active account; see `gh auth status`.

**It fails with `unknown flag: --slurp`.**
Your `gh` is probably too old. Upgrade it. The minimum version is not known.

**My private repositories are missing.**
Check what your sign-in or token can access. For another user, only public repositories are listed.
The old behaviour is described in
[H1](gh-bookmarks-review.md#h1-only-public-repositories-are-listed-for-the-owner).

**An organization's private repositories are missing.**
Only those your credentials can see are included. The organization may also require you to authorize
the sign-in (unverified).

**It fails with 404 for an owner.**
Usually a mistyped name.

## What it does not do

- Sign you in, or store or read a token.
- Change your browser's bookmarks. You import the file yourself.
- Update or remove bookmarks you imported earlier.
- List another user's private repositories.
- Work with a GitHub host other than `github.com`.
