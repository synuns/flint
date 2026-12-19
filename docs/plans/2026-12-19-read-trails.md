# 2026-12-19 탐색 이정표·리다이렉트 계약 — Track B 회기 (5차)

상태: active

## 설계

### 배경

Track B(명시되지 않은 지식의 지명) 잔여 신호 4종의 정직한 재평가:

- **gap 일반화·질문 재발** — 4차 회기(gap 인스턴스, PR #327)로 실현
  완료: 회상 실패 질의의 범주화가 곧 "에이전트가 반복 묻는 것"의
  flint 관측 형태다. 남는 작업은 로드맵 상태 갱신뿐.
- **리다이렉트** — flint가 채팅을 직접 보지 못하므로 신규 관측 통로는
  불가능. 실현 경로는 행동 계약: 사용자가 방향을 바꾸는 발언 전반을
  기존 correction 채널로 적립하는 SKILL 절차 확대. 신규 기계 회로 0.
- **탐색 이정표** — 유일한 신규 네이티브 신호. `knowledge_reads`
  테이블(v1.38)이 읽기 이벤트를 session 단위로 이미 기록한다 —
  **같은 세션에서 반복적으로 함께 읽히는 지식 쌍**은 탐색 경로
  (이 과업군의 출발점)를 관측한다.

### 루프

```mermaid
flowchart LR
  A["read 이벤트<br/>(knowledge_reads·기존)"] --> B["maintain --read-trails"]
  B --> C["세션별 동독서 쌍 집계"]
  C --> D{"동독 세션 ≥ curation_cluster_min"}
  D -- "최초" --> E["탐색 이정표 후보<br/>source=curation, axes{kind:read-trail}"]
  D --> F["검수·승격 → SKILL 반영<br/>(출발점 지식으로 회상 우선)"]
```

1. `flint maintain --read-trails` — knowledge_reads의 session 그룹에서
   지식 쌍별 동독(co-read) 세션 수 집계 → 쌍당 ≥ `curation_cluster_min`
   (재사용, 폴백 0→3, -1 끔) 상위 3쌍.
2. 임계 충족 쌍 → "탐색 이정표" 후보 적립 — topic "탐색 이정표: <토픽A> ·
   <토픽B>", payload axes{kind:"read-trail", ids:[a,b]}, evidence=동독
   세션 수, proposal "이 지식들은 함께 읽히는 흐름 — 이 과업군의 출발점
   후보". source=curation 채널 재사용, 해시 topic+axes+confidence 고정·
   lookupHash 멱등.
3. 검수·승격 시 SKILL 회상 절차에 반영: 이정표 지식은 관련 과업 시작
   때 우선 read.

### Ruling

- 신규 threshold·계량 0개(재사용 원칙 유지).
- L1만(쌍 단위) — 3쌍 이상 클릭은 관측 후 2차.
- 리다이렉트는 문서 계약만 — 기계 회로·CLI 신규 없음(YAGNI — 관측
  불가 채널에 인프라를 만들지 않는다).
- 로드맵 표 갱신: ②gap·질문 재발 → "4차 회기 실현", 리다이렉트 →
  "계약 확대(5차)", 탐색 이정표 → "v1 적용(5차)".

---

## 플랜

**Goal:** 동독서 쌍 관측 → 탐색 이정표 후보 + 리다이렉트 행동 계약 — Track B 완결
**Architecture:** 기존 이음새 재사용 — knowledge_reads 조회·write curation 랜딩·maintain 플래그·문서
**Tech stack:** Go, Postgres SQL, wire seams·선택적 인터페이스 관례
**Spec path:** 본 파일 설계 절
**Detail:** tests
**Target-min:** 4

**Global constraints:**
- 테스트 `go test ./...`. slow 실DB는 `internal/testengine.Scratch(t)` 하네스, 합성 데모만.
- 코드 주석 금지. 신규 threshold 키·계량 종류 금지(재사용). SQL 매개변수화만.
- 기존 maintain 응답·플래그 계약 불변(신규 모드 추가만).

### 파일 구조

- `lib/db/read_trails.go` — 동독서 쌍 집계(신규)
- `lib/knowledge/write.go` — LandReadTrailCandidate
- `lib/ops/maintain_trails.go` — `maintain --read-trails`(신규)
- 문서 2종(SKILL.md·contracts/cli.md) + maintain 등록 파생

```mermaid
flowchart LR
  T1["db 동독 쌍"]
  T2["write 랜딩"]
  T3["maintain trails"]
  T4["통합 slow"]
  T5["문서·등록 파생"]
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
  T1 db 동독 쌍 집계 :t1, 0, 102s
  T4 통합 루프 :t4, 102, 102s
  section lane 2
  T2 write 이정표 랜딩 :t2, 0, 102s
  section lane 3
  T3 maintain read-trails :t3, 0, 102s
  section lane 4
  T5 문서·등록 파생 편입 :t5, 0, 102s
  section lane 5
  T6 realStore 배선 편입 :t6, 0, 102s
```

critical path: T1 → T4 (3.4 min) · peak width 5 · predicted build 3.4 min · predicted total ≈ 6.9 min (target ✗ 4.0)

### T1 db 동독 쌍 집계 · Complexity 3 (O-1) · Est. context 28k

**Owns:** lib/db/read_trails.go, lib/db/read_trails_test.go
**Components:** 1 · **LOC owned:** 60 · **Tests:** slow
**Model:** sonnet · **Est. time:** 2.5 min
**Produces:** type ReadTrail struct{ A int; B int; TopicA string; TopicB string; Sessions int } · (*Repo).ReadTrailPairs(ctx context.Context, minSessions int) ([]ReadTrail, error)
**e.g.** ReadTrailPairs(ctx, 3) -> [{A:41,B:42,TopicA:"릴리스 게이트 절차",TopicB:"릴리스 서명 절차",Sessions:3}]
**Notes:** 원천: knowledge_reads(기존 테이블 — 스키마 변화 없음)의 session별 지식 집합에서 쌍별 동독 세션 수 집계(자기 조인·세션 오름차순, a<b 정규화로 중복 방지, invalid_at NULL 행만). Sessions ≥ minSessions 상위 3쌍(Sessions DESC·id ASC·동률 A 오름차순). 매개변수화만·결정론.
**Review Focus:** `TestReadTrailPairs`: 합성 데모 — 3세션 동독 쌍 반환·2세션 쌍 제외·단독 읽기 미집계·invalid 행 제외·동륜 순서·빈 결과 nil
**Steps:** 1 Scratch 실패 테스트, 2 FAIL, 3 구현, 4 PASS
**Probe entry:** call=ReadTrailPairs

### T2 write 이정표 랜딩 · Complexity 3 (O-1) · Est. context 30k

**Owns:** lib/knowledge/write.go, lib/knowledge/write_trail_test.go
**Components:** 1 · **LOC owned:** 55 · **Tests:** fast
**Model:** sonnet · **Est. time:** 2.5 min
**Produces:** LandReadTrailCandidate(ctx context.Context, st wire.Store, rec map[string]any) (int, error) — rec{a, b, topic_a, topic_b, sessions}: topic "탐색 이정표: <topicA> · <topicB>", payload{claim:"decision", axes{kind:"read-trail", ids:[a,b]}, sessions}, proposal "이 지식들은 함께 읽히는 흐름 — 이 과업군의 출발점 후보", source=curation 채널(기본 confidence·태그), 해시 topic+axes+confidence 고정·lookupHash 멱등 skip
**e.g.** LandReadTrailCandidate(ctx, st, {"a":41,"b":42,"topic_a":"릴리스 게이트 절차","topic_b":"릴리스 서명 절차","sessions":3}) -> 95 (pending)
**Review Focus:** `TestLandReadTrailCandidate`: pending 적립·axes.kind="read-trail"·멱등(sessions 변화에 재적립 없음)
**Steps:** 1 실패 테스트, 2 FAIL, 3 구현, 4 PASS

### T3 maintain read-trails · Complexity 3 (O-1) · Est. context 30k

**Owns:** lib/ops/maintain_trails.go, lib/ops/maintain_trails_test.go
**Components:** 1 · **LOC owned:** 65 · **Tests:** fast
**Model:** sonnet · **Est. time:** 2.5 min
**Consumes:** (*Repo).ReadTrailPairs(ctx context.Context, minSessions int) ([]ReadTrail, error) (T1) · LandReadTrailCandidate(ctx context.Context, st wire.Store, rec map[string]any) (int, error) (T2)
**Produces:** `flint maintain --read-trails` — readTrailStore 선택적 인터페이스 소비, 응답 {"status":"read-trails","min":3,"count":N,"pairs":[{"a","b","topic_a","topic_b","sessions"}],"summary"}; Sessions ≥ CurationClusterMin(폴백 0→3, -1 끔) 시 landReadTrailCandidate fn 변수 호출(실패 무시·stderr 경고), 조회 실패 시 pairs 생략·exit 0, 기존 maintain 계약 불변
**Review Focus:** `TestMaintainReadTrails`: 임계 미달 미호출·-1 끔·조회 실패·fn 1회·usage exit 3
**Steps:** 1 fake+fn 변수 실패 테스트, 2 FAIL, 3 구현, 4 PASS
**Probe entry:** call=RunMaintain

### T4 통합 루프 · Complexity 2 (O-1) · Est. context 28k

**Owns:** lib/ops/read_trail_loop_test.go
**Components:** 1 · **LOC owned:** 55 · **Tests:** slow
**Model:** sonnet · **Est. time:** 2 min
**Consumes:** T1·T2·T3 실구현
**Produces:** `TestReadTrailLoopEndToEnd` — 합성 데모: 3세션에 걸쳐 동일 지식 2종 read 이벤트 시드 → read-trails → 응답 pairs 1건·"탐색 이정표" 후보 pending(axes.kind·ids) → 재실행 멱등 → 2세션 쌍 추가 후 신규 후보 없음
**Review Focus:** 전 시나리오·기존 maintain 플래그 회귀
**Steps:** 1 Scratch 시나리오, 2 FAIL, 3 누락분 수통, 4 PASS

### T5 문서·등록 파생 편입 · Complexity 2 (O-1) · Est. context 28k

**Owns:** flint-plugin/skills/flint/SKILL.md, docs/contracts/cli.md, lib/ops/maintain.go, lib/ops/maintain_modes_test.go, lib/ops/fake_parity_test.go, lib/i18n/i18n.go, lib/wire/run.go, docs/plans/README.md, docs/plans/2026-12-19-read-trails.md, lib/store/thresholds.go, docs/TUNING.md
**Components:** 1 · **LOC owned:** 90 · **Tests:** fast
**Model:** sonnet
**Est. time:** 2.5 min
**Produces:** ① SKILL.md: 리다이렉트 행동 계약(사용자가 방향을 바꾸는 발언 전반 — 워크트리 이동·스코프 축소·방법 변경 — 을 correction 채널로 최소 추출 적립, 기존 교정 절 확대) + 탐색 이정표 절(후보 승격 시 이정표 지식을 관련 과업 시작에 우선 read) + 로드맵 표 갱신(gap·질문 재발 → "4차 실현", 리다이렉트 → "계약 확대(5차)", 이정표 → "v1 적용(5차)") ② cli.md --read-trails 계약 ③ maintain.go 모드 등록·modes 테이블·fake 패리티·usage.maintain EN/KO·HelpSummary(4차 --gap-audit 패턴 준수) ④ 플랜 색인·상태 헤더
**Review Focus:** `make ci` 통과(doclint·check_personal)·로드맵 상태 정합·기존 모드 회귀
**Steps:** 1 문서·등록 갱신, 2 make ci, 3 PASS

### T6 realStore 배선 편입 · Complexity 1 (O-1) · Est. context 18k

**Owns:** lib/cli/root.go, lib/cli/realstore_cluster_wire_test.go
**Components:** 1 · **LOC owned:** 15 · **Tests:** fast
**Model:** sonnet
**Est. time:** 1 min
**Produces:** T5의 ReadTrailPairs realStore 위임 + 배선 단언 확장의 커밋 편입(4차 배선 사고 방지 스펙 — 브리프에 명시됐으나 Owns 누락분) — 검증: go test ./lib/cli -count=1 녹색
**Review Focus:** `realstore_cluster_wire_test` 단언 ReadTrailPairs 포함·ops 실경로 녹색
**Steps:** 1 편집분 검증, 2 커밋 편입

### Review Focus

- lib/db (library·encoding·state): SQL 매개변수화·쌍 정규화(a<b)·invalid 제외·결정론.
- lib/knowledge·lib/ops (CLI·protocol·state): 응답 신규 필드만·멱등·실패 전파 금지·소비자 폴백·프로덕션 realStore 위임(T5 maintain 등록과 별개로 lib/cli/root.go에 ReadTrailPairs 위임이 필요하면 T5에 포함 — 4차 배선 사고 재발 방지).
- docs (file): 개인 데이터 부재·계약 정합.

### Self-review

- 커버리지: 설계 3단계(집계·랜딩·명령)→T1·T2·T3, e2e T4, 문서·등록 T5. 리다이렉트는 T5 문서 계약, gap·질문 재발은 로드맵 갱신.
- **4차 교훈 선제 반영**: realStore 위임을 T5 소유에 명시 포함(배선 사고 재발 방지).
- 플레이스홀더 없음. Consumes/Produces 시그니처 일치.
- 동시 실행 태스크 파일 공유 없음(T5가 등록 파생 전부 흡수).
