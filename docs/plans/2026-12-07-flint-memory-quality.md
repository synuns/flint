# flint 기억 품질 개선 — 기계 계획

상태: active

**Review plan:** docs/plans/2026-12-07-flint-memory-quality.review.md
**Goal:** 기록 정화·검수 마찰 제거·휴면 회로·검색 완화·사용 계측·잔재 정리.
**Architecture:** lib(store 정화기 → knowledge 기록·검수·승격 → query 회상 → ops 유지관리 → db 롤업·스키마).
**Tech stack:** Go, pgx 기반 wire.Store, Doltgres 호환 SQL.
**Detail:** contracts
**Target-min:** 11

## Global constraints

- 코드에 주석 금지(전면 폐지 정책).
- 테스트는 합성 데이터만(실 운영 DB 절대 금지).
- 임계값은 lib/store/thresholds.go 코드 기본값 + meta 오버라이드로만.
- 빠른 테스트: `go test ./lib/... -count=1`(패키지 한정). 최종: `make ci`.
- 커밋: 숨은 체크포인트(autocommit off 기본).

```mermaid
flowchart LR
  H[훅·세션 유입] --> S[store 정화기]
  S --> K[knowledge 기록]
  K --> C[유형 제안]
  C --> P[검수 제안]
  C --> A[승격 게이트]
  K --> M[휴면 회로]
  Q[query 회상 완화] --> I[주입]
  I --> U[사용 마킹]
  U --> R[주간 롤업]
  D[스키마 잔재 DROP]
```

## File structure

- lib/store/sanitize.go — 전 채널 텍스트 정화(태그·경로·이메일)
- lib/knowledge/done.go — 세션 종료 기록(정화+사용 id)
- lib/knowledge/claim_suggest.go — 유형 추론 규칙
- lib/knowledge/write_claim.go — 쓰기 시 제안 선기록
- lib/knowledge/pending.go — 검수 제안 명령 정합
- lib/knowledge/approve.go — 다건 승격
- lib/ops/maintain_starved.go — 휴면 지식 배치 권고
- lib/query/read.go — 1차 매칭 완화
- lib/db/rollup.go — 주간 지표 확장
- lib/db/admin.go — v22 잔재 열 guarded DROP

```mermaid
flowchart LR
  T1[T1 정화 규칙]
  T2[T2 세션 종료 기록]
  T3[T3 유형 추론]
  T4[T4 선기록]
  T5[T5 검수 제안]
  T6[T6 다건 승격]
  T7[T7 휴면 회로]
  T8[T8 회상 완화]
  T9[T9 롤업 확장]
  T10[T10 잔재 DROP]
  T11[T11 등록 계약 반영]
  T12[T12 하류 테스트 정합]
  %% taskgraph
  T3
  T4
  T3
  T5
```

```mermaid
%% schedule
gantt
  title Predicted schedule (mm:ss)
  dateFormat X
  axisFormat %M:%S
  section lane 1
  T1 정화 규칙 :t1, 0, 102s
  section lane 2
  T2 세션 종료 기록 :t2, 0, 102s
  section lane 3
  T3 유형 추론 :t3, 0, 102s
  section lane 4
  T4 선기록 :t4, 0, 102s
  section lane 5
  T5 검수 제안 정합 :t5, 0, 102s
  section lane 6
  T6 다건 승격 :t6, 0, 102s
  section lane 7
  T7 휴면 회로 :t7, 0, 102s
  section lane 8
  T8 회상 1차 완화 :t8, 0, 102s
  section lane 9
  T9 롤업 확장 :t9, 0, 102s
  section lane 10
  T10 잔재 DROP :t10, 0, 102s
```

critical path: T1 (1.7 min) · peak width 10 · predicted build 1.7 min · predicted total ≈ 5.2 min (target ✓)

## Tasks

