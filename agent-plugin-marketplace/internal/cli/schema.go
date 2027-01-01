package cli

import (
	"bytes"
	"embed"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

// Claude Code's manifest schemas, see schemas/README.md.
//
//go:embed schemas/*.json
var schemaFiles embed.FS

const (
	marketSchema = "claude-code-marketplace.json"
	pluginSchema = "claude-code-plugin-manifest.json"
)

var schemas = sync.OnceValues(func() (map[string]*jsonschema.Schema, error) {
	c := jsonschema.NewCompiler()
	out := map[string]*jsonschema.Schema{}
	for _, name := range []string{marketSchema, pluginSchema} {
		data, err := schemaFiles.ReadFile("schemas/" + name)
		if err != nil {
			return nil, err
		}
		doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(data))
		if err != nil {
			return nil, err
		}
		url := "embed:///" + name
		if err := c.AddResource(url, doc); err != nil {
			return nil, err
		}
		if out[name], err = c.Compile(url); err != nil {
			return nil, err
		}
	}
	return out, nil
})

func checkSchema(name, file string, value object) error {
	all, err := schemas()
	if err != nil {
		return err
	}
	err = all[name].Validate(value)
	var invalid *jsonschema.ValidationError
	if !errors.As(err, &invalid) {
		return err
	}
	return fmt.Errorf("%s does not match the schema: %s", file, summarise(invalid))
}

// summarise reports the most specific failures. A failed anyOf lists every
// branch, so only the deepest locations are useful.
func summarise(e *jsonschema.ValidationError) string {
	depth := 0
	var found []string
	var walk func(*jsonschema.ValidationError)
	walk = func(e *jsonschema.ValidationError) {
		for _, cause := range e.Causes {
			walk(cause)
		}
		if len(e.Causes) > 0 || len(e.InstanceLocation) < depth {
			return
		}
		if len(e.InstanceLocation) > depth {
			depth, found = len(e.InstanceLocation), nil
		}
		lines := strings.Split(strings.TrimSpace(e.Error()), "\n")
		found = append(found, strings.TrimPrefix(strings.TrimSpace(lines[len(lines)-1]), "- "))
	}
	walk(e)
	slices.Sort(found)
	found = slices.Compact(found)
	return strings.Join(found[:min(len(found), 3)], "; ")
}

// withoutNewSources returns the catalog with source types newer than the schema
// swapped for a local path. header checks those sources itself.
func withoutNewSources(m object) object {
	entries, _ := m["plugins"].([]any)
	out := make([]any, len(entries))
	for i, v := range entries {
		e, _ := v.(object)
		source, _ := e["source"].(object)
		if kind := str(source, "source"); kind == "archive" || kind == "command" {
			e = maps.Clone(e)
			e["source"] = "./x"
		}
		out[i] = e
	}
	clone := maps.Clone(m)
	clone["plugins"] = out
	return clone
}

// checkSection validates a component file against that part of the manifest
// schema. The servers or hooks may be at the top level or under key.
func checkSection(key, file string, content object) error {
	var section any = content
	if inner, ok := content[key]; ok {
		section = inner
	}
	return checkSchema(pluginSchema, file, object{"name": "plugin", key: section})
}
