# v1.46.0 플랜 — lib/ops 구조화·컴포넌트 완결 (2026-12-01)

상태: active

## 0. 배경

사용자 지시: "lib/ops 내부 폴더 구조도 베스트 프렉티스로 구조화시켜서 관리체계
만들어야될거 같은데 그 작업도 같이하자. 너무 목적없이 섞여있어." 컴포넌트화
리뷰(2026-12-01) 결과 데이터+테스트만 분리됐고 마크업 4방식 혼재·CSS 미분리·
자가등록 2곳만 — COMPONENTS.md 계약 불일치.

**발행 보류 중** (사용자 허용 전까지 push·PR·tag·release 금지 — 로컬 체크포인트만).

## 1. 현재 라이브러리·스택

- html/template (go:embed)·Go 단일 바이너리·Basecoat CSS·Chart.js v4 (go:embed 벤더)
- 외부 의존: pgx/v5 (DB)·charmbracelet (TUI)
- Node·npm·빌드 단계 없음 — **이 제약 유지**

## 2. 목표 구조

```
lib/dashboard/              # 웹 UI 패키지 (package dashboard)
  server.go                 # 라우트·에셋 서빙·핸들러
  page.go                   # 페이지 조립·servePageData
  components/
    topbar/                 # tmpl.go(define)·data.go·tmpl_test.go
    hero/                   # (DiagBanner 포함)
    loopband/
    grass/
    panels/
    tabs/
    graph/
    settings/
  assets/                   # web/에서 이동: css·js·i18n.json
  static/                   # report --html (report_html.go·dashboard.tmpl.html)
  wire.go                   # ops 도메인 의존 주입
lib/ops/                    # 도메인만 유지 (check_*·maintain_*·doctor·backup…)
```

## 3. 이동 계획 (129파일 → 분류)

| 현재 파일 | 목적 | 이동 대상 |
|---|---|---|
| serve*.go (9종) | 웹 UI | lib/dashboard/ |
| serve_page.tmpl.html·serve_tabs.tmpl.html·serve_settings.tmpl.html | 웹 템플릿 | components/{topbar,hero,tabs,settings}/ |
| web/ (8종) | 정적 에셋 | lib/dashboard/assets/ |
| report_html.go·dashboard.tmpl.html | 정적 export | lib/dashboard/static/ |
| check_*.go (13종) | 도메인·진단 | lib/ops/ 유지 |
| maintain_*.go (8종) | 도메인·유지보수 | lib/ops/ 유지 |
| doctor.go·backup.go·diagnosis.go·audit.go·autotune.go | 도메인 | lib/ops/ 유지 |
| status.go·report.go·report_collect.go·metrics.go·recall_*.go | 도메인·데이터 | lib/ops/ 유지 |
| sessionhook.go·smoke.go·sigverify.go·marker.go·hookfix.go·shadow_register.go·volclass.go·diff.go·tuning.go·nudge.go·ops.go·rules_sync.go·abstention.go | 도메인 | lib/ops/ 유지 |
| *_test.go (전부) | 테스트 | 대응 패키지로 이동 |

## 4. 컴포넌트 완결 (구조화와 병행)

| 컴포넌트 | 현재 | 목표 | 작업 |
|---|---|---|---|
| C-Topbar | serve_page 내장 | components/topbar/ | 마크업 추출·data 분리 |
| C-Hero | serve_page 내장 | components/hero/ | 마크업 추출·data 분리·DiagBanner 포함 |
| C-LoopBand | Go const | components/loopband/ | tmpl 추출·CSS 분리 |
| C-GrassCard | Go const | components/grass/ | tmpl 추출·CSS 분리 |
| C-Panels | Go const | components/panels/ | tmpl 추출·CSS 분리 |
| C-Tabs | tmpl.html | components/tabs/ | 이동만 |
| C-Settings | tmpl.html | components/settings/ | 이동만 |
| C-GraphPage | Go const | components/graph/ | tmpl 추출·CSS 분리 |

- 각 컴포넌트: init() RegisterServeSlot 자가등록·data.go 빌더·_test.go
- CSS: assets/components/<name>.css 파일 분리(토큰·base만 basecoat.css 유지)

## 5. 태스크

```mermaid
flowchart LR
%% taskgraph
T1 --> T2
T1 --> T9
T2 --> T3
T2 --> T4
T2 --> T5
T2 --> T6
T2 --> T7
T3 --> T8
T4 --> T8
T5 --> T8
T6 --> T8
T7 --> T8
T8 --> T10
T9 --> T10
```

