package tabs

import (
	_ "embed"

	"github.com/synuns/flint/lib/dashboard"
)

//go:embed serve_tabs.tmpl.html
var serveTabsTmpl string

func init() {
	dashboard.RegisterServeSlot(serveTabsTmpl)
}
