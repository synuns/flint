# flint agentic-curation M1 — 쓰기 게이트·dup 상태 수반·hot 가시성 (2026-12-18)

상태: active

**Spec:** docs/plans/2026-12-18-flint-agentic-curation.md (§5 D1·D2·D4, §10 M1)
**Goal:** Tier 0 잔여 3종 — 쓰기 길이 하한 exit 3 게이트, 무효 행 해시의 재적립 흡수 수리, hot 헤드라인 가시성(최고령 pending 일수·충돌 후보 수).
**Architecture:** lib/store(임계 등록) → lib/knowledge(쓰기 게이트·hot 렌더) → lib/db(해시 조회·무효화 SQL·게이트) → lib/ops(충돌 후보 계수) → docs(계약 갱신).
**Tech stack:** Go, pgx wire.Store, Doltgres 호환 SQL.
**Detail:** contracts
**Target-min:** 11

Ruling: D2 처방은 "무효화 시 content_hash NULL 해제 + 조회 활성 필터" — Spec 이 자동 supersede가 아니도록 리뷰에서 확정된 방향이며, partial unique index(빌드 리스크) 대신 기존 NULLS FIRST 유니크 제약과 호환되는 최소 처방. 틀리면 재적립 부활 회귀가 포획.
Ruling: M1 스코프 = D1+D2+D4. D3·D5~D8은 후속 마일스톤(Spec §10)으로 이월 — PR 단위 응집.
Ruling: accept spec coverage gap - Spec은 M1~M4 다중 마일스톤 기획안이라 §1·2·4·6~9·11·D3·D5~D8은 본 계획 대상 외(각 마일스톤 계획이 커버) - 커버 누락 오판 시 다음 마일스톤 계획에서 정정.

## Global constraints

- 코드 주석 금지(전면 폐지 정책). 테스트·픽스처는 합성 데이터만.
- 임계값은 lib/store/thresholds.go 코드 기본값 + meta 오버라이드만(신규 CLI 플래그 금지).
- 무효화는 maintain 경로만 — content_hash NULL 해제도 그 상태 전이 UPDATE 안에서 수행.
- 스키마 변경은 다음 버전 게이트(vN 연속성 가드)로만 — 직접 DDL·기존 게이트 수정 금지.
- 빠른 테스트: `go test ./lib/... -count=1`(패키지 한정). 최종: `make ci`.
- 커밋: 숨은 체크포인트(autocommit off 기본).
- 배경·철학·계약 원문은 Spec §0·§3·§5 참조(중복 기술 금지).

```mermaid
flowchart LR
  W[write stdin JSON] --> G["길이 하한 게이트 exit 3"]
  G --> H["content_hash 산출"]
  H --> D["dup 조회 활성 필터"]
  D --> K[knowledge 적립]
  M["maintain supersede·expire"] --> N["content_hash NULL 해제"]
  C["dup 그룹·ClassifyConflict"] --> P["충돌 후보 계수"]
  P --> HH[hot 헤드라인]
```

## File structure

- lib/store/thresholds.go — write_min_topic_runes·write_min_summary_runes 등록 2행 + 항목 수 가드 갱신
- lib/knowledge/write.go — 길이 하한 검증(스테이징 이전·배치 전체 판정)
- lib/db/repo.go — DupRowByHash 활성 필터
- lib/db/admin.go — 다음 스키마 게이트: 기존 무효 행 content_hash NULL 백필
- lib/db/무효화 SQL(supersede·invalidate·expire-pending 소유 파일) — 상태 전이 시 content_hash NULL
- lib/ops/maintain_dup.go — CountConflictPairs
- lib/knowledge/hot.go — HotHeadline 서식 확장·RunHot 배선
- lib/cli hot 핸들러 — 계수 주입 배선
- docs/contracts/cli.md·docs/TUNING.md·docs/METRICS.md — 계약·등록 문서 갱신

```mermaid
flowchart LR
  T1[쓰기 게이트]
  T2[dup 상태 수반]
  T3[hot 가시성]
  T4[계약 문서]
  %% taskgraph
  T1 --> T4
  T2 --> T4
  T3 --> T4
```

```mermaid
%% schedule
gantt
  title Predicted schedule (mm:ss)
  dateFormat X
  axisFormat %M:%S
  section lane 1
  T2 dup 상태 수반 수리 :t2, 0, 166s
  T4 계약 문서 갱신 :t4, 166, 92s
  section lane 2
  T3 hot 가시성 :t3, 0, 152s
  section lane 3
  T1 쓰기 길이 하한 게이트 :t1, 0, 125s
```

critical path: T2 → T4 (4.3 min) · peak width 3 · predicted build 4.3 min · predicted total ≈ 7.8 min (target ✓)

## lib/knowledge·lib/store — T1 쓰기 길이 하한 게이트

앱 유형 CLI·라이브러리. 범주: encoding(rune 대 byte)·protocol(exit 3 필드 모양)·state(배치 원자성).

