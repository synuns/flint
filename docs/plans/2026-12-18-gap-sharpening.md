# 2026-12-18 회상 격차 쿼리 인스턴스 — gap sharpening (4차 회기)

상태: active

## 설계

### 배경

3차 회기가 만든 점진 정밀화 프레임(L0 사건→L1 범주→증거 축적)의
**2번째 인스턴스** — 로드맵 표의 ②gap 회상 실패 쿼리(미충족 수요 범주).
무용(curation)이 "존재하지만 안 쓰이는" 지식을 다룬다면, gap은
"찾았는데 없는" 지식 — 두 절반이 한 curation 스윕을 이룬다.

관측 원천은 이미 존재한다: 회상 실패 질의마다 pending gap 후보가
적립되고(write.go:660 "격차 후보: <정규화 질의>") summary에 실패
횟수가 축적된다. 없는 것은 **범주 뷰**다 — 개별 질의 후보가 흩어져
"어떤 주제 영역이 반복적으로 실패하는가"가 안 보인다.

### 루프

```mermaid
flowchart LR
  A["read zero-hit"] --> B["격차 후보 pending<br/>(기존·summary 축적)"]
  B --> C["maintain --gap-audit"]
  C --> D["질의 앵커 결집<br/>(curation_split 알고리즘 재사용)"]
  D --> E{"앵커 커버 ≥ curation_cluster_min"}
  E -- "최초" --> F["회상 격차 메타 후보<br/>source=curation, axes{kind:recall-gap}"]
  E --> G["검수·승격 → 문서화·적립 지시"]
```

1. `flint maintain --gap-audit` 신규 플래그 — pending gap-candidate 행의
   topic(질의)을 최빈 앵커로 결집(엄격 과반 지배 단어 제외 — 3차 회기
   알고리즘 그대로).
2. 앵커 그룹 커버 ≥ `curation_cluster_min`(재사용, fresh DB 폴백 0→3,
   -1 끔)이면 "회상 격차: <anchor>" 메타 후보 적립 — source=curation
   채널 재사용, payload axes{kind:"recall-gap", anchor}, evidence=질의
   후보 id(상한 5), proposal "이 주제는 반복 회상 실패 — 문서화·적립
   검토". 해시 입력 topic+axes+confidence 고정·lookupHash 멱등.
3. 검수·승격 시 proposal 문장을 읽고 해당 주제의 문서화·적립을
   진행한다(제안성 — SKILL 절차).

### Ruling

- **L1만** — gap 질의는 짧아 앵커 내부 재분할(L2) 근거가 희박.
  curation의 L2 회로는 이 인스턴스에 적용하지 않는다.
- **임계·신뢰도 재사용** — curation_cluster_min·curation_confidence
  재사용, 신규 threshold 키 0개.
- **카테고리 후보는 초회 스냅숏** — 재관측 갱신 미구현: 개별 질의
  후보의 summary가 이미 실패 횟수를 축적하므로 증거의 live 카운트는
  원천 행에 있다. 필요 시 2차에서 RefreshCurationCandidate 변형.
- **신규 계량 없음** — 후보 payload에 축적(계량 3점 등록 사고 패턴
  방어).
- **별도 플래그** — `maintain --gap-audit` — recall-audit 응답
  계약 불변(무용 절반과 별개 소관).
- **앵커 알고리즘 재사용** — lib/db/curation_split.go의 결집 로직을
  gap 질의에 적용(중복 구현 금지 — 공유 함수로 추출하거나 최소
  위임).

---

## 플랜

**Goal:** 회상 실패 질의의 앵커 범주화 → "회상 격차" 메타 후보 — 정밀화 프레임 2번째 인스턴스
**Architecture:** 기존 이음새 재사용 — db 앵커 결집·write source=curation 랜딩·maintain 플래그
**Tech stack:** Go, Postgres SQL, wire seams·선택적 인터페이스 관례
**Spec path:** 본 파일 설계 절
**Detail:** tests
**Target-min:** 4

**Global constraints:**
- 테스트 `go test ./...`. slow 실DB는 `internal/testengine.Scratch(t)` 하네스, 합성 데모만.
- 코드 주석 금지. 응답 확장은 신규 명령·필드 추가만(기존 계약 불변).
- SQL 매개변수화만. 신규 threshold 키·신규 계량 종류 금지(재사용 원칙).

### 파일 구조

- `lib/db/gap_clusters.go` — pending 격차 후보 질의의 앵커 결집(신규)
- `lib/knowledge/write.go` — LandGapCategoryCandidate(source=curation 재사용)
- `lib/ops/maintain_gap.go` — `maintain --gap-audit` 실행기(신규)
- 문서 2종(SKILL.md·contracts/cli.md)

