package cli

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"strings"

	"go.yaml.in/yaml/v3"
)

var errNoFrontmatter = errors.New("missing YAML frontmatter")

// paths returns the manifest's paths for a component, cleaned for fs use.
func paths(m object, key string) []string {
	items, ok := m[key].([]any)
	if !ok {
		items = []any{m[key]}
	}
	var out []string
	for _, item := range items {
		if s, ok := item.(string); ok {
			out = append(out, path.Clean(s))
		}
	}
	return out
}

// contents reads the files Claude Code loads, in default and manifest paths.
func (o *options) contents(r *os.Root, m object) error {
	dirs, err := fs.ReadDir(r.FS(), "skills")
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	for _, item := range dirs {
		if strings.HasPrefix(item.Name(), ".") {
			continue
		}
		if !item.IsDir() {
			return fmt.Errorf("expected skill directory skills/%s", item.Name())
		}
		if err := o.skill(r, "skills/"+item.Name()); err != nil {
			return err
		}
	}
	// A custom path is one skill or a directory of skills.
	for _, dir := range paths(m, "skills") {
		found := []string{dir}
		if _, err := r.Stat(path.Join(dir, "SKILL.md")); err != nil {
			if found, err = fs.Glob(r.FS(), path.Join(dir, "*", "SKILL.md")); err != nil {
				return err
			}
			for i := range found {
				found[i] = path.Dir(found[i])
			}
		}
		for _, d := range found {
			if err := o.skill(r, d); err != nil {
				return err
			}
		}
	}
	for _, kind := range []string{"commands", "agents"} {
		for _, root := range append([]string{kind}, paths(m, kind)...) {
			err := fs.WalkDir(r.FS(), root, func(file string, d fs.DirEntry, err error) error {
				if err != nil || d.IsDir() || path.Ext(file) != ".md" {
					return err
				}
				data, err := r.ReadFile(file)
				if err != nil {
					return err
				}
				_, err = frontmatter(data)
				if errors.Is(err, errNoFrontmatter) {
					if kind == "agents" {
						o.warnings = append(o.warnings, str(m, "name")+": "+file+": "+err.Error())
					}
					return nil
				}
				if err != nil {
					return fmt.Errorf("%s: %w", file, err)
				}
				return nil
			})
			if err != nil && !errors.Is(err, fs.ErrNotExist) {
				return err
			}
		}
	}
	for _, key := range []string{"hooks", "mcpServers", "lspServers"} {
		for _, file := range paths(m, key) {
			if path.Ext(file) != ".json" {
				continue
			}
			content, err := read(r, file)
			if err == nil {
				err = checkSection(key, file, content)
			}
			if err != nil {
				return err
			}
		}
	}
	return nil
}

func (o *options) skill(r *os.Root, dir string) error {
	file := path.Join(dir, "SKILL.md")
	data, err := r.ReadFile(file)
	if err != nil {
		return err
	}
	meta, err := frontmatter(data)
	if err != nil {
		return fmt.Errorf("%s: %w", file, err)
	}
	name := str(meta, "name")
	if !validName(name) || strings.TrimSpace(str(meta, "description")) == "" {
		return fmt.Errorf("%s: expected frontmatter name and description", file)
	}
	if dir != "." && name != path.Base(dir) {
		o.warnings = append(o.warnings, file+": name does not match its directory")
	}
	return nil
}

func frontmatter(data []byte) (object, error) {
	lines := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
	if lines[0] == "---" {
		for i := 1; i < len(lines); i++ {
			if lines[i] == "---" {
				var meta object
				err := yaml.Unmarshal([]byte(strings.Join(lines[1:i], "\n")), &meta)
				return meta, err
			}
		}
	}
	return nil, errNoFrontmatter
}
