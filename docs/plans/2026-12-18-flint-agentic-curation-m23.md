# flint agentic-curation M2·M3 — pending 인간 표면 폐기·provenance·선호 룰·ADR (2026-12-18)

상태: active

**Spec:** docs/plans/2026-12-18-flint-agentic-curation.md (§5 D3·D5·D7·D8, §10 M2·M3, §11 결정)
**Goal:** pending을 인간 표면에서 전면 제거(기계 경로 잔존)·회상 랭킹 열위·승격 provenance 근거·선호 자동 승격 제외·ADR-0013/0015 속성화 개정.
**Architecture:** lib/knowledge(hot 렌더·approve 계약·brief) · lib/query(랭킹) · lib/ops(nudge) · docs(ADR·계약).
**Tech stack:** Go, pgx wire.Store, Doltgres 호환 SQL — LLM 0개(T0) 불변.
**Detail:** contracts
**Target-min:** 20

Ruling: 스택 브랜치 — M1(미머지) 위에 적층, M1 머지 후 별도 PR로 분리. e2e 수리 커밋은 M1 브랜치에만 해당(파일 무겹침).
Ruling: pending 상태 기계는 내부 유지(속성 띠 전환의 코드적 실현은 회상 랭킹·표면 제거로 충분 — 상태 컬럼 폐지 안 함).

## Global constraints

- 코드 주석 금지. 테스트·픽스처 합성만. 임계값은 thresholds.go+meta만.
- views.sql 불변 — 모든 필터·랭킹은 쿼리 측.
- 무효화는 maintain 경로만. approve의 claim 재분류 계약(v1.49) 준수.
- 빠른 테스트: `go test ./lib/... -count=1`. 푸시 전 `make ci` 전량 로컬 패리티(학습: sl 러너는 e2e 미커버).
- 커밋: 숨은 체크포인트. Owns는 리터럴 경로로.

```mermaid
flowchart LR
  H["hot 헤드라인"] -->|"pending 세그먼트 제거"| J["기계 경로 --json"]
  P["pending TUI"] -->|"폐기"| Q["기본 --json"]
  N["nudge·스킬 안내"] -->|"제거"| R["Tier 1 전용 재작성"]
  K["recall 랭킹"] -->|"pending 열위"| M["mrr 베이스라인"]
  A["approve"] -->|"basis 근거·선호 제외"| S["provenance"]
  W["shadow-promote"] -->|"선호 제외"| S
  B["brief 노출"] -->|"검수 통과 속성"| D["ADR-0013·0015"]
```

## File structure

- lib/knowledge/hot.go — 헤드라인 pending 세그먼트·최고령 제거, --json에 pending 정보 잔존
- lib/knowledge/pending 소유 파일(grep pendingCmd) — TUI 폐기·기본 --json
- lib/ops/nudge.go — pending 관련 인간 안내 제거
- lib/query 랭킹 소유 파일(grep rrf·rank) — pending 열위 패널티
- lib/knowledge/approve.go — basis 근거 필드·--ids 벌크 선호 제외
- shadow-promote 소유 파일(grep shadow) — would-promote 선호 제외
- lib/knowledge/brief.go — 노출 기준 claim 존재 조건 병합
- docs/adr/0013·0015 — 속성화 개정·뷰 문언 정합
- docs/contracts/cli.md·hooks.md·스킬 소스(grep "검수")·docs/plans/README.md

```mermaid
flowchart LR
  T1[hot 표면 제거]
  T2[pending TUI 폐기]
  T3[nudge·스킬]
  T4[랭킹 열위]
  T5[approve 계약]
  T6[shadow 선호]
  T7[ADR·brief]
  T8[계약 문서]
  %% taskgraph
  T1 --> T8
  T2 --> T8
  T3 --> T8
  T4 --> T8
  T5 --> T8
  T6 --> T8
  T7 --> T8
```

```mermaid
%% schedule
gantt
  title Predicted schedule (mm:ss)
  dateFormat X
  axisFormat %M:%S
  section lane 1
  T4 랭킹 pending 열위 :t4, 0, 164s
  T8 계약 문서 갱신 :t8, 164, 93s
  section lane 2
  T1 hot 인간 표면 제거 :t1, 0, 125s
  section lane 3
  T2 pending TUI 폐기 :t2, 0, 124s
  section lane 4
  T7 ADR·brief 속성화 :t7, 0, 123s
  section lane 5
  T3 nudge·스킬 안내 제거 :t3, 0, 120s
  section lane 6
  T5 approve 계약 확장 :t5, 0, 101s
  section lane 7
  T6 shadow 선호 제외 :t6, 0, 96s
```

