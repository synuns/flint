# 회상 효용 2차·1차 편성 실행 계획 — M5 1단계·M6·M2 shadow·hooks.md (2026-12-15)

상태: approved (기획 docs/plans/2026-12-10-flint-recall-utility.md §3·§4·§5·§7 +
편성안 2026-12-15-recall-round2.md §3 1차 행[원본 워크트리 draft]. 사용자 착수
지시 2026-12-15. 격리 브랜치 빌드 — 원본 워크트리 대시보드 병행 런 회피.)

**Detail:** tests · **Target-min:** 11

## Global constraints

- 주석 전면 금지(internal/commentlint·scripts/check_comments.py — 코드·스크립트 전부).
- 픽스처 전부 합성. 실 엔진은 scratch 격리만(newTestRepo — lib/db/repo_test.go:90).
- 스키마 상향 금지: LatestSchemaVersion 22·뷰 정의 불변·신규 컬럼·신규 테이블
  금지. thresholds 신설은 thresholdMetas 표 행(코드 기본값+meta 오버라이드)으로만.
- 개인 데이터 불침투: LandRetrospect는 topic·summary에 store.SanitizeText를
  적입 전 적용. dry-run 기본 — 적입은 --commit 명시 시만.
- 원본 워크트리 미커밋 변경(대시보드 워킹셋)은 이 브랜치 밖 — 건드리지 않는다.

## Architecture

```mermaid
flowchart LR
  SRC1["incidents.jsonl"] --> T1
  SRC2["git log"] --> T2
  T1[T1 어댑터·SourcedItem] --> T3
  T2[T2 git 어댑터] --> T3
  T3[T3 파이프라인 pending 착지] --> T4[T4 CLI retrospect]
  T5[T5 thresholds·rollup] --> T4
  T6[T6 교정 단일소스·hooks.md]
  T7[T7 brief work_state]
  T8[T8 bridge·LOOP 계약]
  T9[T9 pending shadow]
  T10[T10 문서 계상]
```

## File structure

- lib/knowledge/retrospect_incident.go — 인시던트 JSONL lenient 파서·SourcedItem 형
- lib/knowledge/retrospect_git.go — git log 파서·분류
- lib/knowledge/retrospect.go — 적입 파이프라인(sanitize·claim·게이트·해시·스킵)
- lib/knowledge/retrospect_cmd.go — CLI 표면·플래그·dry-run 리포트
- lib/store/thresholds.go — retrospect_budget·retrospect_min_runes 기본값
- lib/db/rollup.go — retrospect_in·retrospect_promoted rollup
- lib/knowledge/correction.go — 교정 패턴 상수(단일 소스)
- lib/knowledge/brief.go — work_state 블록
- lib/knowledge/shadow.go — pending shadow 시뮬레이션
- docs/contracts/{cli.md,hooks.md,bridge.md}·docs/LOOP.md·docs/METRICS.md·README.md — 계약 동기
- flint-plugin/hooks/correction_filter.sh — Go 상수와 동기 테스트 대상

```mermaid
flowchart LR
  T1[T1 인시던트] --> T4
  T2[T2 git] --> T4
  T3[T3 파이프라인] --> T4
  T5[T5 thresholds·metrics] --> T4
  T4 --> T10
  T9 --> T10
  %% taskgraph
  T1 --> T4
  T2 --> T4
  T3 --> T4
  T5 --> T4
  T4 --> T10
  T9 --> T10
```

```mermaid
%% schedule
gantt
  title Predicted schedule (mm:ss)
  dateFormat X
  axisFormat %M:%S
  section lane 1
  T5 thresholds·rollup :t5, 0, 127s
  T4 CLI 표면 :t4, 127, 151s
  T10 문서 계상 :t10, 277, 102s
  section lane 2
  T1 인시던트 어댑터 :t1, 0, 102s
  section lane 3
  T2 git 어댑터 :t2, 0, 102s
  section lane 4
  T3 적입 파이프라인 :t3, 0, 102s
  section lane 5
  T6 교정 단일 소스·hooks.md 절 :t6, 0, 102s
  section lane 6
  T7 brief work_state :t7, 0, 102s
  section lane 7
  T8 bridge·LOOP 계약 :t8, 0, 102s
  section lane 8
  T9 pending shadow :t9, 0, 102s
```

