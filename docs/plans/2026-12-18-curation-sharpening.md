# 2026-12-18 지식 범주 점진 정밀화 — curation sharpening (3차 회기)

상태: active

## 설계

### 배경

사용자 아이디어: AI 서비스가 개인정보의 식별도를 관측이 쌓일수록 높이듯,
지식 범주도 고정 분류가 아니라 **관측이 쌓일수록 정밀해지는 가설**이어야
한다. 이 예시를 일반화해 "범주화 가능한 모든 것"에 적용한다.

v1.52.0의 curation 루프는 L0→L1(사건→범주) 1회성 스냅숏이다 — 후보가 한번
적립되면 재관측이 반영되지 않는다(양 정체), 범주 내부의 분산이 관측돼도
세분화되지 않는다(질 정체). 본 기획이 두 정체를 푼다.

### 프레임 — 식별도 4층위

```mermaid
flowchart LR
  L0["L0 사건"] -->|"결집 v1.52"| L1["L1 범주<br/>(source×claim)"]
  L1 -->|"재관측 갱신<br/>양 상승"| L1
  L1 -->|"분산 관측<br/>질 상승"| L2["L2 세분류<br/>(subpattern)"]
  L2 -->|"대사·승격<br/>모든 층위 공통"| G["게이트"]
```

- **L0→L1** (v1.52.0 완료): 무용 행 클러스터 → curation 후보
- **L1 갱신(양 상승)**: recall-audit 재실행 시 기존 pending 후보의
  count·evidence·최신 관측일을 갱신 — gap의 UpdatePendingSummary
  전례 재사용. 후보가 일회성 스냅숏에서 **축적 계정**으로 바뀐다
- **L1→L2 세분화(질 상승)**: 클러스터의 증거 토픽이 단어 결집으로
  k≥2 그룹·각 그룹 `curation_split_min`(기본 3)행 이상으로 갈라지면
  세분류 후보 파생 — topic "캡처 정책: <source> <claim> — <subpattern>",
  payload{axes, subpattern, parent_axes}, 해시 입력에 subpattern 추가로
  멱등 유지, 부모에 `refines` relation 연결(v1.47 관계 체계 재사용)
- **active 처리**: pending만 직접 갱신. active 후보의 신규 축적분은 별도
  후보로 적립 후 검수·승격 시 기존 CLI `maintain --supersede` 체인으로
  선행 관계화(append-only·대사 원칙 준수 — 신규 인터페이스 없음)

### 범주화 가능 대상 5종 (첫 인스턴스: curation, 나머지 로드맵)

| 인스턴스 | 관측 원천 | 상태 |
|---|---|---|
| ① curation 무용 클러스터 | recall-audit | **본 플랜 v1** |
| ② gap 회상 실패 쿼리 | read zero-hit | 로드맵 — 관측 통로 이미 존재 |
| ③ recurrence 재발 코호트 | retrospect --recurrence | 로드맵 — 카운터 관측 시작(v1.52) |
| ④ procedure 과업 유형 | state open instances | 로드맵 — v1.51 해시 조인 기초 |
| ⑤ correction 교정 주제 | --source correction | 로드맵 |

프레임(관측→범주→갱신→분산 분할→게이트)은 5종 공통이므로 후속 인스턴스는
"관측 통로 + 축 정의"만 추가하면 된다.

### 플랜 정정 (코디네이터 — 3차 대항 평가 실증 반영)

- **갱신은 summary 전용(상)**: payload 갱신은 lib/db 신규 메서드를 요구하나
  gap 전례(UpdatePendingSummary)는 summary 텍스트에 count를 인코딩해
  갱신한다. 동일 재사용으로 충분 — count·최신 관측일을 summary에 실고
  payload는 초회 스냅숏 유지(db 신규 메서드·신규 인터페이스 0).
- **결집은 최빈 앵커 기준(상)**: 쌍별 공유 단어의 연결 성분은 흔단어
  (절차·확인·검증)로 전 클러스터가 융합된다(평가 실증 — 플랜 초안 e.g.
  자체가 "절차" 공유로 1그룹이 되는 모순). 그룹화 기준: 토픽별 최빈
  내용어를 앵커로 지정하되 **클러스터 내 등장률 엄격 과반(>50%)의 지배
  단어는 앵커에서 제외**(범주 마커는 분할축이 아니다 — 50% 경계 단어는
  유효 앵커). 앵커 단어당 커버 토픽
  수 ≥ curation_split_min인 상위 3 앵커만 그룹 — 연쇄 융합 없는 결정론.