critical path: T4 → T8 (4.3 min) · peak width 7 · predicted build 4.3 min · predicted total ≈ 7.8 min (target ✓)

## lib/knowledge — T1 hot 인간 표면 제거

앱 유형 CLI. 범주: protocol(헤드라인·골든)·encoding(json).

### T1 hot 인간 표면 제거 · Complexity 3 (O-1) · Est. context 26k
**Owns:** lib/knowledge/hot.go, lib/knowledge/hot_test.go, lib/cli/hot.go, lib/cli/hot_versions_test.go
**Components:** 2
**LOC owned:** 90
**Tests:** fast
**Model:** sonnet
**Est. time:** 3 min (2 components, 90 LOC, fast tests)
**Produces:** HotHeadline(profile string, active int, recent int, topics []string, conflictPairs int) string — pending·oldestPendingDays 파라미터 제거
e.g. HotHeadline("normal", 5, 3, nil, 2) -> "[flint] active 5 · conflict 2 · recent decisions 3 — expand: flint hot --full"
e.g. HotHeadline("minimal", 5, 3, nil, 0) -> "[flint] active 5"
e.g. HotHeadline("normal", 5, 3, nil, 0) -> "[flint] active 5 · recent decisions 3 — expand: flint hot --full"
**Consumes:** 기존 hotSuffixedLines·CountConflictPairs(--json 출력에 pending 카운트·최고령일 필드로 잔존 — 기계 경로 유지)
**Review Focus:** 헤드라인 문자열에 pending·oldest 토큰 잔여 없음(전수). --json 모드가 pending 정보를 여전히 반환(회귀로 고정). 골든 전면 갱신. cli seam 호출부 정합.
**Test code (verbatim):**
```go
func TestHotHeadlineNoPendingSurface(t *testing.T) // pending 5·oldest 9 입력 상황에서도 헤드라인에 "pending"·"+9d" 부문자열 없음
func TestHotMinimalActiveOnly(t *testing.T) // minimal "active 5" 종결
func TestHotJsonKeepsPendingFields(t *testing.T) // --json이 pending 카운트·최고령일 필드 반환
```
**Steps:** 1 실패 테스트, 2 FAIL, 3 구현, 4 PASS
**Probe entry:** call=lib/knowledge.HotHeadline

## lib/knowledge — T2 pending TUI 폐기

앱 유형 CLI. 범주: protocol(커맨드 표면)·state(기존 TUI 의존).

### T2 pending TUI 폐기 · Complexity 3 (O-1) · Est. context 26k
**Owns:** lib/knowledge/pending.go, lib/knowledge/pending_test.go, lib/cli/pending.go, lib/cli/usage_bridge_test.go
**Components:** 2
**LOC owned:** 80
**Tests:** fast
**Model:** sonnet
**Est. time:** 3 min (2 components, 80 LOC, fast tests)
**Produces:** flint pending 기본 출력 = --json 동일(기계 가독 JSONL). TUI 화면 제거. --shadow-promote 등 플래그는 불변.
**Consumes:** 기존 pending JSON 출력 경로
**Review Focus:** usage 순서·브리지 가드(TestRegisteredMatchesUsage) 정합·MCP flint_pending 불변 확인·cli.md 서술(T8와 분리 — 코드만).
**Test code (verbatim):**
```go
func TestPendingDefaultsToJson(t *testing.T) // 플래그 없이 실행 → JSON 라인 출력·TUI 진입 없음
func TestPendingShadowPromoteUnchanged(t *testing.T) // --shadow-promote 회로 불변
```
**Steps:** 1 실패 테스트, 2 FAIL, 3 구현, 4 PASS
**Probe entry:** run=go test ./lib/knowledge/ -run TestPending -count=1

## lib/ops — T3 nudge·스킬 인간 안내 제거

앱 유형 CLI·문서. 범주: protocol(훅 계약)·file.

