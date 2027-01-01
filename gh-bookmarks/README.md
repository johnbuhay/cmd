# gh-bookmarks

Writes a browser bookmarks file of your GitHub repositories and the ones you
have starred, so that they show up when you type in the address bar.

Needs Go 1.26 or later to build, and the [GitHub CLI](https://cli.github.com)
signed in to run.

```sh
gh auth login               # once
make build                  # bin/gh-bookmarks
bin/gh-bookmarks            # your repositories and stars, into bookmarks.html
bin/gh-bookmarks some-org   # another user's or organization's, plus your stars
bin/gh-bookmarks --help
```

Then import `bookmarks.html` in your browser's bookmark manager.

## Credentials

The tool stores and reads no token. It runs `gh api`, and `gh` supplies the
credentials of your [`gh auth login`](https://cli.github.com/manual/gh_auth_login),
or of the `GH_TOKEN` or `GITHUB_TOKEN` environment variable if one is set. It can list what those
credentials can see.

`bookmarks.html` can name private repositories. On macOS and Linux it is
readable only by you.

More: [docs](../docs/gh-bookmarks/)
