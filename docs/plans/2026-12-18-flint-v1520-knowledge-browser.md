# v1.52.0 지식 브라우저 탭 — 플랜 (2026-12-18)
상태: active

**Spec:** docs/plans/2026-12-18-flint-v1520-knowledge-browser.spec.md
**Detail:** tests · **Target-min:** 11

## Header

- **Goal:** 대시보드 C-Tabs에 여섯 번째 탭 Knowledge 추가 — active
  knowledge 탐색(리스트·필터)·열람(디테일). 목록=요약(선택 로드
  아님)·본문=선택 로드의 2단 로딩. loopband aria-label 3종 수리 동반.
- **Architecture:** 신규 빌더(lib/ops) → 신규 API 핸들러
  (lib/dashboard/server.go) → 탭 패널 뼈대(tabs tmpl·css) + 클라이언트
  fetch·렌더(app.js) + i18n 카탈로그. 통합은 fake 기반 fast.
- **Tech stack:** Go 1.26 stdlib(net/http·html/template·go:embed)·
  JS(무벤더)·CSS 토큰. 테스트: `bash $SL run_tests --fast <paths>`
  (go test ./lib/... — failed:0 기준).
- **전역 제약(spec 발췌):** 신규 Go 코드 주석 금지. 모든 응답 문자열은
  render.Masked/Text 조크포인트 경유. 쿼리는 wire.QueryOnce 통로만·
  active_knowledge 뷰 강제(무효 행 차단). CSS는 토큰 var() 전용·선택자
  접두 `.knowledge-*`(tabs.css 소유). i18n 키는 ko/en 쌍 카탈로그
  등록 동반. content는 JS에서 textContent로만 삽입(innerHTML 금지 —
  XSS). 발행 게이트: push·PR 금지. 검증 데이터는 합성 시드만.

## Main diagram

```mermaid
flowchart LR
  B[serve_knowledge.go 빌더<br/>Query 통로·Masked] --> H[server.go<br/>GET /api/knowledge.json]
  H --> J[app.js<br/>fetch·렌더·필터]
  T[tabs tmpl·css<br/>6th 탭 패널] --> J
  I[i18n.json ko/en] --> J
  T -.구조.-> I
```

## File structure

| 파일 | 책임 |
|---|---|
| lib/ops/serve_knowledge.go (신규) | 목록·디테일 빌더 — Query 통로·마스킹·상한 |
| lib/ops/serve_knowledge_test.go (신규) | 빌더 단위 테스트(가짜 행 주입) |
| lib/dashboard/server.go (편집) | 라우팅 1줄 + handleKnowledge·limit 클램프 |
| lib/dashboard/server_test.go (편집) | 핸들러 계약 테스트 추가 |
| lib/dashboard/components/tabs/serve_tabs.tmpl.html (편집) | 6th 라디오·라벨·패널·아코디언 + tabs_knowledge_body |
| lib/dashboard/assets/components/tabs.css (편집) | .knowledge-* 패널·카드·디테일 스타일 |
| lib/dashboard/components/tabs/tabs_test.go (편집) | 6탭 구조 단언 추가 |
| lib/dashboard/assets/i18n.json (편집) | tab.knowledge.* ko/en 신규 키 |
| lib/dashboard/components/loopband/tmpl.go (편집) | aria-label 3종 data-i18n-aria-label 훅 |
| lib/dashboard/components/loopband/loopband_test.go (편집) | aria 훅 단언 |
| lib/dashboard/assets/app.js (편집) | 탭 선택 시 fetch·렌더·필터·디테일 패널 |
| lib/dashboard/assets/app_test.go (신규) | app.js 정적 단언(URL·키·DOM id) |
| lib/dashboard/knowledge_browser_test.go (신규) | 통합(핸들러+템플릿+계약) |

## Task graph

```mermaid
flowchart LR
  T1[빌더]
  T2[핸들러]
  T3[탭 tmpl/css]
  T4[i18n+loopband]
  T5[app.js]
  T6[통합]
  %% taskgraph
  T1 --> T6
  T2 --> T6
  T3 --> T6
```

```mermaid
%% schedule
gantt
  title Predicted schedule (mm:ss)
  dateFormat X
  axisFormat %M:%S
  section lane 1
  T1 knowledge 빌더 :t1, 0, 102s
  T6 통합 :t6, 102, 102s
  section lane 2
  T2 knowledge API 핸들러 :t2, 0, 102s
  section lane 3
  T3 탭 패널 tmpl·css :t3, 0, 102s
  section lane 4
  T4 i18n 카탈로그 + loopband aria 수리 :t4, 0, 102s
  section lane 5
  T5 app.js 클라이언트 :t5, 0, 102s
```

