# gh-bookmarks

Writes a browser bookmarks file of your GitHub repositories and the ones you
have starred, so that they show up when you type in the address bar.

Runs on macOS and Linux. Needs Go 1.26 or later to build.

```sh
make build                  # bin/gh-bookmarks
bin/gh-bookmarks            # your repositories and stars, into bookmarks.html
bin/gh-bookmarks some-org   # another user's or organization's, plus your stars
bin/gh-bookmarks --help
```

Then import `bookmarks.html` in your browser's bookmark manager.

## Token

You are asked for a GitHub token on first use. It is checked with GitHub, then
kept in the macOS Keychain (service `github.com`, account `token`) or the Linux
session keyring, which is cleared when the session ends. `-reset-token` replaces
it.

- **Classic token:** private repositories need the `repo` scope, which also
  grants write access.
- **Fine-grained token:** read-only "Metadata" repository permission, and the
  read-only "Starring" user permission.

These have not been tried against GitHub with this tool.

On macOS the token is stored with `/usr/bin/security`, so other programs running
as you can read it with that command without being asked.

`bookmarks.html` can name private repositories. It is readable only by you.

More: [docs](../docs/gh-bookmarks/)