### T1 정화 규칙 · Complexity 4 (encoding) · Est. context 26k
**Owns:** lib/store/sanitize.go, lib/store/sanitize_test.go
**Components:** 1 **LOC owned:** 60 **Tests:** fast **Model:** sonnet **Est. time:** 2.5 min
**Produces:** SanitizeText(s: string) -> string (확장: thinking 태그 블록 제거·경로/이메일 마스킹)
규칙: (1) `<analysis>`, `<thinking>`, `antml:` 접두 태그는 여는~닫는 태그까지 제거, 미종결이면 그 지점부터 끝까지 제거 (2) `/Users/<seg>`·`/home/<seg>` 세그먼트를 `[home]` 으로 치환 (3) 이메일을 `[email]` 로 치환. 기존 제어문자 제거·`[flint]` 폴딩 유지.
e.g. SanitizeText("<analysis>x</analysis>ok") -> "ok"
e.g. SanitizeText("p <HOME>/demo/a.yml") -> "p [home]/a.yml" (문서 표기 <HOME> = /Users 또는 /home 접두)
e.g. SanitizeText("m <ADDR> z") -> "m [email] z" (문서 표기 <ADDR> = 이메일 형식 문자열, 플랜 파일은 리터럴 금지)
e.g. SanitizeText("<thinking>tail") -> ""
**Review Focus:** `test_tag_pair_removed`, `test_tag_unclosed_drops_tail`, `test_users_segment_masked`, `test_email_masked`, `test_flint_marker_fold_still_works`
**Notes:** 닫는 태그는 대소문자 무관. `[home]` 치환 후 나머지 경로는 보존.

### T2 세션 종료 기록 · Complexity 4 (state) · Est. context 30k
**Owns:** lib/knowledge/done.go, lib/knowledge/done_test.go
**Components:** 1 **LOC owned:** 70 **Tests:** fast **Model:** sonnet **Est. time:** 3 min
**Consumes:** SanitizeText(s: string) -> string (확장: thinking 태그 블록 제거·경로/이메일 마스킹) (T1)
**Produces:** parseUsedIDs(payload: map[string]any) -> []int
세션 종료 기록 경로: (1) sessions.summary 저장 전 SanitizeText 적용(agent sanitize는 현행 유지) (2) stdin payload의 선택 필드 `used_knowledge`(정수 배열)를 파싱해 knowledge_reads에 kind='used' 행으로 기록(세션 라벨과 함께).
e.g. parseUsedIDs({"used_knowledge":[12,34]}) -> [12,34]
e.g. parseUsedIDs({}) -> []
**Review Focus:** `test_summary_sanitized_on_write`, `test_used_ids_recorded`, `test_missing_field_no_rows`
**Notes:** 빈 배열·문자열 혼입은 무시(스킵). INSERT는 기존 knowledge_reads writer 재사용 또는 동형 쿼리.

### T3 유형 추론 · Complexity 3 (deep) · Est. context 22k
**Owns:** lib/knowledge/claim_suggest.go, lib/knowledge/claim_suggest_test.go
**Components:** 1 **LOC owned:** 50 **Tests:** fast **Model:** sonnet **Est. time:** 2 min
**Produces:** SuggestClaim(topic: string, summary: string) -> string
반환: "decision"|"procedure"|"lesson"|"". "event"는 미반환(백필 전용 의미 보존). 규칙(주제+요약 통합, 우선순위 순): 결정/계약/채택/도입/확정/contract/decide→decision; 절차/단계/방법/회로/runbook/procedure→procedure; 교훈/사고/실패/재발/주의/깨진/플레이크/lesson/incident/flake→lesson; 신호 없으면 "".
e.g. SuggestClaim("뷰 정의 단일 소스 계약","...") -> "decision"
e.g. SuggestClaim("훅이 bash 3.2에서 깨진다","...") -> "lesson"
e.g. SuggestClaim("일지","") -> ""
**Review Focus:** `test_decision_keywords`, `test_lesson_keywords`, `test_no_signal_empty`, `test_event_never_returned`
**Notes:** 매칭은 소문자 변환 후 부분 문자열. 규칙 표는 맵 슬라이스 하나로.

### T4 선기록 · Complexity 2 (state) · Est. context 18k
**Owns:** lib/knowledge/write_claim.go, lib/knowledge/write_claim_test.go
**Components:** 1 **LOC owned:** 20 **Tests:** fast **Model:** sonnet **Est. time:** 1.5 min
**Consumes:** SuggestClaim(topic: string, summary: string) -> string (T3)
**Produces:** EnforceClaimPending(recs: []map[string]any) -> []map[string]any (동작 확장)
claim 미설정 행에 SuggestClaim 결과가 비면 아니면 claim 필드에 선기록 후 기존 pending 판정 진행. 빈 추론은 현행 유지.
e.g. claim-less rec topic "커밋 규칙 계약" -> rec.claim == "decision"
e.g. claim-less rec topic "일지" -> rec.claim unset
**Review Focus:** `test_claim_prefilled`, `test_empty_suggestion_keeps_pending`

