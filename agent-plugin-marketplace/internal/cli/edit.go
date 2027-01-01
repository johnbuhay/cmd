package cli

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Keep extension fields and full JSON number precision when editing manifests.
type object = map[string]any

func str(m object, key string) string { s, _ := m[key].(string); return s }

// Publish complete files only. Hard-link creation cannot overwrite a concurrent init.
func save(r *os.Root, path string, m object, create bool, order keyOrder) error {
	var compact, data bytes.Buffer
	if err := encode(&compact, m, order); err != nil {
		return err
	}
	if err := json.Indent(&data, compact.Bytes(), "", "  "); err != nil {
		return err
	}
	data.WriteByte('\n')
	mode := fs.FileMode(0644)
	if !create {
		info, err := r.Lstat(path)
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("%s must be a regular file", path)
		}
		mode = info.Mode().Perm()
	}
	tmp := path + "." + rand.Text()
	f, err := r.OpenFile(tmp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode)
	if err != nil {
		return err
	}
	defer r.Remove(tmp)
	_, err = f.Write(data.Bytes())
	if err == nil && !create {
		err = f.Chmod(mode) // The umask may have narrowed it.
	}
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if create {
		return r.Link(tmp, path)
	}
	return r.Rename(tmp, path)
}

// lock serialises catalog updates between processes. If the lock cannot be
// created for another reason, reading or writing the catalog reports it.
func lock(r *os.Root, path string) (func(), error) {
	name := path + ".lock"
	for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		f, err := r.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
		if err == nil {
			_ = f.Close()
			return func() { _ = r.Remove(name) }, nil
		}
		if !errors.Is(err, fs.ErrExist) {
			return func() {}, nil
		}
		if time.Now().After(deadline) {
			return nil, fmt.Errorf("%s exists: another run is writing, or delete it if none is", name)
		}
	}
}

// catalog reads the marketplace for an update, holding the lock unless it is a dry run.
func (o *options) catalog(r *os.Root) (object, keyOrder, func(), error) {
	unlock := func() {}
	if !o.dry {
		var err error
		if unlock, err = lock(r, o.market()); err != nil {
			return nil, nil, nil, err
		}
	}
	m, order, err := readOrdered(r, o.market())
	if err == nil {
		var info fs.FileInfo
		if info, err = r.Lstat(o.market()); err == nil && !info.Mode().IsRegular() {
			err = fmt.Errorf("%s must be a regular file", o.market())
		}
	}
	if err == nil {
		err = header(m)
	}
	if err != nil {
		unlock()
		return nil, nil, nil, err
	}
	return m, order, unlock, nil
}

func (o *options) metadata() object {
	m := object{}
	if o.description != "" {
		m["description"] = o.description
	}
	if o.version != "" {
		m["version"] = o.version
	}
	return m
}

func absent(path string) error {
	_, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	return fmt.Errorf("%s already exists", path)
}

func directory(r *os.Root, path string) error {
	if err := r.Mkdir(path, 0755); err != nil && !errors.Is(err, fs.ErrExist) {
		return err
	}
	return realDir(r, path)
}

func realDir(r *os.Root, path string) error {
	info, err := r.Lstat(path)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("%s must be a directory, not a symlink or file", path)
	}
	return nil
}