### T1 쓰기 길이 하한 게이트 · Complexity 3 (O-1) · Est. context 24k
**Owns:** lib/store/thresholds.go, lib/knowledge/write.go, lib/knowledge/write_gate_test.go
**Components:** 2
**LOC owned:** 90
**Tests:** fast
**Model:** sonnet
**Est. time:** 3 min (2 components, 90 LOC, fast tests)
**Produces:** writeFloorsGate(topic string, summary string, th store.Thresholds) *wire.TermError — 위반 시 exit 3·`{"error":"schema","field":"topic"|"summary"}` 모양(기존 스키마 오류 출력과 동일 경로)
**Consumes:** store.Thresholds 기존 조회 경로(등록행 추가: {"WriteMinTopicRunes","write_min_topic_runes",2,"int",true,false,"write gate min topic runes",""}·{"WriteMinSummaryRunes","write_min_summary_runes",8,"int",true,false,"write gate min summary runes",""} — 구조체 필드순은 기존 행과 정합)
**Review Focus:** rune 계수는 utf8.RuneCountInString("한글"=2). 게이트는 r.seen·해시 산출 이전, 배치(r.batched) 스테이징 이전에 판정해 위반 시 배치 전체 exit 3(부분 스테이징 금지). thresholds 항목 수 가드(등록표 개수 계약) 갱신 포함.
**Test code (verbatim):**
```go
func TestWriteFloorTopicBoundary(t *testing.T) // topic "가나"(2 rune) 통과·"가"(1) exit 3 field topic
func TestWriteFloorSummaryBoundary(t *testing.T) // 8 rune 통과·7 rune exit 3 field summary
func TestWriteFloorCountsRunesNotBytes(t *testing.T) // topic "한글"(2 rune·6 byte) 통과
func TestWriteFloorBatchRejectsWholeBatch(t *testing.T) // 2 payload 중 1 위반 → exit 3·스테이징 0행
func TestWriteFloorMetaOverride(t *testing.T) // meta write_min_summary_runes=50 → 8 rune 요약 거부
```
**Steps:** 1 실패 테스트, 2 run: FAIL, 3 구현, 4 run: PASS
**Probe entry:** call=lib/knowledge.HotHeadline · run=go test ./lib/knowledge/ -run TestWriteFloor -count=1

## lib/db — T2 dup 상태 수반 수리

앱 유형 데이터 계층. 범주: state(무효화 경로 전수)·deep(기존 DB 백필).

### T2 dup 상태 수반 수리 · Complexity 4 (O-1) · Est. context 30k
**Owns:** lib/db/repo.go, lib/db/admin.go, lib/db/dup_hash_test.go, 무효화 SQL 소유 파일(grep으로 특정 — supersede·invalidate·expire-pending이 invalid_at을 기록하는 파일 전부)
**Components:** 2
**LOC owned:** 120
**Tests:** slow
**Model:** sonnet
**Est. time:** 4 min (2 components, 120 LOC, slow 실DB 테스트)
**Produces:** Repo.DupRowByHash 활성 전용 — `SELECT id, topic, status FROM knowledge WHERE content_hash = $1 AND invalid_at IS NULL ORDER BY id DESC LIMIT 1`
**Consumes:** 기존 supersedeGuardedSQL·expire·invalidate 경로(해당 UPDATE에 content_hash = NULL 병합)
**Review Focus:** invalid_at을 기록하는 경로를 grep 전수(빠뜨리면 재적립 INSERT가 유니크 충돌). 다음 스키마 게이트에 `UPDATE knowledge SET content_hash = NULL WHERE invalid_at IS NOT NULL AND content_hash IS NOT NULL` 백필(게이트 멱등·연속성 가드 갱신). 유니크 제약은 존재 유지(NULLS FIRST — NULL 다수 허용).
**Test code (verbatim):**
```go
func TestSupersededHashReingestRevives(t *testing.T) // A 적립→maintain supersede→동일 내용 재적립 → 신규 active 행·dup 응답 아님
func TestExpirePendingClearsHash(t *testing.T) // expire-pending 무효 행 재적립 부활
func TestDupRowByHashIgnoresInvalid(t *testing.T) // 무효+해시 잔존(백필 전 레거시 모방) 조회 미스
func TestGateBackfillsInvalidHashes(t *testing.T) // 기존 DB 무효 행 백필 1회·재실행 멱등
```
**Steps:** 1 실패 테스트, 2 run: FAIL, 3 구현, 4 run: PASS
**Probe entry:** call=lib/db.Repo.DupRowByHash

## lib/ops·lib/knowledge — T3 hot 가시성

앱 유형 CLI. 범주: protocol(헤드라인 계약·골든)·numeric(일수 경계).