critical path: T5 → T4 → T10 (6.3 min) · peak width 8 · predicted build 6.3 min · predicted total ≈ 9.8 min

## Tasks

### T1 인시던트 어댑터 · Complexity 4 (encoding) · Est. context 20k
**Owns:** lib/knowledge/retrospect_incident.go, lib/knowledge/retrospect_incident_test.go
**Components:** 1 **LOC owned:** 90 **Tests:** fast **Model:** sonnet **Est. time:** 2 min
**Produces:** `ParseIncidentLines(data []byte) []SourcedItem`
  `SourcedItem struct{Source, Ref, Kind, Topic, Summary, Claim string}`
  e.g. ParseIncidentLines(rule-block 3물리줄 레코드 + probe 1줄 레코드) -> [{Source:"incident", Kind:"rule-block", Claim:"lesson", Ref:"incident:L1"}]
  e.g. ParseIncidentLines(마지막 레코드가 잘린 채 끝) -> [] (미완성 버퍼는 조용히 버림)
파서: 물리 줄 누적 lenient JSON — 레코드가 미이스케이프 줄바꿈으로 여러
물리 줄에 걸침(줄 추가마다 json.Unmarshal 시도, 성공 시 emit·버퍼 리셋).
버퍼 상한 64KiB — 초과 시 그 버퍼는 버림(비JSON 꼬리·재파싱 방어).
규칙: (1) kind가 rule-block·rule-rewrite인 행만 통과 — Claim "lesson"·
Topic "incident <kind> <tool>"·Ref "incident:L<레코드 시작 물리줄번호>"·
Summary는 command 스니펫 80 rune 컷 (2) 그 외 kind는 스킵(버림) (3) 시각
필드는 현 로그에 없음 — 파싱하지 않는다.
**Review Focus:** `TestParseIncidentMultilineRecord`, `TestParseIncidentSkipsOtherKinds`,
`TestParseIncidentTruncatedTail`, `TestParseIncidentBufferReset`
**Notes:** 파일 경로 독립 — 파서는 []byte만 받고 T4가 읽어 전달.

### T2 git 어댑터 · Complexity 3 (encoding) · Est. context 16k
**Owns:** lib/knowledge/retrospect_git.go, lib/knowledge/retrospect_git_test.go
**Components:** 1 **LOC owned:** 80 **Tests:** fast **Model:** sonnet **Est. time:** 2 min
**Consumes:** SourcedItem (T1)
**Produces:** `ParseGitLog(log string) []SourcedItem`
  e.g. ParseGitLog("abc1234\x1f2026-12-01\x1ffix: 인코딩 회귀 테스트 추가\x1f본문") -> [{Claim:"lesson", Ref:"git:abc1234"}]
  e.g. ParseGitLog("def5678\x1f…\x1fdocs: README 갱신\x1f…") -> []
포맷: 레코드 구분자 \x1e·필드 구분자 \x1f(해시\x1f날짜\x1f제목\x1f본문).
분류(대소문자 무시): (fix|수리)&&(test|회귀) → lesson·(adr|계획|plan) →
decision·(runbook|런북) → procedure·그 외 drop. Ref "git:<해시 앞 7자>"·
Topic 제목 앞 6단어·Summary 제목+본문 120 rune.
규칙: (1) 분류 어휘는 Go 상수(claim_suggest.go 상수 관례 승계 — meta 오버라이드
아님) (2) 빈 본문·빈 제목 레코드는 drop.
**Review Focus:** `TestParseGitLogClassifies`, `TestParseGitLogDropsUnclassified`,
`TestParseGitLogEmptyFields`
**Notes:** --since 필터는 T4가 git log 인자로 전달(파서는 시각 무관).

### T3 적입 파이프라인 · Complexity 5 (state) · Est. context 30k
**Owns:** lib/knowledge/retrospect.go, lib/knowledge/retrospect_test.go
**Components:** 1 **LOC owned:** 130 **Tests:** slow **Model:** sonnet **Est. time:** 3.5 min
**Consumes:** SourcedItem (T1)
**Produces:** `LandRetrospect(ctx, st, items, budget, minRunes, commit) -> RetrospectReport`
  `RetrospectReport struct{Added, Skipped, Rejected int}`
  e.g. LandRetrospect(ctx, st, items5, 50, 40, false) -> {Added:3, Skipped:1, Rejected:1}
