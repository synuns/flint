# 구조 관리 체계 — 설계+플랜 (2026-12-10)

상태: active

**Detail:** tests · **Target-min:** 11 · **Spec:** 이 문서 §설계·§Ruling

**전역 제약:** 언어 Go(스크립트 1건 Python). 테스트 `go test ./<pkg> -count=1`.
`make ci` 통과 필수. 신규 코드 주석 금지(하우스 룰). 예시·픽스처는 합성 데이터만.
튜닝값 불변(thresholds.go+meta). 커밋 작성자는 로컬 git config noreply 고정값.

## 배경

- 감사·리뷰(2026-12-10, go list 실측 보정): 임포트 방향 규칙적·순환 0.
  문제는 (1) 위생 — 루트 PNG 26장·`.playwright-mcp/` 29파일 커밋, docs/plans에
  `*.json` 빌드 산출물 16개, (2) 계약 부재 — 층위 규칙을 강제하는 검사 없음
  (check_llm_imports.py는 llmsdk 1건만), (3) lib/cli 평면(비테스트 40파일·
  alias 잔재 비테스트 7파일 249줄), (4) lib/mcp→lib/cli 역류(serve.go·tools.go,
  심볼 4개).
- 레퍼런스: go.dev/modules/layout(internal 권장·pkg 비권장)·matklad
  ARCHITECTURE.md·syncthing(lib+internal 병용 선례).

## Ruling

1. lib→internal 대이동 기각 — 외부 계약 동결(cmd/flint·install.sh·brew)·ldflags
   `-X lib/cli.version`·go:embed 9곳(lib·cmd) 조용 파괴·병렬 main 루프 충돌.
2. golangci-lint 기각(신규 의존) — internal/doclint(계약 테스트) 선례로 자체 구현.
3. lib/cli 전면 분할은 별도 마일스톤 — 이번엔 alias 병합+규약 문서화만.
4. 루트 PNG·.playwright-mcp는 git rm+ignore(실DB 스크린샷 가능성). 이미 발행된
   이력 재작성은 금지.
5. mcp→cli 수리는 주입화(이동 없음) — cmd/flint가 cli·mcp 양쪽 임포트.
6. plans의 완결 md 아카이빙은 범위 외(완결 판정 기준 비결정적) — *.json만 이동.
7. 파견 순서 T0→T1→T2→(T3·T10)→T11, T3는 T4 후 — 같은 패키지 컴파일·계약
   순차를 코디네이터가 강제(prune가 내린 예시 기반 엣지 대체).

## 설계

3축+표적 재배치. (1) 계약: `internal/archlint` 계약 테스트가 층위 DAG를 강제
(go/parser로 임포트 추출, doclint와 동일 방식). (2) 위생:
`scripts/check_structure.py`가 루트·plans 규칙 검사, make ci 편입.
(3) 지도: 루트 ARCHITECTURE.md + docs/README.md 색인. 재배치: plans 산출물
아카이브·alias 병합·ops embed assets/ 이동·mcp 주입화.

층위 계약(DAG — `go list ./lib/... ./cmd/...` 실측 정합, `>` 뒤 = 허용 임포트):

```
지반    wire>i18n,store · store>(std) · sqlfs>(std) · i18n>(std)
인프라  db>sqlfs,store,wire · engine>db · backup>db · query>store · render>query,store · vault>db,render,store
도메인  knowledge>backup,db,i18n,query,render,store,wire · ops>backup,db,engine,i18n,knowledge,query,render,store,wire
표면    tui>knowledge,ops,render,+grep실측하층 · dashboard(+components)>db,knowledge,ops,render,store,wire
        mcp>grep실측하층(cli 제외)
합성    cli>lib 전체 · cmd/flint>cli,mcp
불변식  lib/cli를 임포트하는 것은 cmd/flint뿐 (예외 lib/mcp→cli — T10에서 제거)
```

