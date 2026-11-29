# v1.44.0 플랜 — 대시보드 완전 재설계 구현 (2026-11-28)

상태: active

## 0. 배경·원천

2026-11-28 완전 백지 재설계(구 토큰 폐기) 확정. 설계 원천:

- **Pencil 캔버스** `flint.pen`(앱 내부 저장소·저장 완료): `flint 매핑 보드`·`탭 상태 갤러리`·`대시보드 — Desktop 1440 / Tablet 768 / Mobile 390 / 경보 상태`(**기억 루프 밴드·활동 잔디 카드 포함**)·`설정 기능 — 설계 보드`·`설정 — 열림(다크·ko)`·`설정 — 테마×언어 조합`·`활동 잔디 — 설계 보드`·`활동 잔디 — 목업(메인 배치)`·`활동 잔디 — 지표·테마 변형`·`지식 그래프 — 설계 보드`·`지식 그래프 — Desktop 1440`(Zone A~F 라벨 체계). **2026-11-30 설계 진화**: 루프는 독립 페이지가 아닌 **메인의 기억 루프 밴드(MainRow)** 로 확정, 그래프는 다크·JetBrains Mono 문법으로 v2 재생성. 구현자 참조 스냅샷: `.superlite/design-ref/*.png`(14종)
- **프롬프트 원천**(gitignored): `.superpowers/brainstorm/dashboard-redesign-prompt.md`(전수 인벤토리·지시·제약)·`dashboard-settings-prompt.md`·`dashboard-heatmap-prompt.md`·`db-list-prompt.md`(엔진 DB — **이번 제외**)

**화면 범위**: 메인(반응형 3종·경보 상태·설정 패널·활동 잔디·**기억 루프 밴드**) + `/graph`(지식 그래프 페이지). **엔진 DB 페이지는 제외** — 기획 미정, 별도 버전에서 재검토. (2026-11-30: 루프 페이지→메인 밴드로 재해석 — 시계열·누수·경제성은 기존 2차 패널이 담당)

## 1. 구현 계약 (스펙)

- **스택**: Go `html/template` + Basecoat(CSS 토큰) + Chart.js v4(단일 JS 파일 `go:embed` 벤더 — npm·Node·빌드 단계 금지) + 소량 vanilla JS. Chart.js 네이티브 밖 유형(잔디·그래프·사이클 다이어그램)은 인라인 SVG 커스텀.
- **API**: 기존 `/api/diagnose.json`·`/api/sections/*.json`·ETag 304·`?poll=` 승계. 신규는 `/api/graph.json` 1개만(노드·엣지·서버 계산 정적 좌표 — 클라이언트 포스 시뮬레이션 없음). `/loop`은 기존 원천만 소비(전 지표가 EffectOutput·ReportDay에 존재).
- **정적 export**(`report --html --out`)은 이번 범위 밖 — serve 화면만 재설계.
- **설정**: 언어(system/ko/en)·테마(system/dark/light)·시간대(local/utc)·리포트 창(7d/14d)·자동 갱신(poll) — 브라우저 localStorage 전용, 서버 무기록, URL 파라미터와 양방향. **게이트 정정①**: `?days=`는 현재 서버 미지원(serve 생성 시 고정 s.days만 사용 — settings 프롬프트의 "이미 지원"은 오기 승계) → T5가 쿼리 파싱·상한 14 검증을 구현. `?poll=`(1~3600)은 기존 지원 승계. **게이트 정정②(언어 전환 방식)**: 카탈로그 하향 렌더 — 서버가 `data-i18n` 키 노출 + `/assets/i18n.json`(embed)을 JS가 치환(재요청 없이 즉시 전환). system 감지는 Navigator.language 클라이언트 처리 — lib/i18n(FLINT_LANG env 기반)은 수정 불필요, 웹 전용 카탈로그 별도 파일.
- **i18n**: 웹 라벨 전부 키+카탈로그(ko/en) — 하드코딩 금지.
- **데이터 신뢰**: 예시·스크린샷·GIF 전부 합성(인벤토리 합성값). 실DB 비인용·개인 데이터 금지(repo 최상위 원칙).
- **주입 미리보기**: 메인 hero가 `[flint]` 헤드라인을 그대로 노출(설계 확정).

## 2. 화면 ↔ 설계 프레임 대응