### T3 nudge·스킬 안내 제거 · Complexity 2 (O-1) · Est. context 22k
**Owns:** lib/ops/nudge.go, lib/ops/nudge_test.go, docs/contracts/hooks.md
**Components:** 2
**LOC owned:** 50
**Tests:** fast
**Model:** sonnet
**Est. time:** 2.5 min (2 components, 50 LOC, fast tests)
**Produces:** nudge의 pending 검수 독려 문구 제거(선호 충돌 등 다른 nudge 회로 불변). hooks.md에서 pending 인간 안내 계약 행 삭제. 저장소 내 스킬 소스의 "검수" 안내 문구는 발견 시 목록화만(편집은 T8).
**Consumes:** 기존 nudge 마커 회로
**Review Focus:** nudge 제거가 다른 마커(대기·충돌) 회로에 무파장. 문서 변경분만.
**Test code (verbatim):**
```go
func TestNudgeNoPendingExhortation(t *testing.T) // pending 마커 상태에서도 검수 독려 문구 미발화
func TestNudgeOtherMarkersUnchanged(t *testing.T) // 비-pending 마커 회로 골든 불변
```
**Steps:** 1 실패 테스트, 2 FAIL, 3 구현, 4 PASS
**Probe entry:** run=go test ./lib/ops/ -run TestNudge -count=1

## lib/query — T4 회상 랭킹 pending 열위

앱 유형 라이브러리. 범주: numeric(랭킹)·state.

### T4 랭킹 pending 열위 · Complexity 4 (O-1) · Est. context 30k
**Owns:** lib/query/rank.go, lib/query/recall_ground_test.go, lib/query/recall_metrics_test.go
**Components:** 2
**LOC owned:** 110
**Tests:** slow
**Model:** sonnet
**Est. time:** 4 min (2 components, 110 LOC, slow 실DB)
**Produces:** rankPendingPenalty(rows) — status=pending 행에 랭킹 페널티(동일 쿼리에서 활성 우선, 문서화된 상수). 뷰 불변·쿼리 측만.
**Consumes:** 기존 rrf 스코어 경로(grep rrf·suggest 재사용)
**Review Focus:** mrr 베이스라인 갱신(pending 행 포함 코퍼스에서 pending이 활성 아래로)·bytes-cap(2048) 불변·역전 없음(활성 간 순서 무교란).
**Test code (verbatim):**
```go
func TestRecallRanksActiveAbovePending(t *testing.T) // 동일 어휘 active·pending 혼합에서 전 active 우선
func TestRecallActiveOrderUnchanged(t *testing.T) // 활성 간 상대 순서 기존과 동일
```
**Steps:** 1 실패 테스트, 2 FAIL, 3 구현, 4 PASS
**Probe entry:** run=go test ./lib/query/ -run TestRecall -count=1

## lib/knowledge — T5 approve provenance·선호 제외

앱 유형 CLI. 범주: protocol(커밋 계약)·state.

### T5 approve 계약 확장 · Complexity 3 (O-1) · Est. context 26k
**Owns:** lib/knowledge/approve.go, lib/knowledge/approve_test.go
**Components:** 1
**LOC owned:** 90
**Tests:** fast
**Model:** sonnet
**Est. time:** 3 min (1 component, 90 LOC, fast tests)
**Produces:** approve 커밋 계약 확장 `approve: id=N claim X→Y basis=<한 줄>`(basis 선택 인자 — 미지정 시 기존 형식 유지·하위호환). `--ids` 벌크에서 domain=preference 행 제외(제외 시 무경고 스킵 아님 — 결과 JSON에 skipped_preference 목록).
**Consumes:** 기존 approve 재분류 계약(v1.49 `approve: id=N claim X→Y`)
**Review Focus:** 단건 approve(사람·에이전트 수동)은 preference도 승인 가능(P-E는 '자동' 승격 금지 — 수동 승인은 주인 권한). 벌크만 제외.
**Test code (verbatim):**
```go
func TestApproveBulkSkipsPreference(t *testing.T) // --ids에 domain=preference 포함 → skipped_preference 보고·미승격
func TestApproveSinglePreferenceAllowed(t *testing.T) // 단건 승격 허용
func TestApproveBasisInCommitContract(t *testing.T) // basis 지정 시 커밋 메시지에 반영
```
**Steps:** 1 실패 테스트, 2 FAIL, 3 구현, 4 PASS
**Probe entry:** run=go test ./lib/knowledge/ -run TestApprove -count=1

## lib/knowledge — T6 shadow-promote 선호 제외

앱 유형 CLI. 범주: state.

### T6 shadow 선호 제외 · Complexity 2 (O-1) · Est. context 20k
**Owns:** lib/knowledge/shadow.go, lib/knowledge/shadow_test.go
**Components:** 1
**LOC owned:** 50
**Tests:** fast
**Model:** sonnet
**Est. time:** 2 min (1 component, 50 LOC, fast tests)
**Produces:** would-promote 세트 산출 시 domain=preference 제외 — 관측 보고에 excluded_preference 카운트 추가.
**Consumes:** 기존 3일 경계 verdictFor 재사용(v1.50)
**Review Focus:** 관측 전용(실제 승격 안 함) 계약 불변.
**Test code (verbatim):**
```go
func TestShadowPromoteExcludesPreference(t *testing.T) // 3일 경계 도달 preference 행 → would-promite 미포함·excluded 카운트
```
**Steps:** 1 실패 테스트, 2 FAIL, 3 구현, 4 PASS
**Probe entry:** run=go test ./lib/knowledge/ -run TestShadow -count=1