```mermaid
flowchart LR
  T1["db 앵커 결집"]
  T2["write 랜딩"]
  T3["maintain gap-audit"]
  T4["통합 slow"]
  T5["문서"]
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
  T1 db 격차 앵커 결집 :t1, 0, 102s
  T4 통합 루프 :t4, 102, 102s
  section lane 2
  T2 write 격차 메타 후보 랜딩 :t2, 0, 102s
  section lane 3
  T3 maintain gap-audit :t3, 0, 102s
  section lane 4
  T5 문서 2종 :t5, 0, 102s
  section lane 5
  T6 파생 편입 :t6, 0, 102s
  section lane 6
  T7 등록 파생 편입 :t7, 0, 102s
```

critical path: T1 → T4 (3.4 min) · peak width 6 · predicted build 3.4 min · predicted total ≈ 6.9 min (target ✗ 4.0)

### T1 db 격차 앵커 결집 · Complexity 3 (O-1) · Est. context 28k

**Owns:** lib/db/gap_clusters.go, lib/db/gap_clusters_test.go
**Components:** 1 · **LOC owned:** 70 · **Tests:** slow
**Model:** sonnet · **Est. time:** 2.5 min
**Produces:** type GapCluster struct{ Anchor string; Queries []string; Count int; Evidence []int } · (*Repo).GapQueryClusters(ctx context.Context, minGroup int) ([]GapCluster, error)
**e.g.** GapQueryClusters(ctx, 3) -> [{Anchor:"릴리스", Queries:["릴리스 게이트 확인","릴리스 서명","릴리스 태그"], Count:3, Evidence:[201,205,209]}]
**Notes:** 질의 원천: status='pending' AND tags에 gap-candidate 포함 행의 topic("격차 후보: " 절두 제거 후 질의 본문). 결집은 lib/db/curation_split.go의 앵커 알고리즘(최빈 내용어·엄격 과반 지배 제외·커버 DESC 상한 3)을 공유·위임 — 중복 구현 금지(필요시 함수 추출). Evidence id 오름차순 상한 5·결정론. 매개변수화만.
**Review Focus:** `TestGapQueryClusters`: 합성 데모 — 유사 질의 3건 결집·파편(2건) 제외·지배 단어(모든 질의 공통) 앵커 제외·결과 없음 nil
**Steps:** 1 Scratch 실패 테스트, 2 FAIL, 3 구현, 4 PASS
**Probe entry:** call=GapQueryClusters

### T2 write 격차 메타 후보 랜딩 · Complexity 3 (O-1) · Est. context 30k

**Owns:** lib/knowledge/write.go, lib/knowledge/write_gapcat_test.go
**Components:** 1 · **LOC owned:** 60 · **Tests:** fast
**Model:** sonnet · **Est. time:** 2.5 min
**Produces:** LandGapCategoryCandidate(ctx context.Context, st wire.Store, rec map[string]any) (int, error) — rec{anchor, queries, count, evidence}: topic "회상 격차: <anchor>", payload{claim:"decision", axes{kind:"recall-gap", anchor}, queries(상한 5), count, evidence}, proposal "이 주제는 반복 회상 실패 — 문서화·적립 검토", source=curation 채널(기본 confidence CurationConfidence·태그 curation), 해시 입력 topic+axes+confidence 고정·lookupHash 멱등 skip
**e.g.** LandGapCategoryCandidate(ctx, st, {"anchor":"릴리스","queries":["릴리스 게이트 확인","릴리스 서명"],"count":3,"evidence":[201,205]}) -> 94 (pending)
**Review Focus:** `TestLandGapCategoryCandidate`: pending 적립·멱등(count·queries 변화에 재적립 없음)·axes.kind="recall-gap"
**Steps:** 1 실패 테스트, 2 FAIL, 3 구현, 4 PASS

### T3 maintain gap-audit · Complexity 3 (O-1) · Est. context 30k

**Owns:** lib/ops/maintain_gap.go, lib/ops/maintain_gap_test.go
**Components:** 1 · **LOC owned:** 70 · **Tests:** fast
**Model:** sonnet · **Est. time:** 2.5 min
**Consumes:** (*Repo).GapQueryClusters(ctx context.Context, minGroup int) ([]GapCluster, error) (T1) · LandGapCategoryCandidate(ctx context.Context, st wire.Store, rec map[string]any) (T2) — Thresholds.CurationClusterMin은 v1.52 기존 등록값
**Produces:** `flint maintain --gap-audit` — gapClusterStore 선택적 인터페이스 소비, 응답 {"status":"gap-audit","min":3,"count":N,"clusters":[{"anchor":A,"queries":[...],"count":N}],"summary":"..."}; 클러스터 Count ≥ CurationClusterMin(소비자 폴백 0→3, -1 끔 스킵) 시 landGapCategoryCandidate fn 변수 호출(실패 무시·stderr 경고). 조회 실패 시 clusters 필드 생략·exit 0. 기존 maintain 응답·플래그 불변.
**e.g.** 응답 `{"status":"gap-audit","min":3,"count":1,"clusters":[{"anchor":"릴리스","queries":["릴리스 게이트 확인","릴리스 서명","릴리스 태그"],"count":3}],"summary":"회상 격차 클러스터 1건"}`
**Review Focus:** `TestMaintainGapAudit`: 임계 미달 land 미호출·-1 끔 스킵·조회 실패 기존 필드만·fn 변수 1회·플래그 파싱(usage 오류 exit 3)
**Steps:** 1 fake+fn 변수 실패 테스트, 2 FAIL, 3 구현, 4 PASS
**Probe entry:** call=RunMaintain