규칙 적용: 파일 경로에 최장 접두사로 매칭되는 Rule의 Allow에 없는 flint 내부
임포트는 위반. 임포트 대상이 매칭된 Rule.Dir 자신이거나 그 하위 경로면 허용
(서브트리 면제). 표준라이브러리·외부
모듈은 항상 허용. 매칭되는 Rule이 없는 lib 내부 경로는 위반(unmatched —
신규 패키지는 규칙 등록 필수). _test.go 포함 전 .go 파일 검사.

검증 함정: ldflags 버전 변수 lib/cli 잔류(이동 없음). embed 변경 1곳(lib/ops).
doclint plans_index·makefile 계약 테스트 동반 갱신.

```mermaid
flowchart LR
  A["archlint 계약 테스트"] --> CI["make ci"]
  B["check_structure.py"] --> CI
  DAG["층위 DAG 테이블"] --> A
  CI --> G["ARCHITECTURE.md·docs 색인"]
  H["위생 git rm·gitignore"] --> B
  M["mcp 주입화"] --> A
```

## 파일 구조

- `internal/archlint/imports.go` — ExtractImports·Check 순수 함수
- `internal/archlint/contract.go` — LayerRules 계약 테이블
- `internal/archlint/{imports,contract}_test.go` — 단위·계약 테스트
- `scripts/check_structure.py` + `scripts/test_check_structure.py` — 위생 검사
- `ARCHITECTURE.md` — 진입점·층위·디렉터리 지도·규약
- `docs/README.md` — docs 색인
- `lib/cli/{ops,wire,knowledge,render}_seams.go` — alias 병합 결과(비테스트 alias 7파일 삭제)
- `lib/ops/assets/dashboard.tmpl.html` — 템플릿 이동처
- `lib/mcp/{serve,tools,*_test}.go`·`cmd/flint/main.go` — 주입화
- `Makefile`·`.gitignore`·`docs/plans/README.md`·`internal/doclint/makefile_test.go`

## 태스크 그래프

```mermaid
flowchart LR
  T1["archlint 코어"]
  T2["계약 테이블+walker"]
  T3["make ci 편입"]
  T4["check_structure.py"]
  T5["위생 적용"]
  T6["plans 아카이브"]
  T7["alias 병합"]
  T8["ops embed 이동"]
  T9["mcp 주입화"]
  T10["예외 제거"]
  T11["구조 지도 문서"]
  %% taskgraph
  T1
  T2
  T2
  T3
  T4
  T3
  T2
  T10
  T9 --> T10
  T3 --> T11
```

```mermaid
%% schedule
gantt
  title Predicted schedule (mm:ss)
  dateFormat X
  axisFormat %M:%S
  section lane 1
  T7 alias 병합 :t7, 0, 175s
  section lane 2
  T9 mcp 주입화 :t9, 0, 127s
  T10 예외 제거 :t10, 127, 102s
  section lane 3
  T1 archlint 코어 :t1, 0, 102s
  T11 구조 지도 문서 :t11, 102, 102s
  section lane 4
  T2 계약 테이블+walker :t2, 0, 102s
  section lane 5
  T3 make ci 편입 :t3, 0, 102s
  section lane 6
  T4 check_structure.py :t4, 0, 102s
  section lane 7
  T5 위생 적용 :t5, 0, 102s
  section lane 8
  T6 plans 아카이브 :t6, 0, 102s
  section lane 9
  T8 ops embed 이동 :t8, 0, 102s
```

critical path: T9 → T10 (3.8 min) · peak width 9 · predicted build 3.8 min · predicted total ≈ 7.3 min