규칙: (1) item → rec map — import.go:241-251 필드 세트 미러(tags ["process"]·
domain "main"·confidence 0.5·content_hash)에 kind:"knowledge", topic, summary,
claim, status:"pending", origin:"retrospect:<source>:<ref>", source_path:Ref —
topic·summary·origin에 store.SanitizeText 선행 (2) rune 수 < minRunes →
Rejected (3) EnforceClaimPending 적용 후 ruleEvidenceMissing 재시행(write
경로 write.go:857와 동일 게이트 — import 흐름은 현행 미시행이나 retrospect는
명시 시행. 위반 Rejected) (4) store.Normalize + ContentHash(HashCanonical)
후 ExistsHash → Skipped (5) InsertBatch로 pending 착지 — Added, budget
도달 시 잔여 분 중단(리포트에 반영) (6) commit=false면 InsertBatch 미호출.
(Go는 (RetrospectReport, error) 이중 반환 — Added는 commit=false일 때 would-be 값)
**Review Focus:** `TestLandRetrospectDedup`, `TestLandRetrospectEvidenceGate`,
`TestLandRetrospectBudgetStops`, `TestLandRetrospectSanitizes`,
`TestLandRetrospectNoCommitNoWrite`
**Notes:** content_hash 도메인에 근거 id 포함 — origin에 ref가 있어 성립.

### T4 CLI 표면 · Complexity 5 (protocol) · Est. context 30k
**Owns:** lib/knowledge/retrospect_cmd.go, lib/knowledge/retrospect_cmd_test.go, lib/wire/registry.go, lib/wire/run.go, lib/wire/usage_registry_test.go, internal/doclint/test_delete_skip_test.go, docs/contracts/cli.md, README.md, README.ko.md, lib/i18n/i18n.go
**Components:** 3 **LOC owned:** 120 **Tests:** fast **Model:** sonnet **Est. time:** 3 min
**Consumes:** ParseIncidentLines (T1) · ParseGitLog (T2) · RetrospectBudget·RetrospectMinRunes (T5) · `LandRetrospect(ctx, st, items, budget, minRunes, commit) -> RetrospectReport` (T3)
**Produces:** `RunRetrospect(ctx context.Context, st wire.Store, args []string,
stdin io.Reader, stdout io.Writer) int` + init() `wire.Register("retrospect",
RunRetrospect)` + usageOrder "retrospect" 행.
플래그: --source git|incident|all(기본 all)·--since DURATION(git log 인자
전달)·--budget N(기본 th.RetrospectBudget — ≤0 값은 검증 오류 exit 3)·--dry-run(기본 동작)·--commit·
--add-source PATH(meta 키 retrospect_sources에 개행 결합 추가 —
lib/ops/tuning.go set SQL 패턴 승계, 적입 없이 등록만)·--json. 소스 파일:
위치 인자 path(인시던트 JSONL) + 등록 소스(meta). 소스가 전무하면 usage
오류 exit 3.
출력: dry-run — 후보 JSONL {topic,summary,claim,origin} 각 행 + 요약
`{"status":"dry-run","would_add":N,"skipped":N,"rejected":N,"next":"run with
--commit to apply"}`(lib/ops/maintain_stale.go:435 패턴). --commit 시
`{"status":"ok",...}`. exit: 성공·dry-run 0·서버 2·검증·usage 3.
i18n: usage.retrospect·err.retrospect_nosource(en/ko 평행맵 —
usage_i18n_test 커버). cli.md Contract 표 행·README 명령표 행·
commands_table_test 동기.
e.g. `flint retrospect --source git --dry-run` → JSONL 3행+요약 JSON, exit 0
e.g. 소스 없음 → `{"status":"error","reason":"no source"}` exit 3
**Review Focus:** `TestRunRetrospectDryRunDefault`, `TestRunRetrospectCommitApplies`,
`TestRunRetrospectNoSourceUsageError`, `TestRunRetrospectAddSourceRegisters`,
cli.md·usageOrder·i18n 동기(doclint)
**Notes:** 인시던트 소스는 --since 미적용(시각 필드 부재 — Ruling).