- **ClusterSubgroups 시그니처(중)**: minBad를 파라미터로 받아
  CurationClusters와 동일 무용 기준. 토픽 조회는 EvidenceTopics cap 5를
  우회하는 자체 쿼리(그룹 수 상한 3).
- **룰링 확정(엄격 과반)**: 지배 단어 제외는 엄격 과반(등장×2>전체) —
  50% 경계 단어는 유효 앵커(릴리스 3/6 예시가 그룹 축이 되는 조건).
  T2 블록 Notes의 "≥50%" 표기는 본 확정으로 정정 우선순위가 적용되며
  구현(lib/db/curation_split.go)과 `TestClusterSubgroups`가 회귀 커버한다.
- **룰링 확정(L2 파생 수)**: T5 시나리오의 "L2 후보 1건" 표기는
  구조상 불가 — 회로는 앵커≥2에서 그룹 전량을 파생하므로 최소 2건.
  `TestSharpenLoopEndToEnd`의 2건 단언이 회귀 커버한다.
- **relation은 검수 몫(중)**: L2 후보는 payload.parent_id만 기록 —
  refines relation 자동 첨부 금지(SKILL v1.47 "기계 자동 삽입은 없다"
  규범 유지). 검수·승격 시 에이전트가 write relations로 첨부(SKILL 절
  절차화). ImportPAM 기계 첨부 전례는 미채택(YAGNI).

### Ruling

- 세분화 트리거는 단어 결집(PatternEvidence 로직 재사용) — 결정론·테스트
  가능, 유사도 인프라는 런1에서 기각된 방향(오탐 회로 신규 필요).
- L2 파생은 관측된 분산이 촬발 — 사전 분류체계 없음(데이터가 분할 시점
  결정). 결집단별 최소 행수 임계가 오탐 방어.
- active 후보 편집은 supersede 체인만 — 지속 재작성 부패(런1 대항 평가
  인용 회귀) 방어, CLI 신규 없음.
- 신규 계량 종류 없음 — L2 파생·갱신 횟수는 후보 payload에 축적(계량
  3점 등록 사고 패턴 재현 방지).
- `curation_split_min=-1` 끔(int-neg 관례).

---

## 플랜

**Goal:** curation 후보의 재관측 갱신(양)·분산 트리거 세분화(질) — 점진 정밀화 루프
**Architecture:** v1.52 이음새 확장 — thresholds 1키·db 결집 분석·write 후보 갱신/L2 파생·maintain_recall 재실행 회로
**Tech stack:** Go, Postgres SQL, wire seams·선택적 인터페이스 관례
**Spec path:** 본 파일 설계 절
**Detail:** tests
**Target-min:** 5

**Global constraints:**
- 테스트 `go test ./...`. slow 실DB는 `internal/testengine.Scratch(t)` 하네스, 합성 데모만.
- 코드 주석 금지. 임계값은 thresholds.go 기본값+meta 오버라이드만.
- 응답·출력 확장은 필드 추가만(후방호환). SQL 매개변수화만.
- 갱신 대상은 pending뿐(active 직접 편집 금지 — supersede 체인 원칙).

### 파일 구조

- `lib/store/thresholds.go` — curation_split_min 등록
- `lib/db/curation_split.go` — 증거 토픽 단어 결집 분석(신규)
- `lib/knowledge/write.go` — pending 후보 갱신·L2 파생 적립
- `lib/ops/maintain_recall.go` — 재실행 시 갱신·세분화 회로 연결
- 문서 4종(SKILL.md·contracts/cli.md·TUNING.md·METRICS.md)

```mermaid
flowchart LR
  T1["thresholds"]
  T2["db 결집 분석"]
  T3["write 갱신·L2"]
  T4["maintain 회로"]
  T5["통합 slow"]
  T6["문서"]
  %% taskgraph
  T2 --> T5
  T3 --> T5
  T4 --> T5
```

