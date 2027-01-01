package main

import (
	"fmt"
	"html/template"
	"os"
	"path/filepath"
	"strings"
)

var bookmarksTemplate = template.Must(template.New("bookmarks").Parse(`<!DOCTYPE NETSCAPE-Bookmark-file-1>
<META HTTP-EQUIV="Content-Type" CONTENT="text/html; charset=UTF-8">
<TITLE>Bookmarks</TITLE>
<H1>Bookmarks</H1>
<DL><p>
{{- range $folder, $repos := .}}
    <DT><H3>{{$folder}}</H3>
    <DL><p>
	{{- range $repo := $repos}}
        <DT><A HREF="{{$repo.HTMLURL}}" ADD_DATE="0" LAST_VISIT="0" LAST_MODIFIED="0">{{$repo.FullName}}</A>
    {{- end}}
    </DL><p>
{{- end}}
</DL><p>
`))

// unique keeps the first entry for each full name.
func unique(repos []repo) []repo {
	seen := make(map[string]bool, len(repos))
	var out []repo
	for _, r := range repos {
		if !seen[r.FullName] {
			seen[r.FullName] = true
			out = append(out, r)
		}
	}
	return out
}

// renderBookmarks builds the file, with one folder for each owner.
func renderBookmarks(repos []repo) (string, error) {
	folders := make(map[string][]repo)
	for _, r := range repos {
		folder := strings.TrimPrefix(r.Owner.HTMLURL, "https://")
		folders[folder] = append(folders[folder], r)
	}
	var b strings.Builder
	if err := bookmarksTemplate.Execute(&b, folders); err != nil {
		return "", fmt.Errorf("building the bookmarks: %w", err)
	}
	return b.String(), nil
}

// writeFile replaces name in one step, so a failure leaves any older file as it
// was. The file can name private repositories, so only its owner can read it.
func writeFile(name, content string) (err error) {
	tmp, err := os.CreateTemp(filepath.Dir(name), ".gh-bookmarks-*") // mode 0600
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			tmp.Close()
			os.Remove(tmp.Name())
		}
	}()
	if _, err = tmp.WriteString(content); err != nil {
		return err
	}
	if err = tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), name)
}