### T5 thresholds·rollup · Complexity 3 (numeric) · Est. context 18k
**Owns:** lib/store/thresholds.go, lib/store/thresholds_test.go, lib/db/rollup.go, lib/db/rollup_test.go, docs/METRICS.md, lib/wire/threshold_meta_test.go
**Components:** 2 **LOC owned:** 70 **Tests:** slow **Model:** sonnet **Est. time:** 2.5 min
**Produces:** Thresholds 필드 RetrospectBudget·RetrospectMinRunes +
thresholdMetas 행 2개(retrospect_budget 기본 50·retrospect_min_runes 기본
40, int) + rollupMemoryMetrics에 retrospect_in(origin LIKE 'retrospect:%'
AND status IN ('pending','active') 행 수 — 스냅숏 지표)·retrospect_promoted(동
prefix AND status='active') upsertWeeklyRollup 추가. METRICS.md §4.9 rollup
정의 목록에 2행(§7은 usage 토큰 전용 — 콜론 없는 metric은 그곳이 아님).
e.g. 기본 로드 → {RetrospectBudget:50, RetrospectMinRunes:40}
e.g. meta에 retrospect_budget=10 → 10 우선
**Review Focus:** `TestThresholdsRetrospectDefaults`, `TestThresholdsRetrospectOverride`,
`TestRollupRetrospectMetrics`, METRICS.md §4.9 정의 동기
**Notes:** T4가 소비 — 본 태스크 커밋 후 T4 파견(엣지).

### T6 교정 단일 소스·hooks.md 절 · Complexity 3 (encoding) · Est. context 16k
**Owns:** lib/knowledge/correction.go, lib/knowledge/correction_test.go, flint-plugin/hooks/correction_filter.sh, docs/contracts/hooks.md
**Components:** 1 **LOC owned:** 60 **Tests:** fast **Model:** sonnet **Est. time:** 2 min
**Produces:** `CorrectionPattern string` 상수(flint-plugin/hooks/correction_filter.sh
라인 6의 8교대 패턴 정규식 그대로 이식) + 동기 회귀 테스트(스크립트 파일에서
패턴 리터럴을 추출해 Go 상수와 문자열 일치 단언 — 드리프트 시 적색).
hooks.md: 제목 "SessionStart · UserPromptSubmit · Stop · PostCompact"로
확장·Contract 표에 UserPromptSubmit 행(→ correction_filter.sh — jq ±80자
스니펫 → flint write knowledge --source correction)·교정 필터 절 신설(스킵
조건·패턴 단일 소스 계약: Go 상수와 스크립트의 동기는 회귀 테스트가
강제).
e.g. 스크립트 라인 6 패턴 변경 시 테스트 적색(한쪽만 고치면)
**Review Focus:** `TestCorrectionPatternInSyncWithScript`,
`TestCorrectionPatternCoversEightPhrases`, hooks.md 구조(4단 준수·제목 갱신)
**Notes:** Ruling: 신규 커맨드(registry·usageOrder 충돌) 대신 동기 테스트 —
2차 M3에서 런타임 참조 전환 여부 재판정. SKILL.md 교정 지침 문자열은
불변(internal/doclint/correction_test.go).

### T7 brief work_state · Complexity 4 (state) · Est. context 22k
**Owns:** lib/knowledge/brief.go, lib/knowledge/brief_test.go
**Components:** 1 **LOC owned:** 80 **Tests:** slow **Model:** sonnet **Est. time:** 3 min
**Produces:** RunBrief 조립에 열린 work_state 블록 — hotSnapshotStateRows(st)·
hotSnapshotLines(lib/knowledge/hot.go — 같은 패키지 재사용)로 본문 뒤 상태
라인 추가 후 기존 ClampHot(BriefBudget) 그대로. 현재 프로젝트 우선 정렬·
StateSnapshotMax·rune cap 승계.
규칙: (1) 열린 work_state 0행일 때 출력 바이트 불변 — 골든 회귀 (2) 상태
라인은 hot 경로 위생(라벨 스코프·마스킹) 승계 — 별도 마스킹 코드 없음 (3)
본문이 빈 조기 반환 경로(brief.go:109-116)에서도 열린 work_state가 있으면
상태 블록은 표시 — 회귀 포함.
e.g. 열린 work_state 2행(프로젝트 A·B, 세션은 A) → A 우선 상태 라인이
brief 말단에 예산 내 배치
**Review Focus:** `TestBriefIncludesWorkState`, `TestBriefWorkStateProjectScope`,
`TestBriefEmptyWorkStateUnchanged`, 합성 2세션 병렬 실증
**Notes:** M6-a — v1.39 project-first 스냅숏 재사용(신규 쿼리 없음).

