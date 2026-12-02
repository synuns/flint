# v1.47.0 플랜 — 하드코딩 수리·digest·links (2026-12-02)

상태: active

**Goal:** 하드코딩(~45 사이트)을 단일 소스+가드로 수리고 스펙(0. 목적)의 A·B를 구현한다.
**Architecture:** Go·Doltgres·등록표=코드 단일 소스·render 단일 출구.
**Tech stack:** Go·pgx·charmbracelet — Node 없음.
**Spec path:** docs/plans/2026-12-02-flint-v1470-digest-links.spec.md
**Detail:** tests
**Target-min:** 19

**전역 제약(스펙 7. 비목표 포함 전부 준수):**
- 주석 금지·튜닝값은 thresholds.go 등록만·개인 데이터·실DB 수치 금지·표면 영어·문서 한국어
- 커밋 작성자는 로컬 git 설정을 따른다
- `Formula/`·README 2종·`docs/BREW.md`·`.github/workflows/ci.yml`은 병렬 brew 작업물 — 손대지 않는다·`docs/plans/2026-12-01-*` 수정 금지
- fast `go test -count=1 <경로>`·실DB는 finish 시에만

```mermaid
flowchart LR
  REG[등록표] --> SURF[표면]
  SURF --> FEAT[A 확장]
  REG --> REL[B2 필터]
  FEAT --> DOC[계약 문서] & MET[계측]
  DOC & MET --> DOCS[문서 동반]
```

## 파일 구조

- status.go·thresholds.go / write.go·write_claim.go·read.go / tools.go / registry.go / usage.go / graph / SKILL·cli.md

```mermaid
flowchart LR
  T1[T1 status 등록표]
  T2[T2 source·채널]
  T3[T3 claim·잔여]
  T4[T4 ops 키]
  T5[T5 status·volclass]
  T6[T6 MCP]
  T7[T7 wire·cli]
  T8[T8 dashboard]
  T9[T9 i18n·doclint]
  T10[T10 A1 확장]
  T11[T11 B2 필터]
  T12[T12 계약 문서]
  T13[T13 계측]
  T14[T14 문서 동반]
  %% taskgraph
  T1 --> T2
  T1 --> T3
  T1 --> T5
  T2 --> T4
  T2 --> T10
  T6 --> T10
  T10 --> T12
  T10 --> T13
  T10 --> T14
  T12 --> T14
  T13 --> T14
```

```mermaid
%% schedule
gantt
  title Predicted schedule (mm:ss)
  dateFormat X
  axisFormat %M:%S
  section lane 1
  T7 wire·cli 등록 정리 :t7, 0, 175s
  T12 A2·B1 계약 문서 :t12, 277, 151s
  T14 문서 동반 :t14, 428, 199s
  section lane 2
  T9 i18n usage·doclint 가드 :t9, 0, 151s
  T13 B3 계측 :t13, 277, 151s
  section lane 3
  T1 store status 등록표 승격 :t1, 0, 127s
  T3 knowledge claim·status·relation 잔여 :t3, 127, 321s
  section lane 4
  T6 MCP 표면 정리 :t6, 0, 127s
  T5 ops·db status·volclass 잔여 :t5, 127, 199s
  section lane 5
  T8 dashboard relation·stale 사본 :t8, 0, 127s
  T2 knowledge source·read채널·read.go 정리 :t2, 127, 175s
  T4 ops thresholds 키 수리 :t4, 302, 248s
  section lane 6
  T11 B2 related active 필터 :t11, 0, 102s
  T10 A1 source 확장·MCP 전달·어휘 재사용 :t10, 127, 151s
```

critical path: T6 → T10 → T12 → T14 (10.5 min) · peak width 6 · predicted build 10.5 min · predicted total ≈ 14.0 min (target ✓)

## 섹션 1 — 등록표 기반

**Probe entry:** call=store.IsValidStatus · run=go run ./cmd/flint tuning list

### T1 store status 등록표 승격 · Complexity 4 · Est. context 24k
**Owns:** lib/store/status.go, lib/store/pipeline.go, lib/store/status_test.go
**Components:** 2 **LOC owned:** 90 **Tests:** fast **Model:** sonnet
**Est. time:** 2.5 min
**Produces:** store.StatusVocabulary() -> []string · store.IsValidStatus(s string) -> bool · 상수 store.StatusPending·store.StatusActive·store.StatusInvalidated (string)
- `e.g. store.IsValidStatus("pending") -> true`
- `e.g. store.IsValidStatus("superseded") -> false`
- `e.g. store.StatusVocabulary() -> ["pending","active","invalidated"]`
**Review Focus:** `test_vocab_sorted_stable` — 반환 순서 고정·`pipeline_branches_use_consts` — lib/store/pipeline.go:32,34 분기 상수 참조
**Steps:** 1 실패 가드 테스트 → 2 FAIL → 3 registry+치환 → 4 PASS
**Notes:** superseded는 파생 상태(invalidated+superseded_by — repo.go 표현)로 등록표에 넣지 않는다.