```mermaid
%% schedule
gantt
  title Predicted schedule (mm:ss)
  dateFormat X
  axisFormat %M:%S
  section lane 1
  T1 임계값 1종 :t1, 0, 102s
  T5 통합 루프 :t5, 102, 102s
  section lane 2
  T2 db 증거 결집 분석 :t2, 0, 102s
  section lane 3
  T3 write 후보 갱신·L2 파생 :t3, 0, 102s
  section lane 4
  T4 maintain 재실행 회로 :t4, 0, 102s
  section lane 5
  T6 문서 4종 :t6, 0, 102s
  section lane 6
  T7 파생 편입 :t7, 0, 102s
  section lane 7
  T8 등록표 키 편입 :t8, 0, 102s
  section lane 8
  T9 다각도 리뷰 수리 편입 :t9, 0, 102s
```

critical path: T2 → T5 (3.4 min) · peak width 8 · predicted build 3.4 min · predicted total ≈ 6.9 min (target ✗ 5.0)

### T1 임계값 1종 · Complexity 1 (O-1) · Est. context 18k

**Owns:** lib/store/thresholds.go, lib/store/thresholds_test.go
**Components:** 1 · **LOC owned:** 15 · **Tests:** fast · **Kind:** mechanical · **Model:** haiku
**Est. time:** 1.5 min
**Produces:** Thresholds.CurationSplitMin int — curation_split_min=3, int-neg, CurationClusterMin 인접 배치
**Review Focus:** `TestCurationSplitThreshold`: 기본 3·meta 키 존재·-1 허용·-2 폴백
**Test code (verbatim):**
```go
func TestCurationSplitThreshold(t *testing.T) {
	th := DefaultThresholds()
	if th.CurationSplitMin != 3 {
		t.Fatalf("curation_split_min 기본값: %d", th.CurationSplitMin)
	}
}
```
**Steps:** 1 실패 테스트, 2 FAIL, 3 등록, 4 PASS
**Probe entry:** call=DefaultThresholds

### T2 db 증거 결집 분석 · Complexity 4 (O-1) · Est. context 30k

**Owns:** lib/db/curation_split.go, lib/db/curation_split_test.go
**Components:** 1 · **LOC owned:** 90 · **Tests:** slow
**Model:** sonnet · **Est. time:** 3 min
**Produces:** type Subgroup struct{ Pattern string; Topics []string; Count int } · (*Repo).ClusterSubgroups(ctx context.Context, source, claim string, minBad, minGroup int) ([]Subgroup, error)
**e.g.** ClusterSubgroups(ctx, "hook", "event", 2, 3) -> [{Pattern:"릴리스", Topics:["릴리스 게이트 확인","릴리스 게이트 절차","릴리스 서명 누락"], Count:3}, {Pattern:"대시보드", Topics:["대시보드 검증 절차","대시보드 스캔","대시보드 대비"], Count:3}] — "절차"는 클러스터 내 등장률 과반이라 앵커 제외(지배 단어 방어)
**Notes:** 클러스터(source×claim)의 무용 행 토픽을 자체 쿼리로 전수 조회(EvidenceTopics cap 5 우회 — CurationClusters 재사용 불가, 무용 기준 minBad 동일). 그룹화: 토픽별 최빈 내용어 앵커 — 클러스터 내 등장률 ≥50%의 지배 단어는 앵커 후보 제외. 앵커 단어당 커버 토픽 수 ≥ minGroup인 상위 3 앵커만 그룹, Pattern은 앵커 단어. 결정론(동일 입력 동일 출력). 매개변수화만.
**Review Focus:** `TestClusterSubgroups`: 합성 데모 — 단일 결집(분할 없음) nil·2결집 3+3행(파생 조건)·파편 그룹(2행) 제외·무용 기준은 CurationClusters와 동일(min_bad 상위 전달)
**Steps:** 1 Scratch 실패 테스트, 2 FAIL, 3 구현, 4 PASS
**Probe entry:** call=ClusterSubgroups

### T3 write 후보 갱신·L2 파생 · Complexity 4 (O-1) · Est. context 34k

