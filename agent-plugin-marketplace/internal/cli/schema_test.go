package cli

import (
	"strings"
	"testing"
)

func TestPluginSchema(t *testing.T) {
	for name, c := range map[string]struct{ manifest, file, data string }{
		"manifest":         {`,"dependencies":"x"`, "", ""},
		"default hooks":    {"", "hooks/hooks.json", `{"hooks":{"PreToolUse":"x"}}`},
		"referenced hooks": {`,"hooks":"./h.json"`, "h.json", `{"hooks":{"PreToolUse":[{"hooks":[{"type":"nope"}]}]}}`},
		"mcp":              {"", ".mcp.json", `{"mcpServers":{"s":{"command":5}}}`},
		"lsp":              {"", ".lsp.json", `{"go":{"args":[]}}`},
	} {
		t.Run(name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			put(t, ".claude-plugin/plugin.json", `{"name":"p","description":"d"`+c.manifest+`}`)
			if c.file != "" {
				put(t, c.file, c.data)
			}
			if got := invoke(t, 1, "plugin-validate"); !strings.Contains(got, "schema") {
				t.Fatal(got)
			}
		})
	}
}

func TestMarketplaceSchema(t *testing.T) {
	t.Chdir(t.TempDir())
	put(t, market, `{"name":"demo","owner":{"name":"T"},"plugins":[{"name":"r","source":{"source":"github","repo":"o/r"},"tags":"x"}]}`)
	if got := invoke(t, 1, "validate"); !strings.Contains(got, "/plugins/0/tags") {
		t.Fatal(got)
	}
}
