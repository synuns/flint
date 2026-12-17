package knowledge

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/synuns/flint/lib/render"
)

type SourcedItem struct {
	Source  string
	Ref     string
	Kind    string
	Topic   string
	Summary string
	Claim   string
	Date    string
}

const incidentBufferMax = 64 << 10
const incidentSummaryRunes = 80

type incidentRecord struct {
	Kind    string `json:"kind"`
	Tool    string `json:"tool"`
	Agent   string `json:"agent"`
	Command string `json:"command"`
	Context string `json:"context"`
}

func ParseIncidentLines(data []byte) []SourcedItem {
	var items []SourcedItem
	var buf strings.Builder
	start := 0
	line := 0
	for len(data) > 0 {
		var phys []byte
		if idx := bytes.IndexByte(data, '\n'); idx >= 0 {
			phys = data[:idx]
			data = data[idx+1:]
		} else {
			phys = data
			data = nil
		}
		line++
		if buf.Len() == 0 {
			if len(strings.TrimSpace(string(phys))) == 0 {
				continue
			}
			start = line
		}
		if buf.Len() > 0 {
			buf.WriteByte('\n')
		}
		buf.Write(phys)
		if buf.Len() > incidentBufferMax {
			buf.Reset()
			continue
		}
		var rec incidentRecord
		if !lenientUnmarshalJSON([]byte(buf.String()), &rec) {
			continue
		}
		buf.Reset()
		if rec.Kind == "rule-block" || rec.Kind == "rule-rewrite" {
			items = append(items, incidentItem(rec, start))
		}
	}
	return items
}

func incidentItem(rec incidentRecord, start int) SourcedItem {
	tool := rec.Tool
	if tool == "" {
		tool = rec.Agent
	}
	command := rec.Command
	if command == "" {
		command = rec.Context
	}
	return SourcedItem{
		Source:  "incident",
		Ref:     fmt.Sprintf("incident:L%d", start),
		Kind:    rec.Kind,
		Topic:   strings.TrimSpace("incident " + rec.Kind + " " + tool),
		Summary: render.TruncateRunes(command, incidentSummaryRunes),
		Claim:   "lesson",
	}
}

func lenientUnmarshalJSON(data []byte, v any) bool {
	if err := json.Unmarshal(data, v); err == nil {
		return true
	}
	return json.Unmarshal(escapeRawStringControls(data), v) == nil
}

func escapeRawStringControls(data []byte) []byte {
	out := make([]byte, 0, len(data)+8)
	inString := false
	for i := 0; i < len(data); i++ {
		c := data[i]
		if inString {
			if c == '\\' && i+1 < len(data) {
				out = append(out, c, data[i+1])
				i++
				continue
			}
			switch {
			case c == '\n':
				out = append(out, '\\', 'n')
			case c == '\r':
				out = append(out, '\\', 'r')
			case c == '\t':
				out = append(out, '\\', 't')
			case c < 0x20:
				out = append(out, fmt.Sprintf(`\u%04x`, c)...)
			case c == '"':
				inString = false
				out = append(out, c)
			default:
				out = append(out, c)
			}
			continue
		}
		if c == '"' {
			inString = true
		}
		out = append(out, c)
	}
	return out
}
