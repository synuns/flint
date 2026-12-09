package topbar

import (
	"time"

	"github.com/synuns/flint/lib/db"
)

type TopbarDB struct {
	Name    string
	Current bool
}

type TopbarData struct {
	EngineOK      bool
	EngineKind    string
	EngineVersion string
	Days          int
	Poll          int
	PollOn        bool
	DBs           []TopbarDB
	GeneratedAt   string
}

func newTopbarData(engine db.EngineInfo, engineOK bool, dbs []TopbarDB, days, poll int, generatedAt string) *TopbarData {
	return &TopbarData{
		EngineOK:      engineOK,
		EngineKind:    engine.Kind,
		EngineVersion: engine.Version,
		Days:          days,
		Poll:          poll,
		PollOn:        poll > 0,
		DBs:           dbs,
		GeneratedAt:   time.Now().Format("06.01.02"),
	}
}