### T5 검수 제안 정합 · Complexity 2 (protocol) · Est. context 18k
**Owns:** lib/knowledge/pending.go, lib/knowledge/pending_test.go
**Components:** 1 **LOC owned:** 25 **Tests:** fast **Model:** sonnet **Est. time:** 1.5 min
**Consumes:** SuggestClaim(topic: string, summary: string) -> string (T3)
**Produces:** verdictFor(row) 의 안내 문구·JSON next 필드에 `--claim <값>` 포함
promote 판정의 제안 명령을 `approve --id N` 에서 `approve --id N --claim X` 로(X=SuggestClaim 값, 빈면 "decision|procedure|lesson" 안내). 표준 출력과 --json 양쪽.
e.g. topic "훅 깨짐" 행의 next -> "approve --id 911 --claim lesson"
**Review Focus:** `test_suggest_command_includes_claim`, `test_json_next_includes_claim`

### T6 다건 승격 · Complexity 3 (protocol) · Est. context 24k
**Owns:** lib/knowledge/approve.go, lib/knowledge/approve_test.go
**Components:** 1 **LOC owned:** 45 **Tests:** fast **Model:** sonnet **Est. time:** 2.5 min
**Produces:** RunApprove(ctx, st, args, stdin, stdout) -> int (확장: --ids 1,2,3 [--claim X])
--ids 파싱(쉼표 정수 목록), 각 id에 기존 ApproveWithClaim 적용(--claim은 목록 전체에 적용, 행에 이미 유효 claim이면 그대로 존중). 단일 --id 경로는 현행 유지. 결과는 JSON 배열 {"status":"approved","ids":[...]}.
e.g. args ["--ids","5,6","--claim","decision"] -> {"status":"approved","ids":[5,6]}
**Review Focus:** `test_ids_bulk_approve`, `test_ids_invalid_number_usage_error`, `test_existing_claim_respected`
**Notes:** 일부 실패 시 부분 성공 목록과 실패 id를 함께 보고.

### T7 휴면 회로 · Complexity 5 (state) · Est. context 34k
**Owns:** lib/ops/maintain_starved.go, lib/ops/maintain_starved_test.go, lib/ops/maintain.go(등록 1줄), lib/store/thresholds.go(키 1줄)
**Components:** 1 **LOC owned:** 90 **Tests:** fast **Model:** sonnet **Est. time:** 4 min
**Produces:** maintainRunRecallStarved(ctx, st, args, stdout) -> int · 신규 키 starved_days(기본 30, pos-float/int)
maintain 테이블에 `--recall-starved [--days N] [--limit M]` 등록. active 지식 중 최근 회상이 starved_days 초과(또는 미회상)를 recall_events 집계로 조회해 JSON 목록 출력: {id, topic, last_recalled_at|null, age_days, suggest}. suggest 규칙: 미회상+수명 초과 → "invalidate", 회상 이력 있으나 오래됨 → "reaffirm". 적용은 기존 reaffirm/invalidate 명령에 맡김(이 과제는 권고만).
e.g. 45일 미회상 행 -> {"id":91,"suggest":"invalidate","age_days":45}
**Review Focus:** `test_starved_never_recalled_suggests_invalidate`, `test_starved_old_recall_suggests_reaffirm`, `test_days_override`, `test_limit`
**Notes:** fake Store에 집계 쿼리 필요하면 기존 fake 확장(합성 행). thresholds.go 등록 형식은 이웃 키 참조.

