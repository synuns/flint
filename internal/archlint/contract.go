package archlint

func LayerRules() ([]Rule, []string) {
	rules := []Rule{
		{Dir: "lib/wire", Allow: []string{"lib/i18n", "lib/store", "lib/db", "lib/ops", "internal/testengine"}},
		{Dir: "lib/store"},
		{Dir: "lib/sqlfs"},
		{Dir: "lib/i18n", Allow: []string{"lib/knowledge", "lib/wire"}},
		{Dir: "lib/db", Allow: []string{"lib/sqlfs", "lib/store", "lib/wire", "lib/ops", "internal/testengine"}},
		{Dir: "lib/engine", Allow: []string{"lib/db"}},
		{Dir: "lib/backup", Allow: []string{"lib/db", "internal/testengine"}},
		{Dir: "lib/query", Allow: []string{"lib/store", "lib/sqlfs"}},
		{Dir: "lib/render", Allow: []string{"lib/query", "lib/store"}},
		{Dir: "lib/vault", Allow: []string{"lib/db", "lib/render", "lib/store", "internal/testengine"}},
		{Dir: "lib/knowledge", Allow: []string{"lib/backup", "lib/db", "lib/i18n", "lib/query", "lib/render", "lib/store", "lib/wire", "lib/sqlfs", "internal/testengine"}},
		{Dir: "lib/ops", Allow: []string{"lib/backup", "lib/db", "lib/engine", "lib/i18n", "lib/knowledge", "lib/query", "lib/render", "lib/store", "lib/wire", "internal/testengine"}},
		{Dir: "lib/tui", Allow: []string{"lib/db", "lib/i18n", "lib/knowledge", "lib/ops", "lib/render", "lib/store", "lib/wire"}},
		{Dir: "lib/dashboard", Allow: []string{"lib/db", "lib/knowledge", "lib/ops", "lib/render", "lib/store", "lib/wire", "internal/testengine"}},
		{Dir: "lib/mcp", Allow: []string{"lib/db", "lib/knowledge", "lib/query", "lib/store", "lib/wire", "internal/testengine"}},
		{Dir: "lib/cli", Allow: []string{"lib", "data", "internal/testengine"}},
		{Dir: "cmd/flint", Allow: []string{"lib/cli", "lib/mcp"}},
	}
	exceptions := []string{}
	return rules, exceptions
}
