# 대시보드 컴포넌트 규약 — 단위 관리 체계 (2026-11-30)

사용자 지정: 규칙화·컴포넌트화해서 컴포넌트 단위로 관리. 이 문서가 컴포넌트
계약의 유일 원천이며, 새 컴포넌트·수정은 이 규칙을 따른다.

## 1. 컴포넌트 단위 구성 (한 컴포넌트 = 4조각)

| 조각 | 위치 | 규칙 |
|---|---|---|
| **마크업** | lib/ops/serve_<component>.tmpl.html — `{{define "<component>"}}` | Go template·data-i18n 키만(하드코딩 라벨 금지)·semantic 클래스 |
| **스타일** | lib/ops/web/<component>.css — `{{define}}`에 대응하는 선택자만 | 토큰 var() 전용(색 리터럴 금지)·선택자 접두 `.<component>`·미디어쿼리 허용 |
| **데이터** | lib/ops/serve_<component>.go — `new<Component>Data(...)` 빌더 + init() RegisterServeSlot 자가 등록 | 원시 SQL 금지(lib/db 경유)·EffectOutput 등 기존 원천 재사용 |
| **테스트** | lib/ops/serve_<component>_test.go — 구조·클래스·바인딩 단언 | 골든 갱신 시 이유 명시 |

## 2. 등록·조립

- serve_html.go: 슬롯 등록은 **init() RegisterServeSlot 자가 등록**(페이지 파일 무편집)
- serve_page.tmpl.html: 슬롯 자리에 `{{template "<component>" .}}` 한 줄
- CSS 로딩: 페이지 head가 토큰→base→컴포넌트 순으로 `<link>` 나열(빌드 단계 없음)

## 3. 컴포넌트 레지스트리

| 컴포넌트 | tmpl | css | 데이터 | 설계 원천 |
|---|---|---|---|---|
| C-Topbar | serve_topbar.tmpl.html | topbar.css | servePageData | v6F5CV/Topbar |
| C-Hero | serve_hero.tmpl.html | hero.css | serveStats·serveDiag | v6F5CV/Hero |
| C-DiagBanner | (C-Hero 내 포함 — 신호 있을 때만 렌더) | hero.css | 진단 신호 매핑 | Diag Banner-export.html |
| C-LoopBand | serve_loop.tmpl.html | loop-band.css | newLoopBandData | v6F5CV/MainRow |
| C-GrassCard | serve_heatmap.tmpl.html | grass.css | buildHeatBand | v6F5CV/Activity Grass Card |
| C-Panels | serve_panels.tmpl.html | panels.css | serveChartsData | v6F5CV/Panels |
| C-Tabs | serve_tabs.tmpl.html | tabs.css | BuildTabsData | uGknJ 5상태 |
| C-Settings | serve_settings.tmpl.html | settings.css(패널 내장 승계) | settings.js | VoPJn/mYrT6 |
| C-GraphPage | serve_graph.go 핸들러 | graph.css | graphNowFn | Zone F 화면 |

## 4. 상태 변형 규칙

- 상태는 **도트·텍스트 색·배경 틴트**로만 표현(구조 불변): ok/warn/alert 3톤
- 배너류: **정상=미렌더**(사용자 지정)·warn/alert만 노출
- 경보 변형 값: 내보낸 원천(Diag Banner-export.html 등)이 정답

## 5. 금지

- basecoat.css에 컴포넌트 고유 규칙 추가(토큰·전역 base만)
- 템플릿 간 직접 include(슬롯+자가등록만)
- 컴포넌트 밖 파일에서 컴포넌트 클래스 정의