### T2 knowledge source·read채널·read.go 정리 · Complexity 5 · Est. context 38k
**Owns:** lib/knowledge/write.go, lib/knowledge/compact.go, lib/knowledge/pipeline.go, lib/knowledge/read.go, lib/knowledge/source_vocab_test.go, lib/knowledge/read_versions_test.go
**Components:** 4 **LOC owned:** 130 **Tests:** fast **Model:** sonnet
**Est. time:** 3.5 min
**Consumes:** (없음 — T1 코드 참조는 간선 T1→T2가 보장)
**Produces:** knowledge.SourceVocabulary() -> []string · knowledge.DefaultSource() -> string · knowledge.ReadChannelVocabulary() -> []string · knowledge.OriginVocabulary() -> []string
e.g. knowledge.SourceVocabulary() -> ["hook","manual","mcp","correction","gap"]
e.g. knowledge.OriginVocabulary() -> ["agent","human"]
**Review Focus:** `test_source_error_text_derived` — read.go:374 기대 문구 등록표 파생·`test_default_source_const` — write.go:274·compact.go:59 상수 참조·`test_pipeline_matrix_iterates` — knowledge/pipeline.go:23-68 매트릭스 등록표 순회·`test_read_status_validated` — read.go:409 store.IsValidStatus 경유
**Steps:** 1 실패 테스트 → 2 FAIL → 3 accessor+치환 → 4 PASS
**Notes:** sourceRegistry는 write.go 유지 — accessor만 추가.

### T3 knowledge claim·status·relation 잔여 · Complexity 5 · Est. context 36k
**Owns:** lib/knowledge/write_claim.go, lib/knowledge/approve.go, lib/knowledge/brief.go, lib/knowledge/hot.go, lib/knowledge/import.go, lib/knowledge/import_jsonl.go, lib/knowledge/import_pam.go, lib/knowledge/export.go, lib/knowledge/export_pam.go, lib/knowledge/echo.go, lib/knowledge/claim_vocab_test.go
**Components:** 10 **LOC owned:** 120 **Tests:** fast **Model:** sonnet
**Est. time:** 3.5 min
**Consumes:** store status 상수 (T1)
**Produces:** knowledge.ClaimVocabulary() -> []string · knowledge.RelSupersedes = "supersedes" (exported const)
e.g. knowledge.ClaimVocabulary() -> ["decision","procedure","lesson","event"]
**Review Focus:** `test_claim_export_matches_switch` — write_claim 어휘와 분기 일치·`test_pam_supersedes_const` — export_pam.go:507,510·import_pam.go:278 상수·`test_echo_relations_in_store_vocab` — echo.go:23 EchoRelation이 store.RelationVocabulary 부분집합 가드·approve.go:188·brief.go:90·import*:141,147,242 상수화
**Steps:** 1 실패 테스트 → 2 FAIL → 3 export+치환 → 4 PASS
**Notes:** hot.go:316 "decision"은 hot_view(views.sql adr 태그) 라벨로 별개 — 손대지 않는다. read.go는 T2 소유.

### T4 ops thresholds 키 수리 · Complexity 5 · Est. context 36k
**Owns:** lib/ops/tuning.go, lib/ops/diagnosis.go, lib/ops/maintain_meta.go, lib/ops/autotune.go, lib/ops/check_freshness.go, lib/ops/check_plugin_gap.go, lib/ops/report.go, lib/ops/ops_keys_test.go
**Components:** 7 **LOC owned:** 120 **Tests:** fast **Model:** sonnet
**Est. time:** 3.5 min
**Consumes:** knowledge.SourceVocabulary (T2)
**Produces:** ops.TuningKeyKnown(k string) -> bool (가드용 export)
- `e.g. ops.TuningKeyKnown("hot_budget") -> true`
- `e.g. ops.TuningKeyKnown("nope") -> false`
**Review Focus:** `test_seed_keys_derived` — tuning.go:433 목록이 Seed=true 파생·`test_diagnosis_keys_known` — diagnosis.go:37-112 리터럴 전부 TuningKeyKnown 통과·`test_report_counters_derived` — report.go:548-556 카운터 맵이 source 등록표 파생·`test_clamp_rejects_unknown` — check_* 미지 키 거부·maintain_meta.go:229 기본값을 ThresholdMetaByKey 조회로
**Steps:** 1 실패 테스트 → 2 FAIL → 3 파생화+가드 → 4 PASS
**Notes:** thresholdsForPrune(db)는 T13 소유.

