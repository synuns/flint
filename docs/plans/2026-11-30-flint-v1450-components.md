# v1.45.0 플랜 — 대시보드 컴포넌트별 재구축 (2026-11-30)

상태: active

## 0. 배경

v1.44.0이 구조·데이터·계약은 설계대로 구현했으나 **시각 충실도가 목업과 유리됨**
(라이브 감사: hero 배경 없음·헤드라인 14px 본문·밴드 투명 — 설계는 다크 패널·
28px 모노 헤드라인·카드). 사용자 지시: pencil 프레임 5종(v6F5CV·TzBjQ·LOHpW·
qR12Q·uGknJ)을 **컴포넌트 단위로 해체·개별 개발**하고 graph를 동일 체계로
설계·작업.

## 1. 컴포넌트 인벤토리 (pencil 원천 — flint.pen)

| 컴포넌트 | 원천 노드 | 내용 | 구현 |
|---|---|---|---|
| C-Topbar | v6F5CV/Topbar·LOHpW·qR12Q | Brand+칩들(DB·as_of·폴링·새로고침·톱니)+DB Popover / 축소형 Pill·Chip·Btn | serve_page.tmpl.html+basecoat.css |
| C-Hero | /Hero | Diag Banner+Stat Row(4장/2x2)+Headline([flint] 모노) | serve_page.tmpl.html |
| C-LoopBand | /MainRow | Head+Pipeline(5단계·전이율)+Return | serve_loop.go |
| C-GrassCard | /Activity Grass Card | Head+Grid+Tooltip+Foot | serve_heatmap.go |
| C-Panel×3 | /Panels | 회상 품질·토큰 경제·승인 대기(차트·행 카드) | serve_page.tmpl.html |
| C-Tabs | uGknJ 5상태 | Tab Bar+5 Body+Foot | serve_tabs.* |
| C-Responsive | LOHpW·qR12Q | Tablet(2x2·2열·Tabs Slim)·Mobile(스택·Accordion) | basecoat.css |
| C-GraphPage | 지식 그래프 보드·화면(Zone F) | 헤드 밴드+캔버스 카드+상세 레일 | serve_graph.* |

그래프 컴포넌트 분해는 보드 `⑥ 화면 컴포넌트 분해`에 확정(2026-11-30).

## 2. 충실도 기준 (모든 컴포넌트 공통)

1. 스냅샷 원천 `.superlite/design-ref/*.png` — 구현자는 Read로 관찰 후 착수
2. 완료 판정 = **라이브 스크린샷 대조** (playwright 캡처 → 설계 스냅샷과 나란히
   비교, 코디네이터가 판정) — 구조 골든만으로는 부족