critical path: T1 → T6 (3.4 min) · peak width 5 · predicted build 3.4 min · predicted total ≈ 6.9 min

T1·T2는 wave0 스텁과 `var` seam으로 병렬 가능(T2 테스트는 seam 주입,
T1 실코드 실행 없음). T3·T4·T5는 독립. T6만 실코드 통합.

## Tasks

### T1 knowledge 빌더 · Complexity 4 (O-1) · Est. context 34k

**Owns:** lib/ops/serve_knowledge.go, lib/ops/serve_knowledge_test.go
**Components:** 1 · **LOC owned:** 140 · **Tests:** fast · **Model:** sonnet
**Est. time:** 3 min
**Consumes:** 없음(빌더는 기존 wire.QueryOnce·render.Masked/Text를 내부에서 사용 — 태스크 간 인터페이스 소비 없음)
**Produces:**
- `BuildKnowledgeList(ctx context.Context, st wire.Store, limit int) (KnowledgeListData, error)`
- `BuildKnowledgeDetail(ctx context.Context, st wire.Store, id int) (KnowledgeDetailData, bool)`
- 타입: `KnowledgeCard{ID int; Topic, Claim, Origin string; Confidence float64; Tags string; RecallScore float64; ReadCount int; LastRecalledAt string}` · `KnowledgeListData{Items []KnowledgeCard; Total int; Truncated bool}` · `KnowledgeDetailData{Card KnowledgeCard; Content string; Links []KnowledgeLink; SupersededBy int}` · `KnowledgeLink{Rel string; ID int; Topic string}`
- e.g. `BuildKnowledgeList(ctx, st, 50) -> KnowledgeListData{Items: [{ID:3, Topic:"api gateway", Claim:"decision", Origin:"hook", Confidence:0.8, Tags:"adr", RecallScore:1.2, ReadCount:5, LastRecalledAt:"12-15"}], Total: 1, Truncated: false}`
- e.g. `BuildKnowledgeDetail(ctx, st, 3) -> KnowledgeDetailData{Card: {ID:3, ...}, Content:"The gateway retries idempotent POSTs twice.", Links: [{Rel:"related", ID:7, Topic:"gateway"}], SupersededBy: 0}` · `(ctx, st, 999) -> (KnowledgeDetailData{}, false)`
**Notes:** seam: 패키지에 `var knowledgeQueryFn = wire.QueryOnce` — 테스트는 이 fn에 가짜 행 주입(fn 주입 선례 — superlite-overlay 패턴). 목록 쿼리는 `SELECT id, topic, claim, origin, confidence, tags, recall_score, read_count, COALESCE(last_recalled_at::text,'') FROM active_knowledge ... ORDER BY recall_score DESC LIMIT $1` + `SELECT count(*) FROM active_knowledge`로 total. 디테일: 같은 열 + content + 링크는 v1.47.0 링크 스키마(knowledge_links) — `SELECT rel, related_id FROM knowledge_links WHERE id=$1`(열명은 기존 마이그레이션 확인 후 스텁 계약에 맞추어 조정 — 계약은 Links []KnowledgeLink). Links 쿼리 실패는 빈 슬라이스(장애 아님). 문자열 전부 render.Masked/Text·숫자는 strconv.
**Review Focus:** `TestBuildKnowledgeListEmpty`(빈 행 → Items 길이 0·Total 0)·`TestBuildKnowledgeListTruncated`(total 5·limit 3 → Truncated true)·`TestBuildKnowledgeDetailNotFound`(999 → false)·`TestBuildKnowledgeDetailMasked`(content에 개인 마커 문자열 → Masked 통과 단언)

### T2 knowledge API 핸들러 · Complexity 3 (O-1) · Est. context 30k

