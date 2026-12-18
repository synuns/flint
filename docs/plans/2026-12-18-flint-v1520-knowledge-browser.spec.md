# v1.52.0 지식 브라우저 탭 — 스펙 (2026-12-18)
상태: active

출처: OpenViking 리서치(memory openviking-research.md) + 기획 리뷰 2건
(아키텍처·스코프) 통과안 반영. 대시보드 v1.44.0에서 연기된 "엔진 DB
list·detail 뷰어"의 자리 중 **knowledge 테이블 열람**만 실현하는
후속 — 엔진 내부 뷰는 여전히 비목표.

## 1. 표면

대시보드(`flint report --serve`) C-Tabs에 여섯 번째 탭 **Knowledge**:

- **리스트**: active knowledge 카드 요약 행 — ID·topic·claim·
  confidence·태그·origin(적립 경로)·recall_score·read_count·
  마지막 회상일. 페이지 로드 시 조립이 아니라 탭 선택 시 클라이언트
  fetch(탭 조립 예산 `serveTabsBudget` 800ms 보호 — page.go:66).
- **필터**: claim 축·태그·검색어 — 전부 클라이언트에서.
- **열람**: 카드 클릭 → 디테일 패널 — 본문 content·출처·링크·
  supersede 계보·회상 이력. 목록은 요약만(L0/L1), 본문은 선택 로드
  (L2) — OpenViking 3단 로딩의 결정론 해석.
- 모바일 아코디언(tabs-accordion)에도 여섯 번째 항목.

## 2. 데이터 계약

- `GET /api/knowledge.json` — 목록. 상한 있음(기본 50·최대 200),
  `total`·`truncated` 포함.
- `GET /api/knowledge.json?id=N` — 디테일 1건. 없으면 404.
- 요청 단위 Store 생성(newStore → defer Close) — server.go 기존
  패턴. 쿼리는 wire.QueryOnce 통로(serve_tabs.go tabsStaleSuspects
  선례). read CLI --fields 출력 파싱에 의존하지 않는다.
- **살균**: 응답의 모든 문자열 필드는 render.Masked/Text 조크포인트
  경유(brief·read·report와 동일 계층).
- 상태 코드: Store 장애 503({"error":"knowledge unavailable"})·
  잘못된 id/status 400·없는 id 404 — handlePendingApprove 선례.

## 3. i18n

- 템플릿 data-i18n 키(`tab.knowledge.*`)·카탈로그
  (`lib/dashboard/assets/i18n.json`) ko/en 쌍·app.js 클라이언트
  문자열(빈 상태·에러·로딩 등)도 키 경유.
- 검증: EN 전환 후 잔여 [가-힣] DOM 스캔(VERIFY.md §3) — 이번
  탭 신규 분량 전체 대상.

## 4. 동반 수리 — loopband aria-label

`lib/dashboard/components/loopband/tmpl.go`의 `loop-trans` 전이
커넥터 `aria-label="{{$s.Out.Label}}"` 3종 — 값이 한국어 라벨로
하드코딩되어 EN 전환 시 잔존(memory loopband-arialabel-i18n-gap).
data-i18n-aria-label 훅 추가 + 카탈로그 키 등록으로 수리.

## 5. 경계 (비목표 재확인)

- 엔진 내부(dolt 시스템 뷰·시스템 테이블) 열람 비목표 유지.
- 세션 그룹핑 뷰(OpenViking Studio Sessions 상당)는 이번 범위 밖 —
  origin 필드 표기만.
- 쓰기 액션 없음 — 탭은 읽기 전용(쓰기 핸들러는 기존 pending·
  maintain에 이미 있음).
- 원격 노출 없음 — 127.0.0.1 서빙 그대로.

## 6. 검증·게이트

- 검증은 **합성 데모 시드만**(seed --demo) — 개인 운영 DB·실측
  수치 문서 반영 금지.
- docs/dashboard/VERIFY.md 7단계(§0~§6) 전항목 — dash_css_audit
  선행·양 테마·DOM 스캔·WCAG 4.5:1·버튼 스모크·커밋 후 재빌드.
- archlint·check_structure·make ci 통과. 신규 컴포넌트 계약
  등록(COMPONENTS.md 레지스트리 갱신) — 문서=코드와 동일 게이트.
- **발행 게이트: push·PR·tag·release 전부 사용자 명시 허용 전까지
  금지.**
- 코드 기본값 임계값 없음(신규 튜닝값 불필요 — 상한은 코드 상수로
  등록표 아님).
- Go 코드 주석 금지(신규 코드 전면).