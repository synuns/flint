package settings

import (
	_ "embed"

	"github.com/synuns/flint/lib/dashboard"
)

//go:embed serve_settings.tmpl.html
var serveSettingsTmpl string

func init() {
	dashboard.RegisterServeSlot(serveSettingsTmpl)
}