**Owns:** lib/dashboard/server.go, lib/dashboard/server_test.go
**Components:** 1 · **LOC owned:** 110 · **Tests:** fast · **Model:** sonnet
**Est. time:** 2.5 min
**Consumes:** T1의 `BuildKnowledgeList` · `BuildKnowledgeDetail` (seam: `var buildKnowledgeListFn = ops.BuildKnowledgeList` / `var buildKnowledgeDetailFn = ops.BuildKnowledgeDetail` — serveCollectReportFn 선례)
**Produces:** HTTP JSON 계약:
- e.g. `GET /api/knowledge.json -> 200 {"items":[{...card 필드}],"total":1,"truncated":false}`
- e.g. `GET /api/knowledge.json?id=3 -> 200 {"id":3,"topic":"api gateway",...,"content":"...","links":[{"rel":"related","id":7,"topic":"gateway"}],"superseded_by":0}`
- e.g. `GET /api/knowledge.json?id=999 -> 404 {"error":"not_found","id":999}` · Store 장애 → `503 {"error":"knowledge unavailable"}` · `?id=abc`·`?limit=` 비정수 → `400 {"error":"invalid id"}`
**Steps:** 라우팅 `mux.HandleFunc("GET /api/knowledge.json", s.handleKnowledge)` 1줄 + 핸들러(id 파싱: Atoi 실패·1 미만 → 400, limit: 기본 50·200 클램프). T2 테스트는 seam 주입 가짜로(프로덕션은 T1 참조 — wave0 스텁이 시그니처 고정).
**Review Focus:** `TestHandleKnowledgeList`(200·JSON 키 items/total/truncated)·`TestHandleKnowledgeNotFound`(404)·`TestHandleKnowledgeInvalidID`(400)·`TestHandleKnowledgeStoreDown`(503)·`TestHandleKnowledgeLimitClamp`(limit=9999 → 클램프 200 — 서버 응답에 limit 반영 확인)

### T3 탭 패널 tmpl·css · Complexity 3 (O-1) · Est. context 30k

**Owns:** lib/dashboard/components/tabs/serve_tabs.tmpl.html, lib/dashboard/assets/components/tabs.css, lib/dashboard/components/tabs/tabs_test.go
**Components:** 1 · **LOC owned:** 150 · **Tests:** fast · **Model:** sonnet
**Est. time:** 3 min
**Consumes:** 없음(기존 TabsData 구조 그대로 — 신규 탭은 fetch형이라 TabsData 미확장)
**Produces:** 탭 마크업 계약 — `input#flint-tab-knowledge[name=flint-tab]`·라벨(`data-i18n="tab.knowledge"`)·패널 `#flint-tab-knowledge-panel`·아코디언 `#flint-accordion-knowledge`·내부: `#knowledge-list`(카드 목록 컨테이너)·`#knowledge-detail`(디테일 패널)·필터 `select#knowledge-claim-filter`·`input#knowledge-search`(data-i18n-placeholder="tab.knowledge.search_ph")·빈/로딩 상태 라벨(data-i18n="tab.knowledge.empty"/"tab.knowledge.loading"). CSS: `.knowledge-grid`·`.knowledge-card`·`.knowledge-detail` 등 — 토큰 var() 전용.
**Review Focus:** `TestTabsSixRadios`(라디오 6·id flint-tab-knowledge 포함)·`TestTabsKnowledgePanel`(패널·컨테이너 id·data-i18n 키 존재)·`TestTabsKnowledgeAccordion`(아코디언 6항목)·CSS: tabs.css 내 `.knowledge-` 선택자 전부 토큰 var() 경유 단언(dash_css_audit 정합)

### T4 i18n 카탈로그 + loopband aria 수리 · Complexity 2 (O-1) · Est. context 24k

**Owns:** lib/dashboard/assets/i18n.json, lib/dashboard/components/loopband/tmpl.go, lib/dashboard/components/loopband/loopband_test.go
**Components:** 1 · **LOC owned:** 60 · **Tests:** fast · **Model:** sonnet
**Est. time:** 2 min
**Consumes:** 없음
**Produces:** i18n 키 세트 `tab.knowledge.*`(label·search_ph·empty·loading·error·retry·total_fmt·claim_all·detail_content·detail_links·detail_origin 등 — T3 마크업이 참조하는 전부) ko/en 쌍. loopband: `loop-trans` li의 `aria-label` 3종에 `data-i18n-aria-label="{{$s.Out.RateKey}}"` 훅 추가.
**Notes:** RateKey는 기존 loop.* 카탈로그 키 재사용(신규 키 불필요 — RateKey가 이미 data-i18n에 쓰이는 값이므로 카탈로그에 존재). app.js의 data-i18n-aria-label 치환 로직은 기존 존재(claim_select 선례) — 확인 단언만.
**Review Focus:** `TestI18nKnowledgeKeys`(신규 키 전부 ko/en 쌍·존재)·`TestLoopbandAriaHook`(loop-trans li 3종 data-i18n-aria-label 포함)·`TestI18nNoOrphanKeys`(T3 tmpl의 data-i18n 키가 전부 카탈로그에 존재 — 양방향 정합)