| 화면 | 경로 | 설계 프레임 | 핵심 |
|---|---|---|---|
| 메인 | `/` | 대시보드 Desktop/Tablet/Mobile·경보·탭 갤러리 | hero(진단·스탯4·[flint] 헤드라인) → 잔디 밴드 → 2차 패널 3열 → 탭 5종 |
| 지식 그래프 | `/graph` | 지식 그래프 보드·화면 | 노드-링크 SVG·관계 4종+계보·필터·상세 사이드·에지 케이스 5종 |
| 기억 루프 밴드 | 메인 `/` MainRow | 대시보드 Desktop·경보 MainRow | 파이프라인 5단계(주입→회상→확장→증류·승인→재주입)+전이율 4종+↺ 재주입 문장·클릭=지표 상세 |
| 설정 패널 | 오버 | 설정 기능 보드 | 톱니 → 우측 380px 슬라이드·5행·즉시 반영 |
| 활동 잔디 | 메인 밴드 | 활동 잔디 보드 | 53주 SVG·지표 3전환·5단계 빈·클릭 하이라이트 |

## 3. 태스크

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
T9 --> T5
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
  T1 에셋 기반·공통 셸 :t1, 0, 102s
  T2 메인 뼈대 — hero·잔디 자리·2차 패널 :t2, 102, 102s
  T3 탭 5종 콘텐츠 :t3, 204, 102s
  T8 반응형·경보 상태 통합 :t8, 307, 102s
  T10 버전 산출·발행 :t10, 409, 102s
  section lane 2
  T9 i18n 카탈로그 :t9, 102, 102s
  T4 활동 잔디 밴드 :t4, 204, 102s
  section lane 3
  T5 설정 오버 패널 :t5, 204, 102s
  section lane 4
  T6 /graph 지식 그래프 :t6, 204, 102s
  section lane 5
  T7 기억 루프 밴드(메인) :t7, 204, 102s