**Owns:** lib/knowledge/write.go, lib/knowledge/write_sharpen_test.go
**Components:** 1 · **LOC owned:** 100 · **Tests:** fast
**Model:** sonnet · **Est. time:** 3 min
**Consumes:** (*Repo).ClusterSubgroups(ctx, source, claim, minBad, minGroup) ([]Subgroup, error) (T2) — Thresholds.CurationConfidence는 v1.52 기존 등록값
**Produces:** ① RefreshCurationCandidate(ctx context.Context, st wire.Store, id int, count int, lastObserved string) (int64, error) — pending 행의 summary 갱신(무용 N행·최신 관측일 인코딩 — gap UpdatePendingSummary 전례 재사용, active 행은 갱신 거부·payload는 초회 스냅숏 유지) ② LandCurationSubCandidate(ctx context.Context, st wire.Store, rec map[string]any) (int, error) — rec{source, claim, subpattern, topics, count, evidence, parent_id}: topic "캡처 정책: <source> <claim> — <subpattern>", payload{claim:"decision", axes{source,claim}, subpattern, topics, count, evidence, parent_id}(relation 자동 첨부 없음 — 검수 몫), 해시 입력 topic+axes+subpattern+confidence 고정(멱등), lookupHash 사전 확인 skip
**e.g.** LandCurationSubCandidate(ctx, st, {"source":"hook","claim":"event","subpattern":"릴리스 게이트","topics":[...],"count":3,"evidence":[41,42],"parent_id":77}) -> 92 (pending, refines→77)
**Review Focus:** `TestRefreshCurationCandidate`: pending 갱신 성공·active 갱신 거부·부재 id no-op. `TestLandCurationSubCandidate`: 멱등(topics 변화에 재적립 없음)·refines relation 첨부·subpattern 해시 포함(상위 해시와 상이)
**Steps:** 1 실패 테스트, 2 FAIL, 3 구현, 4 PASS

### T4 maintain 재실행 회로 · Complexity 3 (O-1) · Est. context 30k

**Owns:** lib/ops/maintain_recall.go, lib/ops/maintain_sharpen_test.go
**Components:** 1 · **LOC owned:** 70 · **Tests:** fast
**Model:** sonnet · **Est. time:** 2.5 min
**Consumes:** ClusterSubgroups (T2) · RefreshCurationCandidate (T3) · LandCurationSubCandidate (T3) · Thresholds.CurationSplitMin (T1)
**Produces:** maintainRecallAudit 재실행 회로 — ① 기존 pending curation 후보(lookupHash 식별)에 신규 관측 count·evidence 반영(RefreshCurationCandidate, fn 변수 주입) ② 클러스터당 ClusterSubgroups 결과 그룹 수 ≥ 2이면 그룹별 L2 파생(LandCurationSubCandidate, fn 변수) — 실패 전부 무시·stderr 경고·권고 출력 불변. 임계는 소비자 폴백 가드 준수(0이면 기본 3, -1 끔)
**e.g.** 재실행 응답 clusters 필드 불변 — 갱신·파생은 후보 행의 상태로 관측
**Review Focus:** `TestRecallAuditSharpen`: pending 후보 갱신 1회·분할 미관측 시 L2 미파생·파생 실패 무시·기존 clusters 스키마 불변
**Steps:** 1 fake+fn 변수 실패 테스트, 2 FAIL, 3 구현, 4 PASS
**Probe entry:** call=maintainRecallAudit

### T5 통합 루프 · Complexity 3 (O-1) · Est. context 30k

**Owns:** lib/ops/sharpen_loop_test.go
**Components:** 1 · **LOC owned:** 70 · **Tests:** slow
**Model:** sonnet · **Est. time:** 2.5 min
**Consumes:** T2·T3·T4 실구현
**Produces:** `TestSharpenLoopEndToEnd` — 합성 데모: hook×event 무용 3행 시드(주제 토픽 2결집 예비) → audit → L1 후보 적립 → 동일 결집 무용 행 3행 추가 → 재실행 → L1 후보 summary 갱신(count 인코딩)·L2 미파생(앵커 미달) → 이형 결집 무용 행 3행 추가(그룹별 minGroup 충족) → 재실행 → L2 후보 1건 파생(payload.parent_id=L1 id)·멱등(재실행 재파생 없음) → approve 후 payload.parent_id·subpattern 확인(relation 첨부는 검수 몫 — 시나리오에 미포함)
**Review Focus:** `TestSharpenLoopEndToEnd` 전 시나리오·권고 스키마 불변
**Steps:** 1 Scratch 시나리오 테스트, 2 FAIL, 3 누락분 수통, 4 PASS

### T6 문서 4종 · Complexity 2 (O-1) · Est. context 26k