### T8 회상 1차 완화 · Complexity 5 (deep) · Est. context 34k
**Owns:** lib/query/read.go, lib/query/read_test.go
**Components:** 1 **LOC owned:** 60 **Tests:** fast **Model:** sonnet **Est. time:** 4 min
**Produces:** 1차 회상 쿼리(토큰 전부 AND → 토큰별 OR 매칭, 일치 토큰 수 내림차순 정렬)
1차 쿼리를 완화: 각 토큰 OR LIKE, 정렬은 (일치 토큰 수, 기존 회상 점수) 순. 0힡 시 기존 fallback 경로 유지(중복 로직은 fallback이 우선하던 OR 절을 1차와 공유하도록 정리). 결과 상한·필드는 현행 유지.
e.g. 토큰 ["a","b"] where a만 있는 행도 반환, a+b 행이 a행보다 상위
**Review Focus:** `test_partial_token_match_returned`, `test_more_matches_ranks_higher`, `test_zero_hit_still_falls_back`, `test_rank_respects_recall_score`
**Notes:** SQL은 Doltgres 호환(기존 쿼리 스타일 유지). fallback 제거 아님.

### T9 롤업 확장 · Complexity 4 (numeric) · Est. context 30k
**Owns:** lib/db/rollup.go, lib/db/rollup_test.go
**Components:** 1 **LOC owned:** 80 **Tests:** fast **Model:** sonnet **Est. time:** 3.5 min
**Produces:** weekly_rollups 신규 metric 4종 산식
지표: pending_in(주간 pending 유입), approved(주간 승격), coverage_pct(창 내 회상된 active/active), used_pct(회상 중 사용 마킹 비율 — num=used·den=hot, coverage_pct와 동일 부분/전체 문형), hot_fresh_days(주입 id 평균 나이, 일수 저장 — SQL 내 단일 변환). metric명은 이 표기 그대로 weekly_rollups에 적재, num/den 구조는 기존 호환. 산출은 기존 롤업 주기에 편입.
e.g. coverage_pct: num=회상된 active 수, den=active 수
**Review Focus:** `test_coverage_pct`, `test_used_pct_zero_divide_safe`, `test_pending_flow_counters`, `test_metric_names_match_contract`
**Notes:** den 0이면 행 생략(기존 관례 따름).

### T11 등록 계약 반영 · Complexity 1 (state) · Est. context 12k
**Owns:** lib/db/schema_gates.go, lib/i18n/i18n.go, lib/ops/maintain_modes_test.go
**Components:** 1 **LOC owned:** 6 **Tests:** fast **Kind:** mechanical **Model:** haiku **Est. time:** 1.5 min
**Produces:** T7·T10의 등록 산출물 확정 커밋(스키마 게이트 v22 항목·maintain 모드 목록 카운트·usage 문구)
작업: t7·t10이 작성한 3파일의 현행 내용이 등록 계약(schema_gates gates 항목·maintain_modes 카운트·i18n 문구)과 일치하는지 대조하고 계약 테스트를 실행해 보고한다. 신규 코드 작성 없음(검증·커밋만).
e.g. TestSchemaGatesCoverAdmin -> pass · TestMaintainModeRegistryContract -> pass
**Review Focus:** `test_registration_contract_files_consistent`
**Notes:** t7·t10 완료 보고 후에만 파견(동시 편집 충돌 방지).

### T10 잔재 DROP · Complexity 3 (state) · Est. context 22k
**Owns:** lib/db/admin.go, lib/db/admin_test.go
**Components:** 1 **LOC owned:** 40 **Tests:** slow **Model:** sonnet **Est. time:** 3 min
**Produces:** ensureSchemaV22 — knowledge.recall_score·last_recalled_at 잔재 열 guarded DROP
v21 게이트 패턴 그대로 v22: 열 존재 시에만 DROP(IF EXISTS), schema_version 22 기록. 신규 스키마에는 이미 부재. echo 모순 후보 노출은 기존 --conflict-suspects가 다루는지 확인만(변경 최소).
e.g. v21 DB 마이그레이션 후 -> 열 부재·meta schema_version=22
**Review Focus:** `test_v22_drops_legacy_columns`, `test_v22_idempotent`, `test_fresh_schema_untouched`
**Notes:** 실DB 슬로우 테스트는 격리 커밋 후 파견(기존 관례).

