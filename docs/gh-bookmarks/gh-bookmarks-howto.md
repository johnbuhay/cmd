# gh-bookmarks how-to

Export GitHub repositories to a file your browser can import.
See also: [design](gh-bookmarks-design.md), [review](gh-bookmarks-review.md), [source](../../gh-bookmarks/).

Keep this on internal versions until a human has reviewed and verified it.

_Created using Anthropic Claude._

Updated 2026-12-31. The tool has not yet been run against real GitHub, a real Keychain or a real
Linux keyring.

## The one thing to know

You get the repositories of one owner (you, by default) plus everything you have starred, as far as
your token can see them. The token is checked with GitHub, then stored and reused.

## Build

macOS or Linux, with Go 1.26 or later. From a clone of this repository:

```sh
cd gh-bookmarks
make build
```

## Create a token

| Token type | Needed for private repositories |
|---|---|
| Classic | The `repo` scope, which also grants write access |
| Fine-grained | Read-only "Metadata" repository permission and read-only "Starring" user permission |

These permissions have not been tried with this tool, and GitHub's documentation confirms them only
in part.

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
| `-reset-token` | Asks for a new token and replaces the stored one |
| `-timeout <duration>` | Limit for each GitHub request, such as `2m`. Default `30s` |
| `--help` | Prints usage |

The file can name private repositories, and only you can read it (mode 0600). Git ignores
`bookmarks.html` in this repository, but not other names you pass to `-o`.

## What to expect

1. **First run:** `No GitHub token is stored.`, then `Enter your GitHub access token:`. Paste it and
   press Enter. Nothing is echoed. A token that GitHub rejects is not stored.
2. **Success:** `Wrote <n> repositories to <file>`.
3. **Import:** use your browser's bookmark import for HTML files. Folders are named
   `github.com/<owner>`. Importing again will probably add a second copy rather than update the first
   (unverified).

### First run after upgrading from the old version

Neither case has been tried.

- **Linux:** expect to be asked for the token once. The key has a new name.
- **macOS:** the old stored token should be found. macOS may ask whether `security` may read it.
  Choosing to always allow it should stop further prompts. If you deny it, the run fails with
  `reading the stored token`.

## Replace or remove the stored token

Replace it:

```sh
bin/gh-bookmarks -reset-token
```

Remove it. These commands are unverified.

macOS:

```sh
security delete-generic-password -s github.com -a token
```

Linux:

```sh
keyctl unlink "$(keyctl search @s user gh-bookmarks:token)" @s
```

If you removed the token with the commands in an earlier version of this page, note that the Linux
key has a different name now.

**On macOS**, other programs running as you can read the stored token with the `security` command,
without a prompt. Use a token with no more access than you need.

## Messages

`<...>` marks text that varies. Errors start with `gh-bookmarks:`.

| Message | What it means | Exit |
|---|---|---|
| `No GitHub token is stored.` | Normal on a first run, or after a Linux session ends | waits |
| `Enter your GitHub access token:` | Paste a token | waits |
| `GitHub rejected the stored token.` | It got a 401. Enter a new one | waits |
| `Wrote <n> repositories to <file>` | Success | 0 |
| `reading the token: a token is needed and standard input is not a terminal...` | Cron, CI or a pipe. Run interactively once | 1 |
| `that is empty or not a GitHub token; nothing was stored` | Check what you pasted | 1 |
| `checking the token (nothing was stored): ...` | GitHub did not accept the new token, or could not be reached | 1 |
| `reading the stored token: ...` | The Keychain or keyring could not be read. The token was not changed | 1 |
| `storing the token: ...` | The Keychain or keyring did not keep it | 1 |
| `unsupported platform <os>: ...` | Only macOS and Linux work | 1 |
| `listing repositories: GitHub returned <status> for <path>: <reason>` | The owner's list failed. See the status below | 1 |
| `listing starred repositories: GitHub returned <status> for <path>: <reason>` | The starred list failed | 1 |
| `GitHub returned <status> for /user: <reason>` | The stored token could not be checked | 1 |
| `... Client.Timeout exceeded ...` | A request took too long. Try `-timeout 2m` | 1 |
| `... refusing next page outside ...` | GitHub's paging link pointed to another address | 1 |
| `... decoding <path>: ...` | The response was not the expected JSON | 1 |
| `writing <file>: ...` | No new file; an older one is unchanged | 1 |
| `building the bookmarks: ...` | The file could not be generated | 1 |
| `unexpected arguments [...]: give one owner, with flags before it` | Too many arguments, or a flag after the owner | 2 |
| `flag provided but not defined: <flag>` | Unknown flag. Run `gh-bookmarks --help` | 2 |
| `invalid owner name "<name>"` | Give a user or organization name, not a URL or path | 2 |
| `-o needs a file name`, `-timeout must be positive` | Fix the flag value | 2 |

For `<status>`: 403 is often a rate limit or a missing permission, so read `<reason>`. For a rate limit the reset time
is shown. 404 is usually a mistyped owner, or one your token cannot see.

## Exit codes

| Exit | What to do |
|---|---|
| 0 | Import the file |
| 1 | Find the message above. No new file was written |
| 2 | Fix the command line. `--help` lists the flags |

## Common problems

**My private repositories are missing.**
Check the token's permissions, and for a fine-grained token, which repositories it covers. For
another user, only public repositories are listed. Your starred private repositories appear only if
the token can see them. The old behaviour is described in
[H1](gh-bookmarks-review.md#h1-only-public-repositories-are-listed-for-the-owner).

**An organization's private repositories are missing.**
Only those your token can see are included.

**It asks for the token again (Linux).**
The session keyring ends with the session. A new login or a reboot means a new prompt, and a
different terminal session may not see the token (unverified).

**I want a different token but it never asks.**
Use `-reset-token`.

**It seems to hang.**
Look for a macOS permission window. Each GitHub request times out after `-timeout`, but a large list
needs many requests.

## What it does not do

- Change your browser's bookmarks. You import the file yourself.
- Update or remove bookmarks you imported earlier.
- List another user's private repositories.
- Retry a failed request.
- Work with a GitHub host other than `github.com`.
- Run unattended before a token has been stored.
