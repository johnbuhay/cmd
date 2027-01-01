package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
)

const market = ".claude-plugin/marketplace.json"

func start(t *testing.T) {
	t.Helper()
	t.Chdir(t.TempDir())
	invoke(t, 0, "init", "--owner", "Team", "--name", "demo")
}

func put(t *testing.T, file, data string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(file), 0755); err != nil {
		t.Fatal(err)
	}
	write(t, file, data)
}

// H1
func TestBrokenComponentsFail(t *testing.T) {
	for name, c := range map[string]struct{ manifest, file, data string }{
		"referenced hooks": {`,"hooks":"./h.json"`, "h.json", "not json"},
		"referenced mcp":   {`,"mcpServers":["./m.json"]`, "m.json", "{"},
		"custom skills":    {`,"skills":"./more"`, "more/bad/SKILL.md", "no frontmatter"},
		"command":          {"", "commands/c.md", "---\ndescription: a: b\n---\n"},
		"agent":            {"", "agents/a.md", "---\nname: [\n---\n"},
		"custom command":   {`,"commands":"./extra.md"`, "extra.md", "---\n: [\n---\n"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			put(t, ".claude-plugin/plugin.json", `{"name":"p","description":"d"`+c.manifest+`}`)
			put(t, c.file, c.data)
			invoke(t, 1, "plugin-validate", "--strict")
		})
	}
	t.Run("agent without frontmatter warns", func(t *testing.T) {
		t.Chdir(t.TempDir())
		put(t, ".claude-plugin/plugin.json", `{"name":"p","description":"d"}`)
		put(t, "agents/a.md", "# agent\n")
		put(t, "commands/c.md", "# command without frontmatter is fine\n")
		invoke(t, 0, "plugin-validate")
		invoke(t, 1, "plugin-validate", "--strict")
	})
}

// M1
func TestConcurrentAdds(t *testing.T) {
	start(t)
	var wg sync.WaitGroup
	for i := range 20 {
		wg.Go(func() {
			n := "p" + strconv.Itoa(i)
			invoke(t, 0, "plugin-add", "org/"+n, "--source", "github", "--name", n)
		})
	}
	wg.Wait()
	var m struct{ Plugins []any }
	if err := json.Unmarshal([]byte(contents(t, market)), &m); err != nil || len(m.Plugins) != 20 {
		t.Fatal(err, len(m.Plugins))
	}
	if _, err := os.Stat(market + ".lock"); !os.IsNotExist(err) {
		t.Fatal("lock remains")
	}
}

// M2
func TestCatalogsClaudeAccepts(t *testing.T) {
	t.Chdir(t.TempDir())
	put(t, market, `{"name":"demo","owner":{"name":"T"},"plugins":[{"name":"r","source":{"source":"github","repo":"o/r"}}]}`)
	invoke(t, 0, "validate", "--strict")
	put(t, market, `{"name":"demo","owner":{"name":"T"},"plugins":[{"name":"l","source":"./plugins/l","strict":false,"description":"d"}]}`)
	if err := os.MkdirAll("plugins/l", 0755); err != nil {
		t.Fatal(err)
	}
	invoke(t, 0, "validate", "--strict")
}

// M3, L3
func TestUpdateKeepsTextAndMode(t *testing.T) {
	start(t)
	put(t, market, `{"name":"demo","zeta":"R&D <team>","owner":{"url":"u","name":"T"},"plugins":[],"alpha":1.50}`)
	if err := os.Chmod(market, 0664); err != nil {
		t.Fatal(err)
	}
	invoke(t, 0, "plugin-add", "o/r", "--source", "github", "--name", "r")
	got := contents(t, market)
	last := -1
	for _, want := range []string{`"name": "demo"`, `"R&D <team>"`, `"url": "u"`, `"name": "T"`, `"plugins"`, `"alpha": 1.50`} {
		i := strings.Index(got, want)
		if i <= last {
			t.Fatalf("%s missing or moved: %s", want, got)
		}
		last = i
	}
	if info, _ := os.Stat(market); info.Mode().Perm() != 0664 {
		t.Fatal(info.Mode())
	}
	put(t, market, `{"name":"demo","a":1,"a":2,"owner":{"name":"T"},"plugins":[]}`)
	if got := invoke(t, 1, "validate"); !strings.Contains(got, "duplicate key") {
		t.Fatal(got)
	}
}

// L1, L2
func TestDryRunAndRecovery(t *testing.T) {
	start(t)
	invoke(t, 0, "plugin-init", "s")
	invoke(t, 0, "plugin-add", "plugins/s")
	put(t, "plugins/s/locked/f", "x")
	if err := os.Chmod("plugins/s/locked", 0555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod("plugins/s/locked", 0755) })
	if os.Getuid() != 0 {
		if got := invoke(t, 1, "plugin-remove", "s", "--delete"); !strings.Contains(got, "by hand") {
			t.Fatal(got)
		}
	}
	if err := os.Rename(market, "real.json"); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("../real.json", market); err != nil {
		t.Fatal(err)
	}
	invoke(t, 1, "plugin-add", "o/r", "--source", "github", "--name", "r", "--dry-run")
}

// L4, L5
func TestSkillNameAndJSONPosition(t *testing.T) {
	t.Chdir(t.TempDir())
	put(t, ".claude-plugin/plugin.json", `{"name":"p","description":"d"}`)
	put(t, "skills/one/SKILL.md", "---\nname: other\ndescription: d\n---\n")
	invoke(t, 1, "plugin-validate", "--strict")
	if got := invoke(t, 2, "validate", "--bogus", "--json"); !json.Valid([]byte(got)) {
		t.Fatal(got)
	}
}