### T5 ops·db status·volclass 잔여 · Complexity 4 · Est. context 30k
**Owns:** lib/ops/volclass.go, lib/ops/maintain_supersede.go, lib/ops/maintain_recall.go, lib/ops/maintain_stale.go, lib/db/admin.go, lib/ops/volclass_callers_test.go, lib/ops/volclass_v1400_test.go
**Components:** 5 **LOC owned:** 100 **Tests:** fast **Model:** sonnet
**Est. time:** 3 min
**Consumes:** store status 상수 (T1)
**Produces:** (내부 상수 set — cross-package 소비 없음)
**Review Focus:** `test_volclass_channels_have_callers` — volclass.go:58 채널값("human"·"correction"·"import"·"vault") 각각의 실제 호출부 대조 — 호출부 없는 값은 제거하고 근거를 보고·`test_admin_status_consts` — admin.go:1028,1085,1089 상수화·`test_maintain_branches` — maintain_supersede.go:55·maintain_recall.go:526 상수화
**Steps:** 1 실패 테스트 → 2 FAIL → 3 상수화 → 4 PASS
**Notes:** maintain_stale.go 출력 JSON은 출력 프로토콜 — 고정 테스트만.

## 섹션 2 — 표면

### T6 MCP 표면 정리 · Complexity 5 · Est. context 34k
**Owns:** lib/mcp/tools.go, lib/mcp/serve.go, lib/mcp/mcp_manifest_test.go
**Components:** 2 **LOC owned:** 140 **Tests:** fast **Model:** sonnet
**Est. time:** 3.5 min
**Produces:** mcp.ToolNames() -> []string
- `e.g. mcp.ToolNames() -> ["flint_read","flint_write","flint_hot","flint_pending","flint_approve","flint_work"]`
**Review Focus:** `test_manifest_matches_names` — ToolsManifest가 ToolNames 파생·`test_dispatch_covers_names` — DispatchTool switch가 이름 목록 전체 커버(컴파일 타임 아니면 가드 테스트)·`test_verb_map_has_wire_lookup` — tool→argv 동사 매핑표 상수화+wire.Lookup(cmd) 존재 가드·`test_serve_assembles_manifest` — serve.go:44 안내문이 ToolNames 조립
**Steps:** 1 실패 테스트 → 2 FAIL → 3 슬라이스 단일화+파생 → 4 PASS
**Notes:** kind(86,287)·origin(74)·claim(116) 어휘 재사용은 T10 소유 — 이 태스크는 이름·verb·manifest만.

### T7 wire·cli 등록 정리 · Complexity 4 · Est. context 28k
**Owns:** lib/wire/run.go, lib/wire/registry.go, lib/wire/threshold_meta_test.go, lib/cli/root.go, lib/knowledge/knowledge.go, lib/wire/wire_registry_single_test.go
**Components:** 4 **LOC owned:** 80 **Tests:** fast **Model:** sonnet
**Est. time:** 2.5 min
**Produces:** (내부 재배치 — cross 소비 없음)
**Review Focus:** `test_special_lists_in_registry` — run.go:89-105 특수 커맨드 목록(version|teardown|mcp|update|seed|engine 등)이 registry.go 이관·`test_register_once` — cli/root.go:37-41 vs knowledge/knowledge.go:6-9 write/read/hot 이중 등록 해소+등록 1회 가드
**Steps:** 1 실패 테스트 → 2 FAIL → 3 이관·단일화 → 4 PASS
**Notes:** usageOrder 불변 — usage_registry_test·usage_bridge_test 기존 통과 유지.

### T8 dashboard relation·stale 사본 · Complexity 3 · Est. context 22k
**Owns:** lib/dashboard/components/graph/data.go, lib/dashboard/components/graph/tmpl.go, lib/dashboard/assets/graph.svg.js, lib/dashboard/assets/i18n.json, lib/ops/web/graph.svg.js, lib/ops/web/i18n.json, lib/ops/web/i18n_test.go, lib/dashboard/components/graph/graph_relations_test.go
**Components:** 2 **LOC owned:** 70 **Tests:** fast **Kind:** mechanical **Model:** haiku
**Est. time:** 2 min
**Consumes:** (기존 store.RelationVocabulary — plan 내 Produces 아님)
**Produces:** (없음 — 파생화·삭제)
**Review Focus:** `test_graph_relations_derived` — data.go:83-88 graphRelations가 store.RelationVocabulary 순회·`test_no_stale_asset_copies` — ops/web 잔존 사본 부재
**Test code (verbatim):** ```go func TestGraphRelationsDerived(t *testing.T) { for _, r := range store.RelationVocabulary() { if !graphRelationKnown(r) { t.Fatalf("missing relation %q", r) } } } ```
**Steps:** 1 실패 테스트 → 2 FAIL → 3 유래화+사본 삭제 → 4 PASS
**Notes:** ops/web 사본은 go:embed 미참조 stale — 삭제.