### T5 app.js 클라이언트 · Complexity 5 (O-1) · Est. context 38k

**Owns:** lib/dashboard/assets/app.js, lib/dashboard/assets/app_test.go
**Components:** 1 · **LOC owned:** 170 · **Tests:** fast · **Model:** sonnet
**Est. time:** 3.5 min
**Consumes:** T2의 JSON 계약(items/total/truncated·id/content/links/404·503) — e.g.는 T2 블록. T3의 DOM id 계약(#knowledge-list·#knowledge-detail·#knowledge-claim-filter·#knowledge-search).
**Produces:** 클라이언트 동작 — 6번째 라디오 선택 시 `fetch('/api/knowledge.json')` → 카드 렌더(카드·필터: claim select·검색어·태그 클릭)·카드 클릭 시 `fetch('/api/knowledge.json?id=N')` → 디테일 렌더(content는 textContent 삽입)·404/빈/장애 상태 라벨(전부 data-i18n 키 경유 — 하드코딩 문자열 금지).
**Notes:** 이벤트는 기존 data-action 위임 패턴 준수. 카드·디테일의 모든 텍스트 삽입은 textContent/innerText — innerHTML 금지(XSS — spec §전역제약). 최초 1회 fetch 후 재요청 없음(빈 상태에서 재시도 버튼만).
**Review Focus:** `TestAppKnowledgeURL`(app.js에 '/api/knowledge.json' 상수 존재)·`TestAppKnowledgeNoInnerHTML`(knowledge 렌더 경로에 innerHTML 미사용 — 문자열 단정)·`TestAppKnowledgeI18nKeys`(상태 라벨 전부 i18n 키 참조)·`TestAppKnowledgeDetailId`(카드 data-id → fetch ?id= 경로 조립)

### T6 통합 · Complexity 4 (O-1) · Est. context 32k

**Owns:** lib/dashboard/knowledge_browser_test.go
**Components:** 1 · **LOC owned:** 120 · **Tests:** fast · **Model:** sonnet
**Est. time:** 2.5 min
**Consumes:** T1 실빌더·T2 실핸들러·T3 실템플릿(통합 실행 — edge)
**Produces:** 통합 단언 — `httptest`로 NewHandler 구성 → (1) `/api/knowledge.json` 응답이 T2 계약 JSON 스키마(items·total·truncated)·(2) 404·400 경로·(3) 페이지 HTML(serve_page)에 6번째 탭·패널·아코디언·data-i18n 키가 실브oto(4) loopband aria 훅.
**Review Focus:** `TestKnowledgeBrowserIntegration`(핸들러+계약 스키마)·`TestKnowledgePageRendersTab`(HTML 조립에 flint-tab-knowledge·knowledge-list 존재)·`TestKnowledgeE2E`(fake store로 빌더→핸들러→응답 원투원 — 카드 id가 items[0].id로 왕복)

## Review Focus (probe plan)

| 패키지 | 앱 타입 | 카테고리 | 리스크 |
|---|---|---|---|
| lib/ops 빌더 | library | deep·numeric·encoding | 빈 결과·confidence/rounding·마스킹 누락 |
| lib/dashboard 서버 | HTTP service | protocol·encoding·numeric·state | 라우팅·JSON·limit 클램프·요청 단위 Store |
| 웹 UI(tabs·app.js) | web UI | protocol via API·encoding(XSS)·state | JSON 스키마·content 이스케이프·탭 상태 |

**Probe entry:** `call=ops.BuildKnowledgeList · ops.BuildKnowledgeDetail · serve=dashboard.NewHandler`

## Self-review

- 스펙 커버: §1 표면→T3·T5·§2 데이터→T1·T2·§3 i18n→T3·T4·T5·§4 loopband→T4·§5 경계(읽기 전용·비목표 유지 — 라우팅 GET만)·§6 검증·게이트→전역 제약·T6. 세션 그룹핑 비목표·이월.
- edge는 실행 의존만(T1·T2·T3→T6). T5→T6 없음(JS는 go 테스트 미실행 — 정적 단언이 T5 내완결).
- 파일 소유 충돌 없음(T1 ops·T2 server·T3 tabs·T4 i18n/loopband·T5 app.js·T6 신규 파일).
- 나머지 리뷰 포커스·크기 밴드·토큰 정합은 lint가 검증.