func (o *options) initMarket(path string) error {
	abs, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	if o.name == "" {
		o.name = filepath.Base(abs)
	}
	owner := object{"name": o.owner}
	if o.email != "" {
		owner["email"] = o.email
	}
	m := object{"name": o.name, "owner": owner, "plugins": []any{}}
	if meta := o.metadata(); len(meta) > 0 {
		m["metadata"] = meta
	}
	if err := header(m); err != nil {
		return err
	}
	if err := absent(filepath.Join(path, o.market())); err != nil {
		return err
	}
	if !o.dry {
		if err := os.MkdirAll(path, 0755); err != nil {
			return err
		}
	}
	r, err := os.OpenRoot(path)
	if o.dry && errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer r.Close()
	for _, d := range []string{"plugins", manifestDir} {
		if o.dry {
			if err := realDir(r, d); err != nil && !errors.Is(err, fs.ErrNotExist) {
				return err
			}
			continue
		}
		if err := directory(r, d); err != nil {
			return err
		}
	}
	if o.dry {
		return nil
	}
	keep, err := r.OpenFile("plugins/.gitkeep", os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
	if err == nil {
		if err := keep.Close(); err != nil {
			return err
		}
	} else if !errors.Is(err, fs.ErrExist) {
		return err
	}
	return save(r, o.market(), m, true, nil)
}

func (o *options) initPlugin(name string) error {
	if !validName(name) {
		return fmt.Errorf("invalid plugin name %q", name)
	}
	path := filepath.Join("plugins", name)
	if err := absent(path); err != nil {
		return err
	}
	dirs := []string{manifestDir}
	files := map[string]object{}
	for _, component := range o.with {
		switch component {
		case "skills", "commands", "agents", "output-styles":
			dirs = append(dirs, component)
		case "hooks":
			dirs = append(dirs, "hooks")
			files["hooks/hooks.json"] = object{"hooks": object{}}
		case "mcp":
			files[".mcp.json"] = object{"mcpServers": object{}}
		case "lsp":
			files[".lsp.json"] = object{}
		default:
			return fmt.Errorf("unknown component %q", component)
		}
	}
	root, err := os.OpenRoot(".")
	if err != nil {
		return err
	}
	defer root.Close()
	if o.dry {
		err := realDir(root, "plugins")
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		return err
	}
	if err := directory(root, "plugins"); err != nil {
		return err
	}
	if err := root.Mkdir(path, 0755); err != nil {
		return err
	}
	r, err := root.OpenRoot(path)
	if err != nil {
		return err
	}
	defer r.Close()
	for _, d := range dirs {
		if err := directory(r, d); err != nil {
			return err
		}
		if d != manifestDir && d != "hooks" {
			if err := r.WriteFile(d+"/.gitkeep", nil, 0644); err != nil {
				return err
			}
		}
	}
	for file, m := range files {
		if err := save(r, file, m, true, nil); err != nil {
			return err
		}
	}
	m := o.metadata()
	m["name"] = name
	return save(r, o.manifest(), m, true, nil)
}

func (o *options) register(path string) error {
	r, err := os.OpenRoot(".")
	if err != nil {
		return err
	}
	defer r.Close()
	m, order, unlock, err := o.catalog(r)
	if err != nil {
		return err
	}
	defer unlock()
	entry, err := o.entry(r, path)
	if err != nil {
		return err
	}
	m["plugins"] = append(m["plugins"].([]any), entry)
	if err := header(m); err != nil {
		return err
	}
	if o.dry {
		return nil
	}
	return save(r, o.market(), m, false, order)
}

func (o *options) remove(name string) error {
	r, err := os.OpenRoot(".")
	if err != nil {
		return err
	}
	defer r.Close()
	m, order, unlock, err := o.catalog(r)
	if err != nil {
		return err
	}
	defer unlock()
	entries := m["plugins"].([]any)
	for i, v := range entries {
		e := v.(object)
		if str(e, "name") != name {
			continue
		}
		path := "plugins/" + name
		if o.del {
			if str(e, "source") != "./"+path {
				return fmt.Errorf("deletion requires source ./%s", path)
			}
			for _, d := range []string{"plugins", path, manifestDir, path + "/" + manifestDir} {
				if err := realDir(r, d); err != nil {
					return err
				}
			}
			p, err := read(r, path+"/"+o.manifest())
			if err != nil {
				return err
			}
			if str(p, "name") != name {
				return fmt.Errorf("plugin identity mismatch")
			}
			for j, other := range entries {
				s := strings.ToLower(strings.TrimPrefix(str(other.(object), "source"), "./"))
				if i != j && s != "" && (strings.HasPrefix(s+"/", path+"/") || strings.HasPrefix(path+"/", s+"/")) {
					return fmt.Errorf("shared plugin directory")
				}
			}
		}
		if o.dry {
			return nil
		}
		m["plugins"] = append(entries[:i], entries[i+1:]...)
		if err := save(r, o.market(), m, false, order); err != nil {
			return err
		}
		if o.del {
			if err := r.RemoveAll(path); err != nil {
				return fmt.Errorf("unregistered but deletion failed, remove %s by hand: %w", path, err)
			}
		}
		return nil
	}
	return fmt.Errorf("plugin %q is not registered", name)
}

func (o *options) entry(r *os.Root, path string) (object, error) {
	if o.source != "local" {
		return o.remoteEntry(path)
	}
	if o.name != "" || o.description != "" || len(o.fields()) != 0 {
		return nil, errors.New("local plugins use manifest metadata, select --source for remote options")
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	cwd, err := os.Getwd()
	if err != nil {
		return nil, err
	}
	rel, err := filepath.Rel(cwd, abs)
	if err != nil {
		return nil, err
	}
	if !filepath.IsLocal(rel) || rel == "." {
		return nil, fmt.Errorf("plugin must be inside the marketplace")
	}
	p, err := o.inspect(r, rel, nil)
	if err != nil {
		return nil, err
	}
	entry := object{"name": p["name"], "source": "./" + filepath.ToSlash(rel)}
	if s := str(p, "description"); s != "" {
		entry["description"] = s
	}
	return entry, nil
}