```mermaid
%% schedule
gantt
  title Predicted schedule (mm:ss)
  dateFormat X
  axisFormat %M:%S
  section lane 1
  T1 대시보드 패키지 뼈대 :t1, 0, 102s
  T2 CSS·에셋 구조화 :t2, 102, 102s
  T3 C-Topbar 추출 :t3, 204, 102s
  T8 통합·경로 정합 :t8, 307, 102s
  T10 버전 산출 :t10, 409, 102s
  section lane 2
  T9 lib/ops 정리 :t9, 102, 102s
  T4 C-Hero 추출 :t4, 204, 102s
  section lane 3
  T5 C-LoopBand+C-GrassCard 추출 :t5, 204, 102s
  section lane 4
  T6 C-Panels+C-Tabs+C-Settings 이동 :t6, 204, 102s
  section lane 5
  T7 C-GraphPage 추출 :t7, 204, 102s
```

critical path: T1 → T2 → T3 → T8 → T10 (8.5 min) · peak width 5 · predicted build 8.5 min · predicted total ≈ 12.0 min

### T1 대시보드 패키지 뼈대 · Complexity 4 · Est. context 24k
**Owns:** lib/dashboard/(신규: server.go·page.go·wire.go), lib/ops/serve.go
**Produces:** package dashboard 생성·라우트·핸들러 진입·ops 의존 주입 인터페이스.
**Review Focus:** lib/ops ↔ lib/dashboard 순환 참조 없음·go:embed 경로 갱신.

### T2 CSS·에셋 구조화 · Complexity 3 · Est. context 18k
**Owns:** lib/dashboard/assets/(전체)
**Produces:** web/ 8종 → assets/ 이동·basecoat.css → tokens.css+base.css+components/*.css 분리·head 링크 나열.

### T3 C-Topbar 추출 · Complexity 3 · Est. context 16k
**Owns:** lib/dashboard/components/topbar/(신규)
**Produces:** serve_page.tmpl.html에서 topbar 마크업 추출→tmpl.go define·data.go·init() 등록.

### T4 C-Hero 추출 · Complexity 4 · Est. context 22k
**Owns:** lib/dashboard/components/hero/(신규)
**Produces:** hero·DiagBanner·StatRow 마크업 추출·data 분리·조건 렌더 유지.

### T5 C-LoopBand+C-GrassCard 추출 · Complexity 3 · Est. context 18k
**Owns:** lib/dashboard/components/loopband/, lib/dashboard/components/grass/(신규)
**Produces:** Go const → tmpl 파일·data 분리·init() 등록.

### T6 C-Panels+C-Tabs+C-Settings 이동 · Complexity 3 · Est. context 18k
**Owns:** lib/dashboard/components/panels/, tabs/, settings/(신규)
**Produces:** tmpl.html 이동·경로 갱신·init() 등록 통일.

### T7 C-GraphPage 추출 · Complexity 4 · Est. context 20k
**Owns:** lib/dashboard/components/graph/(신규)
**Produces:** Go const → tmpl 파일·data 분리·graph.svg.js 경로 갱신.

### T8 통합·경로 정합 · Complexity 3 · Est. context 16k
**Owns:** lib/dashboard/(전체), lib/ops/serve*.go(삭제된 잔재 정리)
**Produces:** 전 컴포넌트 슬롯 등록 확인·go:embed 전수 갱신·lib/ops에서 serve* 제거·전체 테스트 green.

### T9 lib/ops 정리 · Complexity 2 · Est. context 12k
**Owns:** lib/ops/(serve*·report_html 제거 후 잔재)
**Produces:** lib/ops에 도메인만 남는지 확인·순환 참조 없음·unused import 정리.

### T10 버전 산출 · Complexity 2 · Est. context 10k
**Owns:** VERSION, flint-plugin/.claude-plugin/plugin.json, README.md, README.ko.md, docs/HISTORY.md, internal/doclint/versions_test.go
**Produces:** v1.46.0 산출(HISTORY에 구조화 요약·컴포넌트 레지스트리 완결 명시)·COMPONENTS.md 실제 파일 경로 갱신.

## 6. 검증·게이트

1. 컴포넌트별 TDD·감시관 3축(레지스트리 정합·tmpl define 존재·init 등록)
2. full 게이트 녹색(구조화 후 라이브 DOM 무회귀 확인 — 라이브 serve 정상)
3. 발행은 사용자 허용 시에만(보류 중)