### T9 i18n usage·doclint 가드 · Complexity 4 · Est. context 28k
**Owns:** lib/i18n/i18n.go, lib/i18n/usage_i18n_test.go, lib/knowledge/state_cmd.go, internal/doclint/skill_scan_test.go
**Components:** 3 **LOC owned:** 90 **Tests:** fast **Model:** sonnet
**Est. time:** 2.5 min
**Produces:** (usage.state 키 추가 — cross 소비 없음)
**Review Focus:** `test_usage_keys_cover_order` — usageOrder 전체에 usage.<cmd> 키가 en·ko 모두 존재(미커버 실패)·`test_state_usage_i18n` — state_cmd.go:26이 i18n 참조·`test_doclint_scans_skill` — SKILL.md 커맨드 표·source 어휘를 등록표 파생 대조로 스캔
**Steps:** 1 실패 테스트 → 2 FAIL → 3 키 추가+가드 → 4 PASS
**Notes:** SKILL.md 본문 갱신은 T12 — 여기는 가드만. doctor Fix 문자열은 display-label로 doclint 플래그 검증에 흡수.

## 섹션 3 — 기능(스펙)

**Probe entry:** run=go run ./cmd/flint read --related 1 --limit 1

### T10 A1 source 확장·MCP 전달·어휘 재사용 · Complexity 5 · Est. context 40k
**Owns:** lib/knowledge/write.go, lib/store/thresholds.go, lib/mcp/tools.go, lib/mcp/tools_test.go, lib/knowledge/vault_digest_test.go, lib/knowledge/source_vocab_test.go, lib/knowledge/pipeline.go, lib/knowledge/pipeline_test.go, docs/adapters/
**Components:** 3 **LOC owned:** 120 **Tests:** fast **Model:** sonnet
**Est. time:** 4 min
**Consumes:** knowledge.SourceVocabulary() -> []string (T2) · knowledge.ClaimVocabulary() -> []string (T3) · knowledge.OriginVocabulary() -> []string (T2)
**Produces:** source 어휘에 "vault_digest" 포함 · thresholds 키 "vault_digest_confidence"(기본 0.6) 등록(빈도 상한 키는 빌드 중 룰링으로 제거) · mcp write payload source 전달 허용 — 스펙 4. 스키마·임계값 비용: 스키마 변경 0·등록 키 1종이 전부
e.g. knowledge.SourceVocabulary() 반환에 "vault_digest" 포함
e.g. tuning get vault_digest_confidence -> 0.6
e.g. payload {"source":"vault_digest"} write -> pending 행, {"source":"nonsense"} -> exit 3
**Review Focus:** `test_mcp_source_passthrough` — payload source 등록표 검증·미지정 시 "mcp" 유지·`test_vault_digest_pending` — conf<0.8 pending·`test_unknown_source_rejected` — exit 3·`test_mcp_vocab_reuse` — tools.go:74,86,116,287이 knowledge·store 어휘 재사용
**Steps:** 1 실패 테스트 → 2 FAIL → 3 등록+전달 → 4 PASS
**Notes:** A3 빈도 상한은 키 등록만(회로는 T12). write.go는 T2 커밋 후 순차.

### T11 B2 related active 필터 · Complexity 3 · Est. context 20k
**Owns:** lib/query/read.go, lib/query/related_active_test.go
**Components:** 1 **LOC owned:** 40 **Tests:** fast **Kind:** mechanical **Model:** haiku
**Est. time:** 1.5 min
**Consumes:** (없음 — 기존 BuildRelatedRead 변경)
**Produces:** (없음 — 동작 변경)
**Review Focus:** `test_related_excludes_pending` — from·to 어느 쪽이든 pending이면 제외·`test_related_active_shown` — active 링크 표시·`test_view_unchanged` — views.sql 수정 부재
**Test code (verbatim):** ```go func TestRelatedExcludesPending(t *testing.T) { rows, err := query.BuildRelatedRead(FakeRowsWithPendingLink()) if err != nil { t.Fatal(err) } for _, r := range rows { if r.Status != "active" { t.Fatalf("pending leaked: %v", r) } } } ```
**Steps:** 1 실패 테스트 → 2 FAIL → 3 양측 조인 status='active' 필터 → 4 PASS
**Notes:** 뷰는 pending 포함 — 쿼리 필터로 해소(스키마 변경 0).