3. 토큰·타이포: Plex KR 라벨 + JetBrains Mono 수치(id·전이율·카운트 전부)
4. 다크 우선(light 동등 유지)·i18n 키 승계·서버 왕복 없음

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
T3 --> T8
T4 --> T8
T5 --> T8
T6 --> T8
T7 --> T8
T8 --> T10
T9 --> T10
```

### T1 컴포넌트 기반 CSS 리뉴얼 · Complexity 4 · Est. context 24k
**Owns:** lib/ops/web/basecoat.css, lib/ops/web/basecoat_test.go
**Produces:** 컴포넌트 클래스 체계 정비(.hero 패널화·hero-headline 모노 28/600·.band·.panel 카드·.chip·.tab·스탯값 모노) — design-ref/main-desktop.png 대조. T1(v1.44.0)의 충실도 라운드 결과를 승계·확장.
**Review Focus:** 토큰 불변·미디어쿼리 유지.

### T2 C-Topbar·C-Hero · Complexity 4 · Est. context 26k
**Owns:** lib/ops/serve_page.tmpl.html, lib/ops/serve_html.go, lib/ops/serve_html_test.go
**Produces:** Topbar(브랜드·칩·DB Popover — 다중 DB 리스트)·Hero(Diag Banner·Stat Row·Headline) 컴포넌트화 — 노드 구조 그대로 대응. 골든 갱신.
**Review Focus:** [flint] 헤드라인 문자 그대로·골든 합성.

### T3 C-Tabs 5상태 · Complexity 4 · Est. context 26k
**Owns:** lib/ops/serve_tabs.go, lib/ops/serve_tabs.tmpl.html, lib/ops/serve_tabs_test.go
**Produces:** 갤러리 5상태(uGknJ) 대조 재점검 — 탭 바·바디·푸트 충실도.
**Review Focus:** doctor 동적·경보 분류.

### T4 C-GrassCard · Complexity 3 · Est. context 18k
**Owns:** lib/ops/serve_heatmap.go, lib/ops/serve_heatmap_test.go
**Produces:** 카드 헤드·그리드·툴팁·풋 충실도(heatmap-mockup.png 대조).
**Review Focus:** 데이터 계약 불변.

### T5 C-Panel×3 · Complexity 3 · Est. context 20k
**Owns:** lib/ops/serve_panels.go(신규 분리), lib/ops/serve_panels_test.go(신규), lib/ops/serve_settings.tmpl.html(설정 이중 로드 수리 — v1.44 T5 승계), lib/ops/serve_settings_test.go(동일)
**Produces:** 회상·토큰·승인 3패널을 컴포넌트 파일로 분리·충실도(차트 바인딩 포함).
**Review Focus:** Chart.js 바인딩·데이터 원천 불변.

### T6 C-GraphPage · Complexity 4 · Est. context 26k
**Owns:** lib/ops/serve_graph.go, lib/ops/serve_graph_test.go, lib/ops/web/graph.svg.js
**Produces:** 그래프 페이지 컴포넌트(헤드 밴드·캔버스 카드·상세 레일) 충실도 — graph-screen.png 대조. 컴포넌트 분해는 보드 ⑥.
**Review Focus:** 좌표 결정성·API 불변.

### T7 C-LoopBand · Complexity 3 · Est. context 16k
**Owns:** lib/ops/serve_loop.go, lib/ops/serve_loop_test.go
**Produces:** 루프 밴드 충실도(Head·Pipeline·Return)·전이율 모노.
**Review Focus:** 바인딩 불변.

### T8 C-Responsive·경보 · Complexity 4 · Est. context 24k
**Owns:** lib/ops/web/basecoat.css(재편), lib/ops/web/basecoat_test.go, lib/ops/serve_responsive_test.go(신규)
**Produces:** Tablet(Stats 2x2·패널 2열·승인 전체 폭·Tabs Slim)·Mobile(스택·Accordion 운영·유지보수) — main-tablet.png·main-mobile.png 대조·경보 상태 톤(main-alarm.png).
**Review Focus:** 데스크톱 무회귀.

### T9 i18n 키 증분 · Complexity 2 · Est. context 14k
**Owns:** lib/ops/web/i18n.json, lib/ops/web/i18n_test.go
**Produces:** 컴포넌트 재편 중 신규 키 카탈로그 편입·전수 정합 유지.
**Review Focus:** 누락 0.

### T10 버전 산출·발행 · Complexity 3 · Est. context 14k
**Owns:** VERSION, flint-plugin/.claude-plugin/plugin.json, README.md, README.ko.md, docs/HISTORY.md, internal/doclint/versions_test.go, docs/plans/2026-11-26-flint-release-scope3.md
**Produces:** v1.45.0 산출(컴포넌트 충실도 릴리스)·발행·formula 코디네이터 직접.

## 4. 검증·게이트 — 완료 점검 감시관 (사용자 지정 2026-11-30)

**감시관 계약**: 각 태스크의 DONE 보고는 코디네이터 커밋 전에 **독립 감시관**
(superlite:package-reviewer·태스크별 fresh)의 완료 점검을 통과해야 한다.

1. 감시관 판정 = `COMPLETE` 또는 `INCOMPLETE + 결함 목록(file:line·설계 근거)`
2. 점검 원천 3축: ① 플랜 해당 태스크 Produces 항목 전수 ② design-ref 해당 PNG 관찰과
   구현( tmpl/CSS/JS ) 대조 ③ 테스트·골든 증빙 — 셋 중 하나라도 미달이면 INCOMPLETE
3. INCOMPLETE → 원 구현자에게 결함 목록 회신(수정 후 재점검) — 구현자 자기 보고만으로
   완료 불인정(v1.44.0 시각 유리 사고 반영)
4. 코디네이터는 배치 단위로 make build+serve 재기동 후 라이브 스크린샷을 설계 스냅샷과
   대조 — 최종 시각 판정
5. 이후: 패키지 리뷰·최종 리뷰·make release·감사 루프(v1.44.0 절차 승계)
6. 엔진 OOM 재발 시 compose down -v 리셋