## docs·brief — T7 ADR 개정·brief 속성 게이트

앱 유형 문서·라이브러리. 범주: file·protocol.

### T7 ADR·brief 속성화 · Complexity 3 (O-1) · Est. context 28k
**Owns:** docs/adr/0013-trust-boundaries.md, docs/adr/0015-bridge-surface.md, lib/knowledge/brief.go, lib/knowledge/brief_test.go
**Components:** 2
**LOC owned:** 70
**Tests:** fast
**Model:** sonnet
**Est. time:** 3 min (2 components, 70 LOC, fast tests)
**Produces:** ADR-0013 신뢰 경계 행 개정(속성 기반 노출) → ADR-0015 노출 기준을 "검수 통과(claim 존재+활성)" 속성으로 재명세·active_knowledge 뷰 문언-구현 괴리 정합(문언을 구현에 맞춤: invalid_at 필터=활성, pending 배제는 brief 쿼리 조건으로 명세). brief.go 조회 조건에 claim 비공백 병합(v20 백필로 기존 행 전부 claim 보유 — 출력 무변 회귀로 증명).
**Consumes:** 기존 RunBrief Status=active 하드코딩
**Review Focus:** brief 출력 바이트 무변(회귀 골든)·ADR 절차 순서(0013 선행)·pending 회수 경로(브리지 인박스→approve) 생존 명세 포함.
**Test code (verbatim):**
```go
func TestBriefOutputUnchangedWithClaimGate(t *testing.T) // 기존 골든과 바이트 동일
func TestBriefExcludesUnclassified(t *testing.T) // claim 공백 활성 행(합성) 미노출
```
**Steps:** 1 실패 테스트, 2 FAIL, 3 구현, 4 PASS
**Probe entry:** run=go test ./lib/knowledge/ -run TestBrief -count=1

## docs — T8 계약 문서 갱신

앱 유형 문서. 범주: file.

### T8 계약 문서 갱신 · Kind: mechanical · Complexity 2 (O-1) · Est. context 24k
**Kind:** mechanical
**Owns:** docs/contracts/cli.md, docs/contracts/hooks.md, docs/TUNING.md, docs/METRICS.md, docs/plans/README.md
**Components:** 1
**LOC owned:** 60
**Tests:** fast
**Model:** haiku
**Est. time:** 2.5 min (1 component, 60 LOC, doclint)
**Produces:** cli.md — pending 기본 --json·TUI 폐기·approve basis·skipped_preference·hot 헤드라인 신서식. hooks.md — T3 반영. TUNING — 신규 키 없음 확인행. METRICS — excluded_preference·shadow 변경분. 플랜 색인 등록. 스킬 소스의 인간 검수 문구 발견 시 제거(T3 목록 기반).
**Consumes:** T1~T7 확정 동작
**Review Focus:** doclint 통과·기존 서술과 중복 없음·변경분만.
**Test code (verbatim):**
```go
// doclint 게이트 통과 — 표면 계약 행이 코드와 정합
```
**Steps:** 1 갱신, 2 doclint, 3 수선, 4 PASS
**Probe entry:** run=make ci 문서 잡

## Review Focus (전체)

| 패키지 | 유형 | 범주 | 위험 |
|---|---|---|---|
| lib/knowledge | CLI | protocol·state | 골든 파손·approve 하위호환·brief 바이트 무변 |
| lib/ops | CLI | protocol | nudge 무파장 |
| lib/query | 라이브러리 | numeric | mrr 역전·bytes-cap 초과 |
| docs | 문서 | file | doclint·ADR 절차 순서 |

## Self-review

1. 커버리지: D3→T1·T2·T3·T4, D5→T5, D7→T5·T6, D8→T7. M4(digest·GSM)는 스코프 밖(기획안 참조).
2. 플레이스홀더 없음. 3. Consumes/Produces 정합. 4. 에지는 T8 문서 의존 7본뿐·공유 파일 없음. 5. 측정 필드 전부 기재. 6. Probe entry 기재. 7. 약 11k chars·밴드 내.