### T12 A2·B1 계약 문서 · Complexity 4 · Est. context 26k
**Owns:** flint-plugin/skills/flint/SKILL.md, flint-plugin/commands/flint.md, docs/contracts/cli.md
**Components:** 3 **LOC owned:** 90 **Tests:** fast **Model:** sonnet
**Est. time:** 3 min
**Consumes:** (T10 어휘 — docsync 테스트가 코드 실행 → 간선)
**Produces:** (없음 — 문서)
**Review Focus:** `docsync` 통과·SKILL digest 절차: 원본 읽기→claim 분해(한 write=한 claim)→요약만 적립(원문 복사 금지)→source=vault_digest·source_path 기재→echo 이웃 relations 동시 첨부(제안 vs 확정 구분)→approve 지연 확정 — 스펙 3. 설계 B — links 계약 확장 (echo→relations)의 B1 계약화·cli.md 어휘 표 갱신·correction_filter.sh는 shell이라 등록표 접근 불가 명시
**Steps:** 1 문서 작성 → 2 docsync FAIL 확인 → 3 정합 → 4 PASS
**Notes:** 문서는 한국어·영상 인용 금지 — 중성 서술만.

### T13 B3 계측 · Complexity 4 · Est. context 30k
**Owns:** lib/db/usage.go, lib/db/rollup.go, lib/db/snapshot.go, lib/db/db_metering_test.go, lib/ops/diagnosis_test.go
**Components:** 3 **LOC owned:** 110 **Tests:** fast **Model:** sonnet
**Est. time:** 3 min
**Consumes:** (T10 어휘 — 카운터 키가 source 등록표 파생)
**Produces:** db.MeteringKinds() -> []string 확장
e.g. db.MeteringKinds() 반환에 "echo_link"·"vault_digest_write"·"vault_digest_approve" 포함
**Review Focus:** `test_new_kinds_exposed` — 신규 kind가 diagnosis 순회에 노출(MEDIUM-3 해소)·`test_prune_keys_const` — rollup·snapshot·usage 키가 등록표 상수 참조(침묵 폴백 제거)·`test_rollup_numerator_denominator` — 분자·분모만(파생 비율 금지)
**Steps:** 1 실패 테스트 → 2 FAIL → 3 kind 등록+키 상수화 → 4 PASS
**Notes:** D1(echo→links)·D2(digest 적립·승격·거부) daily 플랫 키 — emit은 기존 카운터 회로 편승.

### T14 문서 동반 · Complexity 3 · Est. context 24k
**Owns:** docs/TUNING.md, docs/PLAN.md, docs/RUNBOOK.md, docs/plans/2026-11-21-flint-release-scope.md, docs/HISTORY.md, docs/METRICS.md, docs/plans/README.md, docs/plans/2026-12-02-flint-v1470-digest-links.md, docs/plans/2026-12-02-flint-v1470-digest-links.spec.md
**Components:** 5 **LOC owned:** 90 **Tests:** fast **Kind:** mechanical **Model:** haiku
**Est. time:** 2 min
**Consumes:** (T10·T12·T13 산출 기술 — docsync 실행 → 간선)
**Produces:** (없음 — 문서)
**Review Focus:** TUNING §2 신규 키 2종·HISTORY v1.47.0 엔트리·PLAN §6 갱신·scope §1·§5 편성+v1.38.0 상태 정정·METRICS D1·D2 병기 — 스펙 8. 문서 동반 갱신의 전 항목이 이 태스크다.
**Steps:** 1 문서 갱신 → 2 docs-sync 실행 → 3 FAIL 시 정합 → 4 PASS
**Notes:** docs/plans/2026-12-01-*(v1.46.0) 수정 금지. 실DB 수치·개인 튜닝값 인용 금지.

## Review Focus

- 도메인: 어휘 드리프트(가드)·침묵 실패(미지 키 거부)·뷰 불변·PAM 왕복·MCP argv(wire.Lookup). 프로브는 Probe entry 참조.

## Self-review

- 커버리지: 스펙 A→T10·T12·T14·B→T11~T13·검수→T1~T9. Ruling: critical path 수용·수리분 웨이브 0.
