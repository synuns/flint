package web

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

type catalogEntry struct {
	Ko string `json:"ko"`
	En string `json:"en"`
}

const catalogPath = "../../dashboard/assets/i18n.json"

func loadCatalog(t *testing.T) map[string]catalogEntry {
	t.Helper()
	raw, err := os.ReadFile(catalogPath)
	if err != nil {
		t.Fatalf("i18n.json 읽기 실패: %v", err)
	}
	var cat map[string]catalogEntry
	if err := json.Unmarshal(raw, &cat); err != nil {
		t.Fatalf("i18n.json 파싱 실패: %v", err)
	}
	if len(cat) == 0 {
		t.Fatal("카탈로그가 비어 있음")
	}
	return cat
}

var keyPattern = regexp.MustCompile(`^[a-z][a-z0-9_]*(\.[a-z0-9_]+)+$`)

var emptyEnAllowed = map[string]bool{
	"loop.count_unit":  true,
	"grass.count_unit": true,
	"panel.count_unit": true,
}

func TestCatalogSchema(t *testing.T) {
	for key, e := range loadCatalog(t) {
		if !keyPattern.MatchString(key) {
			t.Errorf("키 형식 위반 %q — 네임스페이스.세그먼트 소문자만 허용", key)
		}
		if strings.TrimSpace(e.Ko) == "" {
			t.Errorf("%q: ko 값 비어 있음", key)
		}
		if strings.TrimSpace(e.En) == "" && !emptyEnAllowed[key] {
			t.Errorf("%q: en 값 비어 있음", key)
		}
	}
}

func TestCatalogSymmetry(t *testing.T) {
	cat := loadCatalog(t)
	missing := 0
	for key, e := range cat {
		if e.Ko == "" || (e.En == "" && !emptyEnAllowed[key]) {
			missing++
			t.Errorf("%q: 언어 누락 (ko=%q en=%q)", key, e.Ko, e.En)
		}
	}
	if missing == 0 {
		t.Logf("전 %d 키 ko/en 대칭", len(cat))
	}
}

func TestNoDuplicateKeys(t *testing.T) {
	raw, err := os.ReadFile(catalogPath)
	if err != nil {
		t.Fatalf("i18n.json 읽기 실패: %v", err)
	}
	dec := json.NewDecoder(strings.NewReader(string(raw)))
	tok, err := dec.Token()
	if err != nil {
		t.Fatalf("루트 토큰 실패: %v", err)
	}
	if d, ok := tok.(json.Delim); !ok || d != '{' {
		t.Fatalf("루트가 JSON 객체가 아님: %v", tok)
	}
	seen := map[string]bool{}
	for dec.More() {
		kt, err := dec.Token()
		if err != nil {
			t.Fatalf("키 토큰 실패: %v", err)
		}
		key := kt.(string)
		if seen[key] {
			t.Errorf("중복 키 %q", key)
		}
		seen[key] = true
		if err := skipJSONValue(dec); err != nil {
			t.Fatalf("%q 값 스킵 실패: %v", key, err)
		}
	}
}

func skipJSONValue(dec *json.Decoder) error {
	tok, err := dec.Token()
	if err != nil {
		return err
	}
	if _, ok := tok.(json.Delim); ok {
		for dec.More() {
			if err := skipJSONValue(dec); err != nil {
				return err
			}
		}
		_, err = dec.Token()
		return err
	}
	return nil
}

func TestNamespaceCoverage(t *testing.T) {
	required := []string{
		"nav.", "hero.", "panel.", "tab.", "loop.",
		"grass.", "settings.", "graph.", "common.",
	}
	cat := loadCatalog(t)
	for _, ns := range required {
		found := false
		for key := range cat {
			if strings.HasPrefix(key, ns) {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("네임스페이스 %s 키 부재", ns)
		}
	}
}

func TestProductionKeyCoverage(t *testing.T) {
	cat := loadCatalog(t)
	attrRe := regexp.MustCompile("data-i18n(?:-[a-z-]+)?=\"([^\"{}]*)\"")
	nsAlt := `(common|nav|hero|panel|tab|loop|grass|settings|graph)\.[a-z0-9_]+(?:\.[a-z0-9_]+)*`
	dqRe := regexp.MustCompile(`"` + nsAlt + `"`)
	sqRe := regexp.MustCompile(`'` + nsAlt + `'`)
	skip := map[string]bool{
		"settings.json": true,
		"grass.metric":  true,
		"grass.range":   true,
	}
	used := map[string]string{}
	scanRoots := []string{"..", "../../dashboard"}
	for _, root := range scanRoots {
		err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			name := d.Name()
			scan := strings.HasSuffix(name, ".tmpl.html") ||
				(strings.HasSuffix(name, ".go") && !strings.HasSuffix(name, "_test.go")) ||
				(strings.HasSuffix(name, ".js") && name != "chart.vendor.js")
			if !scan {
				return nil
			}
			raw, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			src := string(raw)
			for _, m := range attrRe.FindAllStringSubmatch(src, -1) {
				used[m[1]] = path
			}
			for _, re := range []*regexp.Regexp{dqRe, sqRe} {
				for _, m := range re.FindAllString(src, -1) {
					key := m[1 : len(m)-1]
					if !skip[key] {
						used[key] = path
					}
				}
			}
			return nil
		})
		if err != nil {
			t.Fatalf("운영 코드 스캔 실패: %v", err)
		}
	}
	if len(used) == 0 {
		t.Fatal("사용 키 추출 0건 — 스캔 패턴 점검 필요")
	}
	for key, path := range used {
		if _, ok := cat[key]; !ok {
			t.Errorf("카탈로그 누락 키 %q (%s)", key, path)
		}
	}
	t.Logf("사용 키 %d개 전수 카탈로그 존재 확인", len(used))
}

func TestCoreKeys(t *testing.T) {
	required := []string{
		"common.refresh", "common.empty",
		"nav.dashboard", "nav.graph", "nav.settings",
		"hero.diagnosis", "hero.stat.active", "hero.headline",
		"panel.recall_quality", "panel.token_economy", "panel.pending_queue",
		"tab.health", "tab.pending", "tab.maintenance", "tab.tuning", "tab.ops",
		"loop.title",
		"loop.stage.inject", "loop.stage.recall", "loop.stage.expand",
		"loop.stage.distill", "loop.stage.reinject",
		"grass.title", "grass.metric.recall", "grass.metric.write", "grass.metric.combined",
		"settings.title", "settings.language", "settings.theme",
		"settings.timezone", "settings.window", "settings.auto_refresh",
		"graph.title", "graph.relation.contradicts",
	}
	cat := loadCatalog(t)
	for _, key := range required {
		if _, ok := cat[key]; !ok {
			t.Errorf("핵심 키 부재 %q", key)
		}
	}
}