### T3 hot 가시성 · Complexity 3 (O-1) · Est. context 26k
**Owns:** lib/ops/maintain_dup.go, lib/knowledge/hot.go, lib/cli/hot 핸들러 파일, lib/ops/maintain_dup_test.go, lib/knowledge/hot_test.go
**Components:** 3
**LOC owned:** 110
**Tests:** fast
**Model:** sonnet
**Est. time:** 3.5 min (3 components, 110 LOC, fast tests)
**Produces:** CountConflictPairs(ctx context.Context, cs ConflictStore, limit int) (int, error) — 기존 IsConflictGroup 순회 재사용
HotHeadline(profile string, active int, pending int, recent int, topics []string, oldestPendingDays int, conflictPairs int) string
e.g. HotHeadline("normal", 5, 2, 3, nil, 5, 2) -> "[flint] active 5 · pending 2 · oldest pending +5d · conflict 2 · recent decisions 3 — expand: flint hot --full"
e.g. HotHeadline("normal", 5, 0, 3, nil, 0, 0) -> "[flint] active 5 · pending 0 · recent decisions 3 — expand: flint hot --full" (0은 미표시 — 기존 골든 불변)
e.g. CountConflictPairs(합성: 동일 topic 2행 충돌 그룹 1 + 비충돌 그룹 1, limit 10) -> (1, nil)
**Consumes:** db.DupGroups·IsConflictGroup(기존)·pending rows valid_at(최고령 일수는 RunHot가 이미 받은 행에서 max 계산)
**Review Focus:** 서피스는 값>0 때만(0 골든 불변). minimal 프로파일은 기존 2세그먼트 유지(예산). 배선은 cli hot 핸들러에서 계수 후 주입(archlint 계층 준수 — knowledge→ops 의존 불가 시 이 경로).
**Test code (verbatim):**
```go
func TestHotHeadlineConflictSuffix(t *testing.T) // conflictPairs 2 → "· conflict 2" 포함·0 미포함
func TestHotHeadlineOldestPendingSuffix(t *testing.T) // 5 → "· oldest pending +5d"·0 미포함
func TestHotMinimalUnchanged(t *testing.T) // minimal 골든 불변
func TestCountConflictPairs(t *testing.T) // 합성 그룹 2 중 충돌 1 → 1
```
**Steps:** 1 실패 테스트, 2 run: FAIL, 3 구현, 4 run: PASS
**Probe entry:** call=lib/ops.CountConflictPairs · call=lib/knowledge.HotHeadline

## docs — T4 계약 문서 갱신

앱 유형 문서. 범주: file(doclint).

### T4 계약 문서 갱신 · Complexity 2 (O-1) · Est. context 20k
**Kind:** mechanical
**Owns:** docs/contracts/cli.md, docs/TUNING.md, docs/METRICS.md, 플랜 색인(doclint가 지시하는 등록 위치)
**Components:** 1
**LOC owned:** 40
**Tests:** fast
**Model:** haiku
**Est. time:** 2 min (1 component, 40 LOC, doclint)
**Produces:** cli.md — 쓰기 게이트(exit 3·field topic|summary·배치 전체 거부)·hot 헤드라인 서식 계약 갱신. TUNING.md — 키 2행(write_min_topic_runes 2·write_min_summary_runes 8). METRICS.md — 핫 라인 계약 변경분만.
**Consumes:** T1·T2·T3의 확정 동작(문서는 산출물을 기술)
**Review Focus:** doclint 통과·기존 서술과 중복되지 않게 변경분만·TUNING 표 기본값은 thresholds.go와 동일 숫자.
**Test code (verbatim):**
```go
// doclint 게이트 통과(make ci의 문서 검사) — 신규 키·서식 행이 등록표와 정합
```
**Steps:** 1 갱신, 2 doclint run, 3 불일치 수선, 4 PASS
**Probe entry:** run=make doclint (존재 시) 또는 make ci 문서 잡

## Review Focus (전체 프로브 계획)

| 패키지 | 유형 | 범주 | 위험 |
|---|---|---|---|
| lib/knowledge | CLI·라이브러리 | encoding·protocol·state | rune/byte 오판·배치 부분 스테이징·골든 파손 |
| lib/db | 데이터 계층 | state·deep | 무효화 경로 누락→유니크 충돌·백필 비멱등 |
| lib/ops | 라이브러리 | protocol | 계수 오류·무한 그룹 스캔 |
| docs | 문서 | file | doclint·등록표 정합 |

## Self-review

1. 커버리지: Spec §5 D1→T1, D2→T2, D4→T3, §10 M1 파동→T4. D3·D5~D8은 스코프 밖(Ruling 참조).
2. 플레이스홀더 없음. 3. Consumes/Produces 정합(교차 소비 없음 — T4만 소비·전부 문서 기술). 4. 에지는 T4의 문서 의존 3본뿐·공유 파일 없음. 5. 전 태스크 측정 필드 기재. 6. 패키지별 Probe entry 기재. 7. 약 12k chars·SIZE 밴드 내.