**Owns:** flint-plugin/skills/flint/SKILL.md, docs/contracts/cli.md, docs/TUNING.md, docs/METRICS.md
**Components:** 1 · **LOC owned:** 110 · **Tests:** fast
**Model:** sonnet · **Est. time:** 2.5 min
**Produces:** SKILL.md "캡처 정책 메타 루프" 절 갱신 — L1 갱신(summary 인코딩)·L2 세분화(payload.parent_id 기록·relation은 검수 시 에이전트가 write relations로 첨부하는 절차 — 기계 자동 삽입 금지 규범 유지)·active는 supersede 체인(기존 maintain --supersede 재사용)·식별도 4층위 프레임·5종 로드맵 표. contracts/cli.md: curation_split_min·후보 갱신 계약(출력 불변·상태로 관측)·exit 불변. TUNING.md: 키 1종 표행. METRICS.md: 후보 summary 축적 서술(신규 계량 없음 명시)
**Review Focus:** `make ci` 통과, 합성 데모만, 로드맵 표가 ①~⑤ 상태와 정합
**Steps:** 1 문서 갱신, 2 make ci, 3 PASS

### T7 파생 편입 · Complexity 1 (O-1) · Est. context 18k

**Owns:** lib/ops/fake_parity_test.go, docs/plans/README.md, docs/plans/2026-12-18-curation-sharpening.md
**Components:** 1 · **LOC owned:** 10 · **Tests:** fast
**Model:** sonnet
**Est. time:** 1 min
**Produces:** T4의 curationSubgroupStore 패리티 단언(1라인)·T6의 플랜 색인 행·상태 헤더의 커밋 편입 — 검증: go test ./lib/ops -count=1 + 문서 게이트 녹색
**Review Focus:** 패리티 단언 포함 ops 녹색·doclint 녹색
**Steps:** 1 편집분 검증, 2 커밋 편입

### T8 등록표 키 편입 · Complexity 1 (O-1) · Est. context 18k

**Owns:** lib/wire/threshold_meta_test.go
**Components:** 1 · **LOC owned:** 5 · **Tests:** fast
**Model:** sonnet
**Est. time:** 1 min
**Produces:** frozenThresholdKeys에 curation_split_min 등록표 순서 삽입(curation_cluster_min 인접, 79 정합) — T1 파생 수리분 편입
**Review Focus:** `TestThresholdRegistrySingleSource` 녹색·go test ./lib/... 전체 녹색
**Steps:** 1 수리분 검증, 2 커밋 편입

### T9 다각도 리뷰 수리 편입 · Complexity 2 (O-1) · Est. context 26k

**Owns:** lib/knowledge/write.go, lib/knowledge/state_cmd.go, lib/store/policy.go, lib/store/policy_test.go, lib/knowledge/state_echo_test.go, lib/ops/sharpen_loop_test.go, lib/cli/write_versions_test.go, docs/CONTENT.md, docs/contracts/cli.md, docs/TUNING.md
**Components:** 1 · **LOC owned:** 60 · **Tests:** fast
**Model:** sonnet
**Est. time:** 1.5 min
**Produces:** 다각도 리뷰 important 4·nit 1 수리분 편입 — ① active 재관측 시대 해시 후보 ② task_repeat_min=-1 echo 전체 차단 ③ knownTags 소스 태그 등록(경고 노이즈 제거) ④ cli.md clusters 3필드·TUNING 엄격 과반 정정
**Review Focus:** fast 4스위트 녹색·doclint 녹색·A/B 회귀 3종(수정 부재 시 적색 실증)
**Steps:** 1 수리분 검증, 2 커밋 편입

### Review Focus

- lib/store (library·state): 기본값·int-neg 오버라이드.
- lib/db (library·encoding·state): SQL 매개변수화, 결집 알고리즘 결정론(동일 입력 동일 그룹), 무용 기준 상위 정합.
- lib/knowledge·lib/ops (CLI·protocol·state): pending 전용 갱신(active 거부), L2 멱등(해시 subpattern 포함), relation 첨부, 실패 전파 금지, 권고 스키마 불변.
- docs (file): 개인 데이터 부재, 프레임·로드맵 정합.

### Self-review

- 커버리지: 설계의 양 상승(T3①·T4①)·질 상승(T2·T3②·T4②)·active 처리(T6 절차·기존 CLI) 전부 태스크 대응. 5종 로드맵은 T6 문서화로 비-스코프 명시.
- 플레이스홀더 없음. Consumes/Produces 시그니처 일치.
- 동시 실행 태스크 간 파일 공유 없음.
- 크기 상한 내(최대 T3 100 LOC·3분).