### T4 통합 루프 · Complexity 2 (O-1) · Est. context 28k

**Owns:** lib/ops/gap_sharpen_loop_test.go
**Components:** 1 · **LOC owned:** 60 · **Tests:** slow
**Model:** sonnet · **Est. time:** 2 min
**Consumes:** T1·T2·T3 실구현
**Produces:** `TestGapSharpenLoopEndToEnd` — 합성 데모: 유사 zero-hit 질의 3종으로 격차 후보 시드 → gap-audit → 클러스터 출력·"회상 격차" 메타 후보 1건 pending(axes.kind·evidence) → 재실행 멱등(재적립 없음) → 파편 질의 추가(그룹 미달) → 재실행 신규 후보 없음
**Review Focus:** 전 시나리오·응답 스키마·기존 maintain 플래그 회귀
**Steps:** 1 Scratch 시나리오 테스트, 2 FAIL, 3 누락분 수통, 4 PASS

### T5 문서 2종 · Complexity 2 (O-1) · Est. context 24k

**Owns:** flint-plugin/skills/flint/SKILL.md, docs/contracts/cli.md
**Components:** 1 · **LOC owned:** 60 · **Tests:** fast
**Model:** sonnet · **Est. time:** 2 min
**Produces:** SKILL.md "캡처 정책 메타 루프" 절에 gap-audit 하위 절 — 회상 격차 후보 검수 시 proposal("이 주제는 반복 회상 실패 — 문서화·적립 검토")를 따라 해당 주제 지식 적립을 진행하는 행동 지시형 절차·로드맵 표 ② 상태 "v1 적용(4차 회기)" 갱신. contracts/cli.md: maintain --gap-audit 스키마·exit·기존 플래그 불변. 합성 데모만.
**Review Focus:** `make ci` 통과, 로드맵 표 ①~⑤ 상태 정합
**Steps:** 1 문서 갱신, 2 make ci, 3 PASS

### T6 파생 편입 · Complexity 1 (O-1) · Est. context 18k

**Owns:** lib/db/curation_split.go, docs/plans/README.md, docs/plans/2026-12-18-gap-sharpening.md
**Components:** 1 · **LOC owned:** 15 · **Tests:** fast
**Model:** sonnet
**Est. time:** 1 min
**Produces:** T1의 앵커 코어 추출(anchorGroups·anchorEntry — 공유 위임 승인분, ClusterSubgroups 동작 불변)·T5의 색인 행·상태 헤더의 커밋 편입 — 검증: go test ./lib/db -run 'TestGapQueryClusters|TestClusterSubgroups' + doclint 녹색
**Review Focus:** curation_split 회귀 녹색·doclint 녹색
**Steps:** 1 편집분 검증, 2 커밋 편입

### T7 등록 파생 편입 · Complexity 1 (O-1) · Est. context 18k

**Owns:** lib/ops/maintain.go, lib/ops/maintain_modes_test.go, lib/ops/fake_parity_test.go
**Components:** 1 · **LOC owned:** 10 · **Tests:** fast
**Model:** sonnet
**Est. time:** 1 min
**Produces:** T3의 --gap-audit 모드 등록(유일 진입로 — 최소 침습)·modes 계약표 1행·gapClusterStore 패리티 단언의 커밋 편입 — 검증: go test ./lib/ops -count=1 녹색
**Review Focus:** ops 패키지 전체 녹색·기존 maintain 플래그 회귀
**Steps:** 1 편집분 검증, 2 커밋 편입

### Review Focus

- lib/db (library·encoding·state): SQL 매개변수화·앵커 알고리즘 공유 위임 정합·결정론.
- lib/knowledge·lib/ops (CLI·protocol·state): 응답 신규 필드만(기존 계약 불변)·멱등·실패 전파 금지·소비자 폴백.
- docs (file): 개인 데이터 부재·로드맵 정합.

### Self-review

- 커버리지: 설계 3단계(결집·랜딩·명령)가 T1·T2·T3에, e2e T4, 문서 T5. L2·refresh·신규 키는 Ruling로 비-스코프 명시.
- 플레이스홀더 없음. Consumes/Produces 시그니처 일치.
- 동시 실행 태스크 간 파일 공유 없음(T1·T2·T3 서로 다른 신규 파일).
- 크기 상한 내(최대 T3 70 LOC·2.5분).
