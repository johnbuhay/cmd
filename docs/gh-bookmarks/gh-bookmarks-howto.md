# gh-bookmarks how-to

Export GitHub repositories to a file your browser can import.
See also: [design](gh-bookmarks-design.md), [review](gh-bookmarks-review.md), [source](../../gh-bookmarks/).

## The one thing to know

You get the **public** repositories of one owner (you, by default) plus everything you have starred.
The token is asked for once and then reused, even if it is wrong, until you [remove it](#replace-the-stored-token).

## Build

macOS or Linux, with Go 1.21.3 or later. On macOS, cgo must be enabled. From a clone of this repository:

```sh
cd gh-bookmarks
go build
```

## Run

Run from the directory where you want the file. An existing `bookmarks.html` there is overwritten.
Using your own username:

```sh
./gh-bookmarks
```

Using another user or organization (your stars are still included):

```sh
./gh-bookmarks <owner>
```

Do not pass `--help` or any other flag. There are none, and the value is treated as an owner name.

## What to expect

1. **First run:** a keyring error line, then
   `GitHub access token not found. Please enter your GitHub access token:`. Paste the token and press
   Enter. Nothing is echoed. Check the paste, because the token is stored without being tested.
2. **macOS:** the keychain may ask you to allow access, including on later runs (unverified).
3. **Success:** no message. The shell returns and `bookmarks.html` is in the current directory.
4. **Import:** use your browser's bookmark import for HTML files. Folders are named
   `github.com/<owner>`. Importing again will probably add a second copy rather than update the first
   (unverified).

## Replace the stored token

Needed after a mistyped, expired or revoked token. The tool has no command for this. The next run
prompts again. These commands are unverified.

macOS:

```sh
security delete-generic-password -s github.com -a token
```

Linux:

```sh
ring=$(keyctl search @s keyring github-token)
keyctl unlink "$(keyctl search "$ring" user token)" "$ring"
```

## Messages

`<...>` marks text that varies.

| Message | What it means | Exit |
|---|---|---|
| `The specified item could not be found in the keyring` | No stored token. Normal on a first run. On macOS a denied or failed read may show the same text | continues |
| `GitHub access token not found. Please enter...` | The token could not be read, for any reason | waits |
| `warn: extra arguments found, only using the first` | Harmless if the first argument is the one you meant | continues |
| `Error reading user input: <error>` | No terminal to prompt on (cron, CI, pipe) | 1 |
| `Error writing token to keystore: <error>` | The keyring refused the write | 2 |
| `<timestamp> Opening keyring failed` | No usable keyring backend | 1 |
| `Error fetching repositories: GET <url>: 401 ...` | GitHub rejected the token. [Replace it](#replace-the-stored-token) | 1 |
| `Error fetching repositories: GET <url>: 403 ... [rate reset in <time>]` | Rate limit. Wait and run again | 1 |
| `Error fetching repositories: GET <url>: 404 ...` | Usually a mistyped owner | 1 |
| `Error writing HTML file: <error>` | **No new file**, despite exit 0. Run from a writable directory | 0 |
| `Error executing template: <error>` | The file may be incomplete | 0 |
| `panic: ... nil pointer dereference` | Expected on an OS other than macOS or Linux | 2 |

The `<url>` says which list failed: `/users/<owner>/repos`, `/user/repos` or `/user/starred`.

## Exit codes

| Exit | What to do |
|---|---|
| 0 | Check that no `Error` line was printed and that the file's timestamp is new |
| 1 | Find the message above |
| 2 | Check keyring access, or your operating system |

## Common problems

**My private repositories are missing.**
The owner list comes from GitHub's public-repository endpoint. Only starred private repositories can
appear, if the token allows it (unverified). See [H1](gh-bookmarks-review.md#h1-only-public-repositories-are-listed-for-the-owner).

**Every run fails with 401 and it never asks for a new token.**
The stored token is reused. [Remove it](#replace-the-stored-token).

**It asks for the token again (Linux).**
The session keyring ends with the session. A new login or a reboot means a new prompt, and a
different terminal session may not see the token (unverified).

**The same repository appears twice.**
You own it and have starred it. The two lists are not merged.

**The file has far more repositories than expected.**
If the username lookup fails, the tool silently lists everything your token can access. Run again
with your username as the argument.

**It hangs.**
There is no request timeout. Interrupt it and run again.

## What it does not do

- Change your browser's bookmarks. You import the file yourself.
- Update or remove bookmarks you imported earlier.
- Include all of an organization's private repositories.
- Work with a GitHub host other than `github.com`.
- Run unattended before a token has been stored.
