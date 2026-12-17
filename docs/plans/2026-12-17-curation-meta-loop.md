# 2026-12-17 무용 지식 큐레이션 메타 루프 — curation meta loop

상태: active

## 설계

### 배경

1차 회기(PR #320 — task-procedure-learning)로 명시 회로·재사용 루프가 닫혔다.
2차 회기는 사용자 아이디어의 구현: **무용 지식 자체를 관찰·분류해, 그 분류를
"지식화 과정을 개선하는 메타 지식"으로 적립**하는 캡처 품질의 폐쇄 루프.

탐색 확정(2026-12-17): 관측 절반은 존재한다 — recall-audit(무회상 행
expire/supersede 권고, lib/ops/maintain_recall.go)·retrospect --recurrence
(재발 verdict, lib/knowledge/retrospect_cmd.go)·METRICS G3/G6(dead·survived).
그러나 **권고·verdict가 영속화되지 않는다**(stdout 1회 + curation 카운터
뿐) — 무용→메타 지식화가 끊기는 지점이 정확히 여기다.

### 루프

```mermaid
flowchart LR
  A["recall-audit 실행"] --> B["무용 행 ꭦ고 (기존)"]
  A --> C["(source×claim) 클러스터 집계"]
  D["retrospect --recurrence"] --> E["recurred verdict 카운터"]
  C --> F{"클러스터 ≥ curation_cluster_min"}
  F -- "최초" --> G["pending 메타 후보 적립<br/>source=curation, payload.proposal"]
  F --> H["검수·approve 승격"]
  H --> I["proposal을 SKILL.md 캡처 계약에 반영<br/>(사람·에이전트 판독, 기계 편집 없음)"]
  I --> J["이후 캡처 품질 개선"]
```

1. `flint maintain --recall-audit` 실행 → 기존 권고에 더해 무용 행의
   (source 태그×claim) 클러스터를 라이브 SQL로 집계해 응답 `clusters` 필드로 출력.
2. 클러스터 행 수 ≥ `curation_cluster_min`(기본 3)이면 pending 메타 후보
   적립 — source=curation·claim=decision·topic "캡처 정책: <source> <claim>"·
   payload{axes, count, evidence(ids 상한 5), proposal(캡처 계약 수정 제안 문장)}.
   lookupHash 멱등(gap·pattern 관례 — 해시 입력 topic+axes+confidence).
3. `flint retrospect --recurrence`의 recurred verdict마다 curation 카운터
   범프(재발 교훈도 무용 클러스터 근거로 합류하는 관측 확보).
4. 검수·승격 시 payload.proposal 문장을 사람/에이전트가 SKILL.md 캡처
   계약에 반영한다 — 제안성 반영, 기계 문서 편집 없음.

### 플랜 정정 (코디네이터 — 2차 대항 평가 실증 반영)

- **source 태그 유도 정정(상)**: hook·mcp·vault_digest는 소스 태그를 부착하지
  않는다(correction·pattern·gap-candidate만 부착 — 실증). write 경로의
  applyDefaults가 세 소스에도 태그를 부착하게 수정(전례 준용) — 귀속은
  v1.52.0 이후 신규 적립분부터 정확, 기존 행은 manual 버킷 잔류(과도 비용,
  계약 문서에 명시). "각 소스가 이미 태그 부착" 전제는 폐기.
- **무용 기준 통일(상)**: 클러스터 SQL의 bad>=1은 audit의
  recall_audit_min_bad(기본 2)와 이중 기준 — 클러스터가 같은 임계를
  파라미터로 사용한다.
- **클러스터 상한(중)**: 전역 스캔에 LIMIT 20(PatternCandidates 관례).
- **적립 트랜잭션(중)**: audit 1회 실행의 다중 클러스터 후보 적립은
  커밋 1회로 배치, 커밋 실패는 stderr 경고(조용한 `_ =` 금지 — dolt
  워킹셋 잔류 사고 패턴 방어).
- **proposal 풍부화(중)**: 고정 템플릿에 증거 토픽 예시를 포함해
  진단이 구체적으로 — "(source,claim,count) 재진술" 수준 거부.
- **T4 e.g. 정정(하)**: status 실제값은 "recall-audit"("ok" 아님).
- **재발 합류 서술 축소(하)**: T5는 관측 카운터 확보만 — 클러스터
  집계와의 결합은 2단계 과제로 강등.

### Ruling

- 판정 기준: recall-audit 원천 SQL 재사용(라이브 집계 — 신규 fate 이력
  테이블 불필요), recurrence는 recurred만 관측. deep 미사용·fate
  시계열·verdictFor 차등 가중·autotune Obs 일반화는 **2단계 관측 과제**.
- 메타 저장: knowledge claim=decision + **source=curation 신설**
  (correction·pattern 전례 준용) — 기본 confidence 0.6·태그 curation.
- 반영은 제안성: payload.proposal 문장(기계 문서 편집 금지 — 문서 게이트·
  오탐 방어).
- 후보 멱등: 해시 입력 topic+axes+confidence 고정(count·evidence 제외 —
  pattern 정정 관례, 지식 축적에 해시 불변).
- `curation_cluster_min=-1` 끔(int-neg 관례).
- source 축은 태그에서 유도(각 소스가 이미 태그 부착 — correction·pattern
  전례), claim은 knowledge.claim 컬럼.

---

## 플랜

**Goal:** 무용 지식 클러스터 관측→curation 메타 후보 적립→검수로 이어지는 캡처 품질 폐쇄 루프
**Architecture:** 기존 이음새 확장 — thresholds 2키·db 클러스터 집계·write source=curation·maintain_recall 응답 확장·recurrence 카운터
**Tech stack:** Go, Postgres SQL, wire seams·선택적 인터페이스 관례
**Spec path:** 본 파일 설계 절
**Detail:** tests
**Target-min:** 6

**Global constraints:**
- 테스트 `go test ./...`. slow 실DB는 `internal/testengine.Scratch(t)` 하네스, 합성 데모만.
- 코드 주석 금지. 임계값은 thresholds.go 기본값+meta 오버라이드만.
- 응답 확장은 필드 추가만(기존 소비자 후방호환). SQL 매개변수화만.
- proposal 문장은 JSON 이스케이프 처리·합성 데모 예시만(개인 데이터 금지).

### 파일 구조

- `lib/store/thresholds.go` — 임계값 2종
- `lib/db/curation.go` — 무용 클러스터 집계
- `lib/knowledge/write.go` — source=curation·LandCurationCandidate
- `lib/ops/maintain_recall.go` — clusters 필드·적립 트리거
- `lib/knowledge/retrospect_cmd.go` — recurred 카운터 범프
- 문서 4종(SKILL.md·contracts/cli.md·TUNING.md·METRICS.md)

```mermaid
flowchart LR
  T1["thresholds"]
  T2["db 클러스터"]
  T3["write curation"]
  T4["maintain 확장"]
  T5["recurrence 범프"]
  T6["통합 slow"]
  T7["문서"]
  %% taskgraph
  T2 --> T6
  T3 --> T6
  T4 --> T6
  T5 --> T6
```

```mermaid
%% schedule
gantt
  title Predicted schedule (mm:ss)
  dateFormat X
  axisFormat %M:%S
  section lane 1
  T1 임계값 2종 :t1, 0, 102s
  T6 통합 루프 :t6, 102, 102s
  section lane 2
  T2 db 무용 클러스터 집계 :t2, 0, 102s
  T12 계약 갱신 편입 :t12, 102, 102s
  section lane 3
  T3 write source=curation :t3, 0, 102s
  T13 readonly 경화 편입 :t13, 102, 102s
  section lane 4
  T4 maintain_recall 확장 :t4, 0, 102s
  section lane 5
  T5 recurrence 카운터 범프 :t5, 0, 102s
  section lane 6
  T7 문서 4종 :t7, 0, 102s
  section lane 7
  T8 계량 종류 등록 :t8, 0, 102s
  section lane 8
  T9 게이트 파생 파일 편입 :t9, 0, 102s
  section lane 9
  T10 파생 문서·계약 갱신 편입 :t10, 0, 102s
  section lane 10
  T11 수리 라운드 편입 :t11, 0, 102s
```

critical path: T2 → T6 (3.4 min) · peak width 10 · predicted build 3.4 min · predicted total ≈ 6.9 min (target ✗ 6.0)

### T1 임계값 2종 · Complexity 1 (O-1) · Est. context 20k

**Owns:** lib/store/thresholds.go, lib/store/thresholds_test.go
**Components:** 1 · **LOC owned:** 20 · **Tests:** fast · **Kind:** mechanical · **Model:** haiku
**Est. time:** 1.5 min
**Produces:** Thresholds.CurationClusterMin int(curation_cluster_min=3, int-neg) · Thresholds.CurationConfidence float64(curation_confidence=0.6, ratio) — 인접 키 관례 배치
**Review Focus:** `TestCurationThresholds`: 기본값 3·0.6, meta 키 2종 존재·int-neg -1 허용
**Test code (verbatim):**
```go
func TestCurationThresholds(t *testing.T) {
	th := DefaultThresholds()
	if th.CurationClusterMin != 3 || th.CurationConfidence != 0.6 {
		t.Fatalf("기본값 불일치: %+v", th)
	}
}
```
**Steps:** 1 실패 테스트, 2 FAIL, 3 등록, 4 PASS
**Probe entry:** call=DefaultThresholds

### T2 db 무용 클러스터 집계 · Complexity 3 (O-1) · Est. context 30k

**Owns:** lib/db/curation.go, lib/db/curation_test.go
**Components:** 1 · **LOC owned:** 70 · **Tests:** slow
**Model:** sonnet · **Est. time:** 2.5 min
**Produces:** type CurationCluster struct{ Source string; Claim string; Count int; BadRecall int; Evidence []int } · (*Repo).CurationClusters(ctx context.Context, minCount int) ([]CurationCluster, error)
**e.g.** CurationClusters(ctx, 3) -> [{Source:"hook", Claim:"event", Count:4, BadRecall:4, Evidence:[31,33,35,37]}]
**Notes:** 집계 원천은 recall-audit의 무용 판정 SQL(lib/ops/maintain_recall.go recallAuditBadSQL 계열)을 참조해 재구성 — 같은 topic의 무효/superseded 형제 중 recall_events가 있는 행 기준, 자기 회상 0인 행을 무용으로 간주. 축: 태그에서 source 유도(코알리싱 없으면 "manual" 취급)·knowledge.claim. Evidence는 id 오름차순 상한 5. 매개변수화만.
**Review Focus:** `TestCurationClusters`: 합성 데모로 hook×event 4행·manual×decision 1행 시드 → min 3에서前者만 반환, 회상 있는 행 제외, 3건 상한·오름차순
**Steps:** 1 Scratch 실패 테스트, 2 FAIL, 3 구현, 4 PASS
**Probe entry:** call=CurationClusters

### T3 write source=curation · Complexity 4 (O-1) · Est. context 34k

**Owns:** lib/knowledge/write.go, lib/knowledge/write_curation_test.go
**Components:** 1 · **LOC owned:** 90 · **Tests:** fast
**Model:** sonnet · **Est. time:** 3 min
**Consumes:** Thresholds.CurationConfidence (T1)
**Produces:** sourceRegistry "curation" 등록(기본 confidence=CurationConfidence·태그 "curation") · LandCurationCandidate(ctx context.Context, st wire.Store, rec map[string]any) (int, error)
**e.g.** LandCurationCandidate(ctx, st, map[string]any{"source":"hook","claim":"event","count":4,"evidence":[]int{31,33},"proposal":"hook 유입 event형은 최소 추출 강화"}) -> 91 (pending)
**Notes:** topic "캡처 정책: <source> <claim>" — payload{claim:"decision", axes:{source,claim}, count, evidence(상한 5), proposal}. 해시 입력 topic+axes+confidence 고정(count·evidence 제외). lookupHash 사전 확인 후 skip(존재 시 기존 id 반환). pattern 소스 관례 복제. 패키지 fn 변수 landCurationCandidate=LandCurationCandidate(테스트 주입용).
**Review Focus:** `TestLandCurationCandidate`: 후보 pending 적립·해시 멱등(count 변화에 재적립 없음)·proposal JSON 이스케이프
**Test code (verbatim):**
```go
func TestLandCurationCandidateIdempotent(t *testing.T) {
	st := newCurationFake(t)
	rec := map[string]any{"source": "hook", "claim": "event", "count": 4, "evidence": []int{31}, "proposal": "최소 추출 강화"}
	id1, err := LandCurationCandidate(context.Background(), st, rec)
	if err != nil || id1 < 1 {
		t.Fatalf("첫 적립 실패: %v", err)
	}
	rec["count"] = 9
	id2, _ := LandCurationCandidate(context.Background(), st, rec)
	if id2 != id1 {
		t.Fatalf("멱등 위반: %d vs %d", id1, id2)
	}
}
```
**Steps:** 1 실패 테스트, 2 FAIL, 3 구현, 4 PASS

### T4 maintain_recall 확장 · Complexity 3 (O-1) · Est. context 30k

**Owns:** lib/ops/maintain_recall.go, lib/ops/maintain_recall_curation_test.go
**Components:** 1 · **LOC owned:** 60 · **Tests:** fast
**Model:** sonnet · **Est. time:** 2.5 min
**Consumes:** CurationClusters (T2) · LandCurationCandidate (T3) · Thresholds.CurationClusterMin (T1)
**Produces:** maintainRunRecallAudit 응답에 "clusters" 필드 추가(기존 status·min_bad·count·items·summary 불변) · 클러스터 Count ≥ CurationClusterMin(>0)일 때 landCurationCandidate fn 변수 호출(실패 무시 — 권고 출력은 불변)
**e.g.** 응답 {"status":"ok","min_bad":2,"count":4,"items":[...],"summary":"...","clusters":[{"source":"hook","claim":"event","count":4}]}
**Review Focus:** `TestRecallAuditClusters`: 임계 미달 클러스터는 적립 미호출, 조회 실패 시 clusters 필드 생략·기존 필드 불변, 적립 실패 무시
**Steps:** 1 fake+fn 변수 실패 테스트, 2 FAIL, 3 구현, 4 PASS
**Probe entry:** call=maintainRecallAudit

### T5 recurrence 카운터 범프 · Complexity 2 (O-1) · Est. context 24k

**Owns:** lib/knowledge/retrospect_cmd.go, lib/knowledge/retrospect_curation_test.go
**Components:** 1 · **LOC owned:** 25 · **Tests:** fast
**Model:** sonnet · **Est. time:** 1.5 min
**Produces:** runRecurrence에서 verdict=="recurred"마다 BumpCurationCounter(ctx, st, "recurrence_recurred", 1) — BumpCurationCounter는 기존 함수(lib/knowledge/approve.go), JSONL 출력 불변
**Review Focus:** `TestRecurrenceBumpsCuration`: recurred 시 범프 1회, blocked·insufficient 미범프, 출력 스키마 불변
**Steps:** 1 실패 테스트, 2 FAIL, 3 구현, 4 PASS
**Probe entry:** call=runRecurrence

### T6 통합 루프 · Complexity 3 (O-1) · Est. context 30k

**Owns:** lib/ops/curation_loop_test.go
**Components:** 1 · **LOC owned:** 70 · **Tests:** slow
**Model:** sonnet · **Est. time:** 2.5 min
**Consumes:** T2·T3·T4·T5 실구현
**Produces:** `TestCurationLoopEndToEnd` — 합성 데모: hook×event 무용 행 4종 시드 → recall-audit 실행 → clusters 출력·메타 후보 1건 pending 적립 → 재실행 재적립 없음(멱등) → approve 승격 → payload.proposal 존재·claim=decision 확인
**Review Focus:** `TestCurationLoopEndToEnd` 전 시나리오, 권고 기존 스키마 후방호환
**Steps:** 1 Scratch 시나리오 테스트, 2 FAIL, 3 누락분 수통, 4 PASS

### T7 문서 4종 · Complexity 2 (O-1) · Est. context 26k

**Owns:** flint-plugin/skills/flint/SKILL.md, docs/contracts/cli.md, docs/TUNING.md, docs/METRICS.md
**Components:** 1 · **LOC owned:** 120 · **Tests:** fast
**Model:** sonnet · **Est. time:** 2.5 min
**Produces:** SKILL.md "캡처 정책 메타 루프 — source=curation" 절(제목 버전 표기 생략 — curation 후보 검수 시 payload.proposal을 캡처 계약에 반영하는 절차·행동 지시형 문구) · contracts/cli.md(recall-audit 응답 clusters 필드·source=curation·exit 불변) · TUNING.md 키 2종 표행 · METRICS.md(무용 클러스터·curation 후보는 curation counter — Tier1 합류 서술)
**Review Focus:** `make ci` 통과(doclint·check_personal), 합성 데모 예시만, proposal 반영 절차가 행동을 지시하게
**Steps:** 1 문서 갱신, 2 make ci, 3 PASS

### T8 계량 종류 등록 · Complexity 1 (O-1) · Est. context 18k

**Owns:** lib/db/usage.go, lib/knowledge/approve_test.go
**Components:** 1 · **LOC owned:** 5 · **Tests:** fast
**Kind:** mechanical · **Model:** haiku
**Est. time:** 1 min
**Produces:** curation 종류 그룹(lib/db/usage.go MeteringKinds "curation")에 "recurrence_recurred" 등록 + approve_test.go TestCurationCounterKindsV1170 기대치 16→17 갱신
**Review Focus:** `TestCurationCounterKindsV1170` 녹색(len 17·"recurrence_recurred" 포함 단언)
**Test code (verbatim):**
```go
func TestCurationKindsRecurrence(t *testing.T) {
	kinds := db.MeteringKinds("curation")
	if !slices.Contains(kinds, "recurrence_recurred") {
		t.Fatalf("recurrence_recurred 미등록: %v", kinds)
	}
}
```
**Steps:** 1 위치 확인(usage.go curation 그룹·approve_test 16), 2 등록·갱신, 3 go test ./lib/db ./lib/knowledge -run 'Curation' 통과

### T9 게이트 파생 파일 편입 · Complexity 1 (O-1) · Est. context 20k

**Owns:** lib/knowledge/source_vocab_test.go, lib/knowledge/pipeline.go, lib/knowledge/pipeline_test.go
**Components:** 1 · **LOC owned:** 15 · **Tests:** fast
**Model:** sonnet
**Est. time:** 1.5 min
**Consumes:** T3·T5 실구현(테스트가 그 코드 실행)
**Produces:** curation 게이트 파생 편집 3파일(source 어휘 스냅숏·pipeline curation 케이스·matrix 행, Since=v1.52.0 확정)의 검증·커밋 편입 — 실트리 `go test ./lib/knowledge` 전체 PASS 확인, 파손 시 이 3파일 범위 내서만 수리
**Review Focus:** `go test ./lib/knowledge` 전체 PASS(실트리, T5 녹색 전제)
**Steps:** 1 실트리 테스트, 2 실패 시 3파일 내 수리, 3 PASS
**Notes:** T8·T5 착지 전 착수 금지 — 레지스트리 등록 전 적색이 진짜 실패를 가린다.

### T10 파생 문서·계약 갱신 편입 · Complexity 1 (O-1) · Est. context 22k

**Owns:** docs/RUNBOOK.md, docs/plans/README.md, docs/plans/2026-12-17-curation-meta-loop.md, lib/knowledge/retrospect_recurrence_test.go
**Components:** 1 · **LOC owned:** 20 · **Tests:** fast
**Model:** sonnet
**Est. time:** 1.5 min
**Produces:** ① T8 편집한 RUNBOOK curation 행·plans 색인 행·플랜 상태 헤더(상태: active)의 검증·커밋 편입 ② retrospect_recurrence_test.go 읽기 전용 단언 좁히기 편입(daily 카운터 INSERT INTO meta 허용 — knowledge·커밋 불변 유지, T5 판결 준수)
**Review Focus:** make ci 문서 게이트 녹색, TestRecurrenceReadonly가 카운터 허용으로 통과·지식·커밋 단언 유지
**Steps:** 1 편집분 검증, 2 테스트, 3 보고
**Notes:** 플랜 문서 편집은 상태 헤더 이외 금지(태스크 블록 불변).

### T11 수리 라운드 편입 · Complexity 1 (O-1) · Est. context 20k

**Owns:** lib/ops/report.go, lib/ops/diagnosis.go, lib/ops/diagnosis_test.go, lib/ops/report_dup_curation_test.go, lib/ops/fake_parity_test.go
**Components:** 1 · **LOC owned:** 20 · **Tests:** fast
**Model:** sonnet
**Est. time:** 1.5 min
**Produces:** 대항 평가 수리(fix-curation) 산출 편입 — ReportDay.DupCuration 필드·buildDailyFlatFields "dup_curation" setter·diagnosis dup_curation 합산·레지스트리 기대치 갱신
**Review Focus:** `TestReportCountersDerived` 녹색·`TestMeteringKindRegistryHomogeneity` 녹색·`TestDiagnoseMeteringSilent` 녹색
**Steps:** 1 수리분 검증, 2 테스트, 3 보고

### T12 계약 갱신 편입 · Complexity 1 (O-1) · Est. context 18k

**Owns:** lib/wire/threshold_meta_test.go, lib/cli/write_versions_test.go
**Components:** 1 · **LOC owned:** 10 · **Tests:** fast
**Model:** sonnet
**Est. time:** 1 min
**Produces:** ① frozenThresholdKeys에 curation 2키 등록표 순서 삽입(78 정합) ② TestWriteDupCountsOnceEach exists-hash 출력 단언 갱신({"status":"duplicate","warnings":["unknown tag: hook"]} — 소스 태그는 run-2 계약) — fixer 수리분 편입
**Review Focus:** `TestThresholdRegistrySingleSource`·`TestWriteDupCountsOnceEach` 녹색, go test ./lib/... 전체 녹색
**Steps:** 1 수리분 검증, 2 커밋 편입

### T13 readonly 경화 편입 · Complexity 1 (O-1) · Est. context 18k

**Owns:** lib/knowledge/retrospect_recurrence_test.go
**Components:** 1 · **LOC owned:** 15 · **Tests:** fast
**Model:** sonnet
**Est. time:** 1 min
**Produces:** TestRecurrenceReadonly/NoInsertsBeyondDailyCounters 서브테스트 — 카운터 외 INSERT 관측 시 실패(최종 리뷰 tier-2 경화, fixer 수리분 편입)
**Review Focus:** `TestRecurrenceReadonly`·`TestRecurrenceBumpsCuration` 녹색
**Steps:** 1 수리분 검증, 2 커밋 편입

### Review Focus

- lib/store (library·state): 기본값·meta 키 정합, int-neg 오버라이드.
- lib/db (library·encoding·state): SQL 매개변수화, source 태그 유도 정합(미부착 시 manual 취급), Evidence 상한.
- lib/knowledge·lib/ops (CLI·protocol·state): 응답 후방호환(기존 필드 보존), 적립 실패 전파 금지, 멱등(해시 고정 입력), proposal 이스케이프, recurrence 출력 스키마 불변.
- docs (file): 개인 데이터 부재, 계약 정합.

### Self-review

- 커버리지: 설계 4단계가 T2·T3·T4·T5·T6에, 검수·반영 계약이 T7에 대응. 2단계 과제(fate 이력·가중·autotune)는 Ruling로 비-스코프 명시.
- 플레이스홀더 없음. Consumes/Produces 시그니처 일치.
- 동시 실행 태스크 간 파일 공유 없음.
- 크기 상한 내(최대 T3 90 LOC·3분).