### T12 하류 테스트 정합 · Complexity 3 (state) · Est. context 26k
**Owns:** lib/knowledge/brief_test.go, lib/knowledge/read_test.go, lib/knowledge/read_versions_test.go, lib/cli/read_versions_test.go
**Components:** 1 **LOC owned:** 40 **Tests:** fast **Model:** sonnet **Est. time:** 3 min
**Produces:** T8 1차 OR 매칭 파급 11테스트 녹색화(가짜 폴백 판별식 교체·인자 수 단정 갱신)
작업: (1) fake whyQueryFn·cli fake의 1차/폴백 분기를 " OR " 유무에서 폴백 판별식(tags 접합면 포함 여부 또는 폴백 전용 SQL 마커)으로 교체 (2) TestBriefRankedSQLShape 인자 수 단정 4→5(matchsum). 대상: lib/knowledge 6건(BriefRankedSQLShape·RRFKInjection·WhyTokenEvidence·WhyDefaultSeal·WhyFallbackRRF·RecallSignalWiring) + lib/cli 5건(ReadDashDashTreatsRestAsQuery·ReadEventRecordsFallback·ReadAsOfAddsField·ReadFallbackOnZeroPhrase·ReadPhraseHitUnchanged). 통과 중인 동일 패턴(lib/knowledge/read_test.go:871)은 미수정, lib/knowledge/read_versions_test.go:534(recallWiringQueryFn)는 파급 6건 중 1건의 원인으로 수리 포함(분류 정정).
e.g. go test ./lib/knowledge ./lib/cli → 파급 11종 전부 PASS
**Review Focus:** `test_fake_fallback_discriminator_updated`, `test_brief_arg_count_matchsum`
**Notes:** T8 파급 직계 — t8-read에게 배정.

### T13 Repo 경유 수리 반영 · Complexity 1 (state) · Est. context 10k
**Owns:** lib/db/reads.go
**Components:** 1 **LOC owned:** 6 **Tests:** fast **Kind:** mechanical **Model:** haiku **Est. time:** 1 min
**Produces:** RecordKnowledgeReads의 kind 'used' 허용(리뷰 수리분 확정 커밋)
작업: rev-knowledge가 수리한 내용(used kind 허용 — T9 used_pct·T2 recordUsedKnowledge와 정합)이 현행 트리에 존재하는지 대조하고 go test ./lib/db -run 'TestRecordKnowledgeReads|Rollup' -count=1 실행해 보고. 신규 코드 없음.
e.g. kind='used' INSERT 경로 -> 계약 테스트 PASS
**Review Focus:** `test_used_kind_allowed_in_recorder`
**Notes:** 검증·커밋만(리뷰 수리 직계).

### T14 임계치 동결 목록 반영 · Complexity 1 (state) · Est. context 10k
**Owns:** lib/wire/threshold_meta_test.go
**Components:** 1 **LOC owned:** 2 **Tests:** fast **Kind:** mechanical **Model:** haiku **Est. time:** 1 min
**Produces:** frozenThresholdKeys에 starved_days 항목 반영(리뷰 수리분 확정 커밋)
작업: rev-ops가 수리한 동결 목록 1항목 삽입이 현행 트리에 존재하는지 대조하고 go test ./lib/wire -run TestThresholdRegistrySingleSource -count=1 녹색을 보고. 신규 코드 없음.
e.g. TestThresholdRegistrySingleSource -> pass
**Review Focus:** `test_frozen_keys_includes_starved_days`
**Notes:** 검증·커밋만(리뷰 수리 직계).

## Review Focus

- lib/store·lib/knowledge·lib/query: library — deep, encoding, state. 위험: 태그 경계 오판·한글 키워드 정규화·claim 오판.
- approve·pending·maintain 표면: CLI — protocol, state. 위험: 플래그 조합·부분 실패 보고.
- rollup·admin: data pipeline — numeric, state. 위험: 0 나눗기·마이그레이션 재진입.
**Probe entry:** run=make build

## Self-review

- 커버: 리뷰 플랜 7부 = T1·T2(정화), T5·T6(정합·다건), T3·T4(제안), T7(휴면), T8(완화), T9(계측), T10(잔재). ✓
- 모서리: T1→T2, T3→T4, T3→T5 만. 공유 파일 없음(T7의 maintain.go·thresholds.go는 자기 소유 분만). ✓
- TUI 비적용: 선기록으로 claim-less 행이 드물어짐 — 리뷰 플랜 범위 유지. ✓