### T1 archlint 코어 · Complexity 4 (O-1) · Est. context 26k
**Owns:** internal/archlint/imports.go, internal/archlint/imports_test.go
**Components:** 1 · **LOC owned:** 90 · **Tests:** fast · **Model:** sonnet · **Est. time:** 3 min
**Produces:** ExtractImports(src []byte) ([]string, error) · Check(rules []Rule, path string, imports []string) []Violation · Rule{Dir string; Allow []string} · Violation{Path, Import string}
e.g. ExtractImports("package m\nimport \"github.com/synuns/flint/lib/cli\"\n") -> ["github.com/synuns/flint/lib/cli"]
e.g. Check([]Rule{{Dir:"lib/db",Allow:[]string{"lib/store"}}}, "lib/db/x.go", []string{"github.com/synuns/flint/lib/cli"}) -> []Violation{{Path:"lib/db/x.go", Import:"github.com/synuns/flint/lib/cli"}}
**Review Focus:** deep(최장 접두사 매칭: lib/db가 lib/dbx보다 먼저 매칭), encoding(임포트 경로 정규화)
**Test code (verbatim):**
```go
func TestExtractImports(t *testing.T) {
	got, err := ExtractImports([]byte("package m\nimport \"github.com/synuns/flint/lib/cli\"\nimport (\n\t\"os\"\n)\n"))
	if err != nil || len(got) != 2 || got[0] != "github.com/synuns/flint/lib/cli" {
		t.Fatalf("got %v %v", got, err)
	}
}

func TestCheckLongestPrefix(t *testing.T) {
	rules := []Rule{{Dir: "lib", Allow: []string{"lib/store"}}, {Dir: "lib/dashboard", Allow: []string{}}}
	v := Check(rules, "lib/dashboard/components/x.go", []string{"github.com/synuns/flint/lib/db", "os"})
	if len(v) != 1 || v[0].Path != "lib/dashboard/components/x.go" {
		t.Fatalf("got %v", v)
	}
}
```
**Steps:** 1 실패 테스트 작성, 2 FAIL 확인, 3 go/parser로 구현, 4 PASS

### T2 계약 테이블+walker · Complexity 4 (O-1) · Est. context 32k
**Owns:** internal/archlint/contract.go, internal/archlint/contract_test.go
**Components:** 1 · **LOC owned:** 130 · **Tests:** slow · **Model:** sonnet · **Est. time:** 4 min
**Consumes:** ExtractImports(src []byte) ([]string, error) (T1) · Check(rules []Rule, path string, imports []string) []Violation (T1)
**Produces:** LayerRules() (rules []Rule, exceptions []string)
e.g. LayerRules() 첫 규칙 -> {Dir:"lib/wire", Allow:[]string{"lib/i18n","lib/store"}}, exceptions -> ["lib/mcp/serve.go -> github.com/synuns/flint/lib/cli"]
**Review Focus:** deep(DAG 누락 패키지 — lib 하위 전 디렉터리 커버·unmatched 위반), encoding(_test.go 포함 파싱)
**Notes:** 테이블은 §설계 DAG 그대로(서브트리 면제·unmatched 포함). tui·mcp 허용목록은 `grep -h 'synuns/flint/lib' lib/<pkg>/*.go | sort -u` 실측에서 cli 제외한 하층 전부.
**Steps:** 1 LayerRules 테이블, 2 walker 테스트(현재 위반=mcp→cli 파일들과 집합 일치), 3 통과, 4 cmd 포함 검사 확인
**Test code (verbatim):**
```go
func TestNoLayerViolations(t *testing.T) {
	rules, exceptions := LayerRules()
	var got []string
	for _, root := range []string{"../../lib", "../../cmd"} {
		filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(p, ".go") {
				return err
			}
			src, _ := os.ReadFile(p)
			imps, _ := ExtractImports(src)
			rel, _ := filepath.Rel("../..", p)
			for _, v := range Check(rules, filepath.ToSlash(rel), imps) {
				got = append(got, v.Path+" -> "+v.Import)
			}
			return nil
		})
	}
	slices.Sort(got)
	want := slices.Clone(exceptions)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Fatalf("위반 %v != 예외 %v", got, want)
	}
}
```