```

critical path: T1 → T2 → T3 → T8 → T10 (8.5 min) · peak width 5 · predicted build 8.5 min · predicted total ≈ 12.0 min

### T1 에셋 기반·공통 셸 · Complexity 4 · Est. context 22k
**Owns:** lib/ops/web/(신규: basecoat.css·chart.vendor.js·app.js·graph.svg.js), lib/ops/serve.go, lib/ops/serve_assets_test.go(신규)
**Tests:** 에셋 라우트 응답(ETag·content-type)·Chart.js 벤더 파일 무결(sha 기록)·go:embed 빌드
**Produces:** Basecoat 토큰 CSS(라이트/다크 이중 — pencil 변수 `$bg·$card·$ink·$accent·chart-*` 매핑)·Chart.js v4 단일 파일 벤더·공통 셸(톱바·폴링 칩·as_of·새로고침·톱니)·`/assets/*` 서빙.
**Review Focus:** Node·npm 부재 실증(make ci 통과가 곧 증거)·토큰 값이 pencil 변수와 정합·벤더 라이선스 표기.

### T2 메인 뼈대 — hero·잔디 자리·2차 패널 · Complexity 5 · Est. context 30k
**Owns:** lib/ops/serve_html.go, lib/ops/serve_page.tmpl.html, lib/ops/serve_html_test.go, lib/ops/serve_graph.go(스텁 생성 — T6이 충실화), internal/doclint/test_delete_skip_test.go(skip 기준선 등록표 갱신 14→16)
**게이트 정정③**: serve가 embed하는 것은 **serve_page.tmpl.html**(serve_html.go) — dashboard.tmpl.html은 정적 export용(report_html.go)으로 이번 불변.
**Tests:** 렌더 골든(합성 diagnose JSON→HTML 구조 단언)·hero 지표 바인딩·반응형 브레이크포인트 클래스
**Produces:** `/` 레이아웃 재작성 — hero(진단 배지·스탯 4장·[flint] 헤드라인 문자 그대로) + **루프 밴드 슬롯(T7)** + 잔디 밴드 슬롯(T4) + 2차 패널 3열(회상 품질·토큰 경제·승인 대기 — Chart.js 바인딩 포함) + 탭 뼈대(T3 슬롯). 신규 페이지 라우트(/graph)와 핸들러 스텁 파일(serve_graph.go 빈 구현)을 이 단계에서 등록 — 이후 T6이 소유·충실화(게이트 정정④).
**Review Focus:** 기존 섹션 JSON 원천 재사용(신규 쿼리 최소)·ETag·골든가 합성 데이터.

### T3 탭 5종 콘텐츠 · Complexity 5 · Est. context 30k
**Owns:** lib/ops/serve_tabs.tmpl.html(신규), lib/ops/serve_tabs.go(신규), lib/ops/serve_tabs_test.go(신규)
**Tests:** 탭별 렌더 단언·경보 상태(모순·만료 임박·중복 분류)·숨김 처리
**Produces:** 건강 신호(9신호 부재=정상)·승인 대기 전체(verdict·why·대기일)·유지보수(용의 리스트·계보 인덴트 트리·‘그래프로 보기 →’)·튜닝·자동조정·운영 상태(doctor 체크 전수 — **게이트 정정⑦: 실제 28종, 인벤토리 "23종"은 오기·테스트는 열거 기반 동적 단언**·engine·vault·backup).
**Review Focus:** pending 상세 JSON 승계·유지보수→/graph 역링크·경보 톤 토큰.

### T4 활동 잔디 밴드 · Complexity 4 · Est. context 20k
**Owns:** lib/ops/serve_heatmap.go(신규), lib/ops/serve_heatmap_test.go(신규), lib/db/reads.go, lib/db/reads_daily_test.go(신규), lib/db/engine_probe_test.go(신규), lib/wire/store.go, lib/wire/history.go, lib/wire/asof_test.go, lib/cli/root.go, lib/cli/cli_test.go, lib/cli/done_test.go, tests/regression/abstention_report_test.go(제4 fake층), lib/store/(Store 인터페이스 확장 시), lib/knowledge/fake_parity_test.go 등 fake 3층 파일
**Tests:** 5단계 분위수 빈 경계·UTC 일 경계·지표 3전환 데이터(회상 90일·쓰기 전체·결합 14일)·빈 저장소
**Produces:** **게이트 정정② — 잔디 데이터 원천 신설**: ReportDay에 회상 필드 부재·recall_events 소비는 store 계층뿐 → 일별 회상 집계 쿼리(회상 90일·쓰기 전체·결합 14일)를 lib/db에 추가하고 Store 인터페이스·wire·fake 3층 동시 갱신(v1.38 교훈: Store 확장 파급). 53주 SVG 잔디·셀 클릭=해당일 회상 차트 마커(클라이언트 전용)·전환 컨트롤.
**Review Focus:** 보존 기간과 범위 정합(90일 초과 주=빈 셀)·SVG 접근성(aria-label).

### T5 설정 오버 패널 · Complexity 3 · Est. context 16k
**Owns:** lib/ops/serve_settings.tmpl.html(신규), lib/ops/web/settings.js, lib/ops/serve.go(?days= 파싱), lib/ops/serve_settings_test.go(신규)
**Tests:** 5설정 localStorage 왕복·URL 파라미터 양방향(?theme=·?days=·?poll=)·**?days= 서버 파싱(덮어쓰기·상한 14·비정상값 폴백 — 게이트 정정①)**·data-theme 즉시 전환·차트 팔레트 재바인딩
**Produces:** 톱니 → 우측 380px 오버 패널(배경 dim 없음)·언어/테마/시간대/창/폴링·초기화 버튼.
**Review Focus:** 서버 무기록 실증(요청 로그 단언)·감지 폴백(system→en).

### T6 /graph 지식 그래프 · Complexity 6 · Est. context 34k
**Owns:** lib/ops/serve_graph.go(T2 스텁 승계), lib/ops/serve_graph_test.go(신규), lib/ops/web/graph.svg.js, lib/ops/serve.go(/api/graph.json 라우트 2줄 — 소유 예외 룰링)
**Tests:** /api/graph.json 스키마(노드·엣지·좌표 결정성 — 동일 입력 동일 배치)·관계 4종+계보 인코딩·에지 케이스 5종(빈 저장소·고립만·300+ 접기·모순 쌍·미선택)
**Produces:** Go 정적 배치(계보 depth 층위+관계 군집)→JSON 1회·SVG 렌더(호버 툴팁·필터 토글·노드 클릭 상세 사이드)·고립 구역·줌 버튼±. 
**Review Focus:** 좌표 결정성(무작위성 금지)·노드 상한 접기 알고리즘 단순성·ETag.
**Notes:** knowledge_links·supersede_chains 원천 승계 — 스키마 변경 없음.

### T7 기억 루프 밴드(메인) · Complexity 3 · Est. context 18k
**Owns:** lib/ops/serve_loop.go(신규), lib/ops/serve_loop_test.go(신규)
**Tests:** 전이율 4종 바인딩(hot_read_chain·pair·승인/write·recall_led — 기존 EffectOutput 값)·0분모 ‘해당 없음’·신규 저장소 배지·metering_silent 경고 띠·14일 창 메타
**Produces:** 메인 MainRow 밴드 — 5단계 파이프라인(주입 hot→회상 read→확장 write→증류·승인→재주입)+전이율 수치(JetBrains Mono)+↺ 재주입 문장+클릭 시 해당 지표 상세(클라이언트 전용). 신규 엔드포인트 0.
**Notes(2026-11-30 재해석)**: 설계 진화로 독립 /loop 페이지→메인 밴드. 시계열·누수·경제성은 기존 2차 패널(회상·토큰)이 담당 — 중복 제거. 게이트 정정⑧(시계열 소비처)은 이 재해석으로 흡수.
**Review Focus:** 신규 API 부재 재확인·전환율 정의가 인벤토리와 문서 일치.

### T8 반응형·경보 상태 통합 · Complexity 3 · Est. context 18k
**Owns:** lib/ops/web/basecoat.css(갱신), lib/ops/web/basecoat_test.go(신규)
**Tests:** 768/390 레이아웃(아코디언 접기·탭 슬림)·경보 상태 클래스 조건 단언
**Produces:** 태블릿(패널 스택·아코디언)·모바일(탭 슬림·히어로 압축)·경보 톤(alert 토큰) — 설계 프레임 3종 대응.
**Review Focus:** 데스크톱 골든 무회귀.

### T9 i18n 카탈로그 · Complexity 3 · Est. context 20k
**Owns:** lib/ops/web/i18n.json(ko·en 카탈로그), lib/ops/web/i18n_test.go(신규)
**Tests:** 라벨 키 전수(ko·en 양언어 누락 0 — doclint 연동)·전환 골든
**Produces:** 웹 라벨 키화+ko/en 카탈로그(`/assets/i18n.json` embed 서빙)·system 감지 폴백(Navigator.language→미지원 시 en).
**배치(게이트 정정⑤⑥)**: T1 직후·T5 이전 착수 — 카탈로그 부재 시 T5 언어 전환 테스트 공전. 전환 방식은 하향 렌더(§1 게이트 정정②).
**Review Focus:** 하드코딩 라벨 잔존 스윕(grep 게이트).

### T10 버전 산출·발행 · Complexity 3 · Est. context 14k
**Owns:** VERSION, flint-plugin/.claude-plugin/plugin.json, README.md, README.ko.md, docs/HISTORY.md, internal/doclint/versions_test.go, docs/plans/2026-11-26-flint-release-scope3.md
**Tests:** release_gate 전 항목
**Produces:** v1.44.0 산출 일괄 — HISTORY(재설계 요약·엔진 DB 제외 명시)·README 하이라이트 갱신(합성 스크린샷 — 게시 전 개인정보 검토)·plugin.json·scope3 행. 발행·formula는 코디네이터 직접.
**Notes:** 스크린샷은 합성 픽스처 DB만 사용(verify-flint 스킬).

## 4. 검증·게이트

1. 태스크별 TDD·패키지 리뷰(superlite) → 최종 final-reviewer
2. `make ci`(개인 데이터 스캔 포함)·doclint(라벨·버전 계약)
3. verify-flint 스킬로 serve 실구동 확인(합성 시드) — 3 브레이크포인트 스크린샷
4. 감사 루프(각도 로테이션) → release_gate → 태그·발행
5. 발행 감시(gh run watch+판정) 후 머지

## 5. 제외·후속

- 엔진 DB 페이지(리스트·상세 뷰어) — 기획 미정, 설계 보드만 존재. 후속 버전 재검토.
- 게이트 정정 기록: settings 프롬프트 "?days= 이미 지원"·인벤토리 "doctor 23종"은 원천 오기 — gitignored 설계 자료는 미수정, 구현 계약은 이 문서가 우선.
- 정적 export 리디자인·주간 롤업 전용 탭 확장 — 후보.