### T8 bridge·LOOP 계약 · Complexity 3 (protocol) · Est. context 14k
**Owns:** docs/contracts/bridge.md, docs/LOOP.md
**Components:** 1 **LOC owned:** 50 **Tests:** fast **Model:** sonnet **Est. time:** 2 min
**Produces:** bridge.md Contract에 파견 템플릿 규격 조항(파견 프롬프트 =
brief 출력 + read 안내 1줄)·회수 write-back 관례 조항(회수 보고서의 후보
지식 → flint write, 공유 세션 라벨). LOOP.md 파견 절(§파견 감독 부근)에
동일 규격 참조 1줄. 기존 4단 구조(Contract·Boundaries·Prohibitions·
Example) 준수 — 파견 규격은 Contract에, 라벨 스코프 경계는 Boundaries에.
e.g. 파견 프롬프트 = brief 블록 + "작업 전 flint read <질의> 1회" 안내
**Review Focus:** bridge.md 4단 구조 정합·LOOP.md 중복 서술 없음(참조 1줄)
**Notes:** M6-b·c — 코드 0. QUICKSTART·어댑터 문서는 파견 미언급(정찰
실증)이라 미손대 — Ruling.

### T9 pending shadow · Complexity 4 (numeric) · Est. context 20k
**Owns:** lib/knowledge/shadow.go, lib/knowledge/shadow_test.go, lib/knowledge/pending.go
**Components:** 1 **LOC owned:** 90 **Tests:** slow **Model:** sonnet **Est. time:** 3 min
**Produces:** `type ShadowPromoteReport struct{WouldPromote, Expire, Merge, Hold int; IDs []int}` +
`ShadowPromote(ctx, st, th, now) -> ShadowPromoteReport` (Go: (ShadowPromoteReport, error))
— pending 행 순회 verdictFor(Kind=="promote" → WouldPromote+IDs, 나머지 Kind별 카운트).
RunPending에 --shadow-promote 플래그 → 리포트 JSON `{"status":"shadow",
"would_promote":N,"expire":N,"merge":N,"hold":N,"ids":"1,2"}` 출력 후
exit 0(관측 전용 — 상태 변경 없음).
e.g. scratch에 나이 4일·본문 40 rune 합성 행 → would_promote 1
e.g. 나이 9일 행 → expire 카운트(현행 권고 의미 승계)
**Review Focus:** `TestShadowPromoteBoundary`, `TestShadowPromoteCounts`,
`TestPendingShadowFlagJSON`, pending 기존 출력 바이트 불변 골든
**Notes:** M2 1차 분 — auto 채널·RRF 페널티·롤백은 2차(편성표). 신규 i18n
키 없음(머신 JSON). `flint pending --json`은 이미 행별 verdict를 보고 —
본 리포트의 증분은 요약 집계뿐(판정 로직 verdictFor 재사용·이중 계산 없음).

### T10 문서 계상 · Kind: mechanical · Model: haiku · Est. context 8k
**Owns:** docs/plans/README.md, docs/plans/2026-12-10-flint-recall-utility.md
**Components:** 1 **LOC owned:** 20 **Tests:** fast **Kind:** mechanical **Est. time:** 1 min
**Produces:** plans 색인(docs/plans/README.md)에 본 실행 계획 행 등록 +
계열 기획서 §8 편성 순서에 1차 진행 표기(상태 줄 형식은 색인 기존 행과
동일 — doclint plans_index·status header 게이트 통과).
규칙: (1) 신규 서술 없음 — 색인 행·상태 표기만 (2) 본 플랜 문서는 수정
불가(계상 대상 아님).
**Review Focus:** plans_index 게이트 통과·status header 형식 정합
**Notes:** T4·T9 커밋 후 파견(문서 동기 게이트가 양 커맨드 검증 뒤).