### T3 make ci 편입 · Complexity 2 (O-1) · Est. context 22k
**Owns:** Makefile, internal/doclint/makefile_test.go
**Components:** 1 · **LOC owned:** 10 · **Tests:** fast · **Model:** sonnet · **Est. time:** 1.5 min
**Consumes:** LayerRules() (rules []Rule, exceptions []string) (T2) · violations(paths: list[str]) -> list[str] (T4)
**Produces:** make ci 편입 — ci 타깃에 `go test ./internal/archlint -count=1`와 `python3 scripts/check_structure.py` 라인 추가
**Review Focus:** protocol(ci 파이프라인 순서 — 기존 python 검사 뒤 gofmt 앞)
**Notes:** internal/doclint/makefile_test.go가 ci 구성을 단언하면 계약에 두 라인 반영.
**Steps:** 1 makefile_test에 기대 라인 추가(실패), 2 Makefile ci 편입, 3 go test ./internal/doclint PASS, 4 make ci PASS

### T4 check_structure.py · Complexity 3 (O-1) · Est. context 26k
**Owns:** scripts/check_structure.py, scripts/test_check_structure.py
**Components:** 1 · **LOC owned:** 80 · **Tests:** fast · **Model:** sonnet · **Est. time:** 2.5 min
**Produces:** violations(paths: list[str]) -> list[str]
e.g. violations(["x.png", "assets/logo.png", "lib/dashboard/assets/favicon.png", "docs/plans/a.json", "docs/plans/archive/r.json", ".playwright-mcp/b.yml"]) -> ["png outside assets: x.png", "plans json: docs/plans/a.json", "playwright tracked: .playwright-mcp/b.yml"]
**Review Focus:** file(허용 접두사 lib/dashboard/assets/·assets/·docs/plans/archive 면제), protocol(exit 1·위반 출력)
**Notes:** main은 `git ls-files` 출력 검사, 위반 시 exit 1. plans json은 archive/ 안 면제.
**Test code (verbatim):**
```python
def test_violations(self):
    paths = ["x.png", "assets/logo.png", "lib/dashboard/assets/favicon.png",
             "docs/plans/a.json", "docs/plans/archive/r.json",
             ".playwright-mcp/b.yml", "docs/plans/p.md"]
    assert violations(paths) == ["png outside assets: x.png",
                                 "plans json: docs/plans/a.json",
                                 "playwright tracked: .playwright-mcp/b.yml"]
```
**Steps:** 1 unittest 실패 작성, 2 구현, 3 python3 -m unittest scripts.test_check_structure PASS

### T5 위생 적용 · Complexity 1 (O-1) · Est. context 20k
**Owns:** .gitignore
**Components:** 1 · **LOC owned:** 4 · **Tests:** fast · **Kind:** mechanical · **Model:** haiku · **Est. time:** 1.5 min
**Produces:** 위생 적용 — git rm(루트 PNG·.playwright-mcp 트래킹분) + .gitignore 2룰(`.playwright-mcp/`, `/*.png`)
**Review Focus:** file(허용 png 2종 잔류 확인)
**Test code (verbatim):**
```sh
git ls-files '*.png' | grep -v -e '^lib/dashboard/assets/' -e '^assets/' | wc -l
git ls-files '.playwright-mcp/*' | wc -l
```
기대: 둘 다 0(png 잔류는 lib/dashboard/assets 2종만).
**Steps:** 1 .gitignore 2룰 추가, 2 git rm 대상 PNG·.playwright-mcp, 3 검증 커맨드 0 확인

