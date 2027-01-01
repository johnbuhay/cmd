# Schemas

Copied unchanged from [SchemaStore](https://github.com/SchemaStore/schemastore)
(Apache License 2.0), commit `5bedeb98aaf92e7515c3f78d7ed2e8fea31293cc`,
directory `src/schemas/json`. They are embedded, so validation works offline.

This commit has no `archive` or `command` plugin source. The CLI checks those
itself and hides them from the schema (`withoutNewSources` in `schema.go`).

To update, replace both files from a newer commit, change the commit above and
run `make test`.