### T11 계약 테이블 동기 계상 · Complexity 3 (protocol) · Est. context 12k
**Owns:** lib/cli/exit_contract_v101_test.go, lib/cli/wire_v08_test.go, lib/render/render_test.go, lib/knowledge/retrospect_cmd.go
**Components:** 1 **LOC owned:** 20 **Tests:** fast **Model:** sonnet **Est. time:** 1 min
**Produces:** 최종 리뷰 발견 3건의 소유권 계상 — retrospect 신규 등록·sanitize 호출지점의
계약 테이블 동기(exit 분류 테이블 retrospect 항목·usage 골든 retrospect 추가·
SanitizeText 초크포인트 allowExact에 retrospect 적입 경로 편입·dry-run 표시
경로는 retrospectRec 값 재사용). 파일 내용은 fixer 반영분 그대로 — 신규 서술 없음.
**Review Focus:** 3패키지 fast green·기존 단언 약화 없음
**Notes:** T0 체크포인트 흡수와 같은 계상 패턴(최종 리뷰 수정분 편입).

## Rulings

- Ruling: sequential [chain-d8da] - T5 thresholds를 T4 CLI가 소비(테스트가
  파싱 코드 실행)·T10 문서 계상은 doclint가 T4·T9 산출 검증 뒤 — 순서
  강제. - 병렬화 시 기본값·게이트 파급.
- Ruling: 인시던트 소스는 --since 미적용 — 로그에 시각 필드 부재(실측).
  budget 상한으로 통제. - 잘못되면 인시던트 전량 재관측 비용.
- Ruling: 교정 단일 소스는 Go 상수+동기 회귀 테스트 — 신규 커맨드는
  registry·usageOrder 충돌과 머신 출력 표면 확장. - 2차 M3 전환 시 재판정.
- Ruling: 소스 등록은 --add-source 플래그 meta 저장(round2 Q2 권고 승계) —
  config 스키마 확장 회피.
- Ruling: QUICKSTART·어댑터 문서는 파견 규격 미기재(정찰 실증) — bridge.md·
  LOOP.md만 갱신.
- Ruling: 원본 워크트리 워킹셋 종결은 소유 세션에 위임 — 격리 브랜치로
  회피(편성안 §5 의도 충족).

## Review Focus

- lib/knowledge(회상·파서·brief·shadow): library+CLI — protocol, encoding,
  state. 위험: 미이스케이프 개행 파싱 무한루프·게이트 미시행·brief 바이트
  변경·verdict 경계 오판.
- lib/store·lib/db(thresholds·rollup): data pipeline — numeric, state. 위험:
  기본값 오표기·오버라이드 무시·METRICS.md 미동기.
- docs(계약 4종): protocol. 위험: 4단 구조 이탈·commands_table·plans_index
  게이트 위반.
**Probe entry:** run=make build

## Self-review

- 커버: 기획 §3 M5 1단계(T1~T5)·§7 M6 a/b/c(T7·T8)·§4 M2 shadow 1차 분
  (T9)·§5 hooks.md 빚(T6) + 계상(T10). ✓
- 모서리: T1·T2·T3·T5·T6·T7·T8·T9 독립 병렬 — T4로 수렴(어댑터·파이프라인·
  thresholds 전부 커밋 후) — T10 문서 계상 마감. 체인 T5→T4→T10 = 6.5 min. ✓
- 공유 파일: registry.go·cli.md·README·i18n.go는 T4 단독. pending.go는 T9
  단독. thresholds.go T5·brief.go T7 — 분리. ✓
- 범위 밖 명시: M2 auto 전환·M3 미니 주입·event 완화·M5 2단계(트랜스크립트)·
  M4b — 2차·관측 게이트. 비커버(의도): §0 문제 정의·§1 비목표·§2 M1(1차
  회차 완료)·§6 M4(기준선 완료·M4b 말단)·§9 리스크·§10 결정 질문 — 편성안
  2차·관측 게이트 분. ✓