### T6 plans 아카이브 · Complexity 2 (O-1) · Est. context 22k
**Owns:** docs/plans/README.md
**Components:** 1 · **LOC owned:** 20 · **Tests:** fast · **Kind:** mechanical · **Model:** haiku · **Est. time:** 1.5 min
**Produces:** plans 아카이브 — docs/plans/*.json 16개 → docs/plans/archive/ 이동 + 색인 정합
**Review Focus:** file(색인=활성 md 목록 일치)
**Test code (verbatim):**
```sh
ls docs/plans/*.json 2>/dev/null | wc -l
go test ./internal/doclint -count=1
```
기대: 0, PASS(plans_index·plans_email_scan 계약).
**Steps:** 1 git mv docs/plans/*.json docs/plans/archive/, 2 README.md 색인에서 json 제외 정합, 3 doclint PASS

### T7 alias 병합 · Complexity 2 (O-1) · Est. context 26k
**Owns:** lib/cli/ops_seams.go, lib/cli/wire_seams.go, lib/cli/knowledge_seams.go, lib/cli/render_seams.go
**Components:** 4 · **LOC owned:** 260 · **Tests:** fast · **Kind:** mechanical · **Model:** haiku · **Est. time:** 2.5 min
**Produces:** alias 병합 — ops_alias_{1,2,3}.go→ops_seams.go, cliwire_alias.go→wire_seams.go, knowledge_curation_alias.go·knowledge_alias.go→knowledge_seams.go, render_alias.go→render_seams.go (선언 그대로 이동·import 병합, 구 비테스트 7파일 삭제)
**Review Focus:** state(fn var·type alias 선언 원문 보존)
**Test code (verbatim):**
```sh
ls lib/cli/*alias*.go 2>/dev/null | grep -v _test | wc -l
go test ./lib/cli -count=1
```
기대: 0(doctor_alias_test.go는 테스트로 잔류), PASS.
**Steps:** 1 선언 이동 파일 4개 작성, 2 구 비테스트 7파일 git rm, 3 검증 PASS

### T8 ops embed 이동 · Complexity 1 (O-1) · Est. context 20k
**Owns:** lib/ops/assets/dashboard.tmpl.html, lib/ops/report_html.go
**Components:** 1 · **LOC owned:** 3 · **Tests:** fast · **Kind:** mechanical · **Model:** haiku · **Est. time:** 1.5 min
**Produces:** ops embed 이동 — //go:embed dashboard.tmpl.html → assets/dashboard.tmpl.html (git mv)
**Review Focus:** file(경로 변경 후 템플릿 로드)
**Test code (verbatim):**
```sh
go test ./lib/ops -count=1 -run TestReport
```
기대: PASS.
**Steps:** 1 git mv dashboard.tmpl.html assets/, 2 embed 지시문 갱신, 3 검증 PASS

### T9 mcp 주입화 · Complexity 5 (O-1) · Est. context 38k
**Owns:** lib/mcp/serve.go, lib/mcp/tools.go, lib/mcp/serve_test.go, lib/mcp/tools_test.go, lib/mcp/store_reuse_test.go, lib/mcp/store_reuse_real_test.go, cmd/flint/main.go
**Components:** 2 · **LOC owned:** 120 · **Tests:** fast · **Model:** sonnet · **Est. time:** 4.5 min
**Produces:** mcp 주입화 — cli.VersionString·RunWithStore·OpenServerStore·RegisterMCPServer 4심볼을 mcp 설정 필드(문자열+함수값)로 주입, cmd/flint가 조립
**Review Focus:** protocol(주입 시그니처), state(서버·스토어 생애주기 불변)
**Test code (verbatim):**
```sh
grep -r 'flint/lib/cli' lib/mcp/ | wc -l
go test ./lib/mcp ./lib/cli ./cmd/... -count=1
```
기대: 0, PASS.
**Notes:** 버전 변수는 lib/cli 잔류(ldflags 불변). 테스트의 cli 사용은 가짜 함수값으로 대체.
**Steps:** 1 mcp 설정 구조체에 필드 추가(기본값 제거), 2 serve·tools를 필드 경유로 전환, 3 cmd/flint 조립, 4 테스트 가짜 주입 전환, 5 검증 PASS

### T10 예외 제거 · Complexity 2 (O-1) · Est. context 22k
**Owns:** internal/archlint/contract.go(수정)
**Components:** 1 · **LOC owned:** 6 · **Tests:** slow · **Kind:** mechanical · **Model:** haiku · **Est. time:** 1.5 min
**Consumes:** LayerRules() (rules []Rule, exceptions []string) (T2) · mcp 주입화 — 4심볼 주입 (T9)
**Produces:** archlint 예외 0건 — exceptions를 빈 슬라이스로, mcp allow-list 확정(실측)
**Review Focus:** deep(위반 0 단언)
**Test code (verbatim):**
```sh
go test ./internal/archlint -count=1
```
기대: PASS(TestNoLayerViolations 위반 0건).
**Steps:** 1 contract.go 예외 제거·mcp 규칙 확정, 2 검증 PASS

### T11 구조 지도 문서 · Complexity 3 (O-1) · Est. context 30k
**Owns:** ARCHITECTURE.md, docs/README.md
**Components:** 1 · **LOC owned:** 140 · **Tests:** fast · **Model:** sonnet · **Est. time:** 3 min
**Consumes:** make ci 편입 — ci 타깃 라인 (T3)
**Produces:** ARCHITECTURE.md — 진입점(cmd/flint·lib/cli 합성 루트)·층위 DAG 표(§설계 복사)·최상위 디렉터리 지도·규약(embed `<pkg>/assets/`·scripts go는 build ignore·루트 png 금지·plans json 금지·변경 시 archlint·doclint 갱신) + docs/README.md(docs 루트 14 md·adr·adapters·contracts·plans 색인)
**Review Focus:** file(링크·색인 정합)
**Test code (verbatim):**
```sh
go test ./internal/doclint -count=1
```
기대: PASS.
**Steps:** 1 ARCHITECTURE.md 작성, 2 docs/README.md 색인 작성, 3 doclint PASS

### T12 doclint skip baseline 갱신(F-T9-1) · Complexity 1 (O-1) · Est. context 4k
**Owns:** internal/doclint/test_delete_skip_test.go, docs/plans/2026-12-10-structure-regime.md
**Components:** 1 · **LOC owned:** 1 · **Tests:** fast · **Kind:** mechanical · **Model:** sonnet · **Est. time:** 0.5 min
**Consumes:** mcp 주입화 — 4심볼 주입 (T9)
**Produces:** testBaseline 표 lib/mcp skip 10→12 갱신(T9 주입화로 신규 t.Skip 2건) — 이 계상 블록 자체도 이 태스크 Owns에 포함
**Review Focus:** contract(등록 수치 실측 일치)
**Test code (verbatim):**
```sh
go test ./internal/doclint -count=1 -run TestNoSkipIncrease
```
기대: PASS.
**Steps:** 1 baseline 표 lib/mcp 행 skips 12 갱신, 2 검증 PASS

## Review Focus

| 패키지 | 앱 유형 | 범주 | 위험 |
|---|---|---|---|
| internal/archlint | library/parser | deep, encoding | 최장 접두사·서브트리 면제·unmatched |
| scripts/check_structure | CLI | file, protocol | 접두사 오탐·archive 면제·exit code |
| lib/mcp | 서버 | protocol, state | 주입 시그니처·생애주기 |
| lib/ops | 라이브러리 | file | embed 경로 |
| lib/cli | 라이브러리 | state | fn var 선언 보존 |
| docs | 문서 | file | 색인 정합·링크 |

**Probe entry:** run=go test ./internal/archlint · run=python3 scripts/test_check_structure.py · run=go test ./lib/mcp · run=go test ./lib/cli · run=go test ./lib/ops

## Self-review

- 커버리지: Ruling 1~6 전 대응(T5·T6·T7·T8·T9·T11·archlint T1-T3,T10).
- 리뷰 10건 반영: DAG 실측·alias 7파일·면제·집합 비교·cmd 순회. 색인은 코디네이터 커밋.
- 플레이스홀더 없음. Consumes/Produces 명칭 일치. 공유 파일 없음(T2·T10 순차).
- 모든 태스크 필수 필드 기재. 문서 15k자 이내.
