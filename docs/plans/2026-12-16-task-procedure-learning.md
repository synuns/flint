# 2026-12-16 반복 과업 절차 학습 — task procedure learning

상태: active

## 설계

### 배경

반복 과업을 자동 감지해 knowledge(procedure)로 적립하고, 같은 과업 재개 시
제시하는 루프. 실사용 효용이 낮다는 관측의 3원인 — 시점(세션 시작 주입),
내용(사건 요약 중심), 증명(효용 미측정) — 중 **시점**(과업 시작 제시)과
**내용**(절차 계약)을 직접 치유한다. 증명은 effect-feedback 체계와 연동.

### 루프

```mermaid
flowchart LR
  A["state open"] --> B["정규화 해시 upsert"]
  B --> C{"instances == task_repeat_min"}
  C -- "최초 교차" --> D["pending 후보 적립<br/>source=pattern, stub"]
  C --> E["procedures echo<br/>payload.task_hash 조인"]
  E --> F["절차 재사용"]
  D --> G["에이전트 절차 작성<br/>trigger/steps/guards"]
  G --> H["approve 승격"]
  H --> E
  E --> I["회상 계상<br/>last_recalled_at"]
  I --> J["감쇠·대사·effect-feedback"]
```

1. `flint state open --task T` → 정규화 해시로 work_state upsert(기존).
2. 같은 state_hash 인스턴스 수가 `task_repeat_min`(기본 3)에 **최초 도달**하면
   pending 후보를 자동 적립한다 — source=pattern·claim=procedure·payload.stub=true,
   증거(인스턴스 수+토픽 패턴) 첨부. gap 채널의 자동 적립 전례 준용.
3. 에이전트는 응답의 recurrence 신호를 보고 세션 종료 write에서 절차 본문을
   적립한다(신규 행 — stub 후보는 pending 검수에서 만료).
4. 다음 open: `payload.task_hash` 조인으로 active procedure를 echo해 재사용.
5. echo는 회상으로 계상(last_recalled_at·recall_events) — 감쇠·recall-audit·
   effect-feedback와 자동 정합.

### 절차 내용 계약 (procedure payload)

- `trigger` — 언제 이 절차를 쓰는가
- `steps` — 무엇을, 어떤 순서로 하는가(최소 단계)
- `guards` — 무엇을 피하는가(이전 실패·주의)

claim=procedure write는 이 3키 존재를 검증받는다(`payload.stub=true` 후보는
면제 — 기계 후보는 본문이 없다). "도움되는 지식"의 형태를 게이트로 강제한다.

### 근거와 선행 사례

- **CBR 4R**(Aamodt·Plaza 1994) — echo=retrieve·재사용=reuse·supersede=revise·
  approve=retain. 루프의 이론적 원형.
- **Voyager skill library**(2023) — 검증 게이트 통과 스킬만 축적·재사용.
  "승격된 것만 echo"와 동형.
- **Reflexion**(2023) — 기계 지명+에이전트 증류 분업의 근거.
- **보생학습체계 CLS**(McClelland 1995) — pending(빠른 적립)→approve(느린 통합)은
  해마·신피질 분업과 동형. 2트랙의 이론적 뿌리.
- **Anthropic 에이전트 메모리 권장** — 기존 기억 갱신 우선·추가 최소(쓰기 3계층과
  일치), memory+compaction 조합.
- **ECC(Everything Claude Code) instincts** — 신뢰도 게이트·주입 상한·만료·
  클러스터화가 동형. flint 차별점: 세션 시작 일괄 주입이 아닌 **과업 open 시점
  echo**(시점 정확도 우위).
- **실패 모드 방어 매핑** — 지속 재작성 부패→append-only+supersede, 회상 후
  오용→절차 계약(trigger/steps/guards), 쓰레기 축적→pending 만료, 장수 악화→
  감쇠+recall-audit.

### 2트랙 로드맵 (비-스코프)

- **Track A 명시 회로** — 본 플랜이 첫 회로. 이후 유형별 회로는 retrospect
  소스 레지스트리 관례로 확장.
- **Track B 암묵 지명** — 회상 실패(gap 일반화)·리다이렉트·질문 재발·경로
  발산(pattern.go 부활)·탐색 이정표 신호가 pending 후보를 **지명**한다.
  게이트·대사는 Track A와 공유 — 지명만 넓히고 증명은 그대로.
- **효용 증명** — echo 적중률·procedure 회상률을 effect-feedback으로 관측,
  다음 회로 투자는 지표가 결정.

### Ruling

- 자동 적립은 `instances == task_repeat_min` 교차 순간 1회 + content_hash
  중복 방어 — 매 open 재적립 방지.
- 매칭은 해시 조인만(유사도·임베딩 없음) — 결정론적·테스트 가능·오탐 회피.
- echo만 회상 계상, hot 힌트는 계상 안 함(주입마다 회상이면 감쇠 불능).
- state open 철학 준수 — echo·적립 실패는 응답 필드 생략/무시, exit 불변.
- `task_repeat_min=-1` 끔(int-neg 관례).

### 플랜 정정 (코디네이터 — 대항 평가 실증 반영)

- **스키마 정정**: v12 이후 knowledge에 recall_score·last_recalled_at 컬럼
  부재(lib/db/admin.go:516 DROP, 회상 이력은 recall_events·점수는 파생).
  T2의 절차 정렬은 id DESC, 회상 계상은 recall_events 적립만.
- **교차 판정 정정**: 발화 조건은 "신규 open 행 생성(status=="open") &&
  instances==임계" — noop/updated 재오픈은 행을 만들지 않으므로 재발화 없음.
- **중복 방어 강화**: 후보 해시 입력은 topic+task_hash+confidence로 고정
  (evidence 제외 — 지식 축적에 따라 해시가 변하는 것을 차단), lookupHash
  사전 확인 후 skip(gap 관례 write.go:235·272).
- **신뢰도 클램프**: source=pattern의 명시 confidence는 min(값, 0.79) —
  0.8 이상 직행 active로 승격 게이트를 우회하는 것을 차단.
- **stub 승격 게이트(T9)**: payload.stub==true 후보의 approve는 거부 —
  본문 없는 절차의 active echo 진입 차단.
- **계약 스코프 정정(T12 실증)**: 절차 계약(trigger/steps/guards) 검증은
  source=pattern 채널에만 적용 — retrospect(v1400 apply-vol·runbook 파생)
  등 기존 절차 write 경로는 3키가 없어도 거부하지 않는다(실DB 회귀
  TestRealDBV1400ApplyVol로 확인). 계약의 본래 목적은 신규 에이전트 절차의
  품질 게이트이지 레거시 흐름의 차단이 아니다.
- **계상 쿨다운**: 동일 knowledge_id의 recall_events 적립은 24시간 내
  1회 — open마다 계상해 지표·감쇠를 오염시키는 것을 차단.

---

## 플랜

**Goal:** 반복 과업 감지→procedure pending 적립→승격→state open echo 재사용 루프
**Architecture:** 기존 이음새 확장 — thresholds 3키·db 조회 5종·write 소스 pattern·state open 응답 확장·hot 힌트
**Tech stack:** Go, Postgres(Doltgres) SQL, wire seams·선택적 인터페이스 관례
**Spec path:** 본 파일 설계 절
**Detail:** tests
**Target-min:** 6

**Global constraints:**
- 테스트 `go test ./...`. slow 실DB 테스트는 `internal/testengine.Scratch(t)` 하네스(autotune_shadow_real_test.go 패턴), 합성 데모 데이터만.
- 코드 주석 금지(저장소 규칙).
- 임계값은 thresholds.go 기본값+meta 오버라이드만.
- 응답·주입 확장은 필드 추가만(기존 소비자 후방호환).
- SQL 매개변수화만($N 바인딩).
- 예시·픽스처에 개인 데이터 금지 — 합성 데모만.

### 파일 구조

- `lib/store/thresholds.go` — 임계값 3종 등록
- `lib/db/taskrecurrence.go` — 인스턴스 수·절차 매칭·회상 계상·세션 해시
- `lib/db/pattern.go` — 토픽 패턴 근거(기존 미사용 부활)
- `lib/knowledge/write.go` — source=pattern·절차 계약 검증·후보 적립
- `lib/knowledge/state_cmd.go` — echo·자동 적립 트리거
- `lib/knowledge/hot.go` — 스냅샷 라인 절차 힌트
- 문서 4종(SKILL.md·contracts/cli.md·TUNING.md·METRICS.md)

```mermaid
flowchart LR
  T1["thresholds"]
  T2["db 조회"]
  T3["pattern 근거"]
  T4["write pattern"]
  T5["state echo"]
  T6["hot 힌트"]
  T7["통합 slow"]
  T8["문서"]
  T9["approve 게이트"]
  T10["스키마 v23"]
  %% taskgraph
  T2 --> T7
  T3 --> T7
  T4 --> T7
  T5 --> T7
  T6 --> T7
  T9 --> T7
  T10 --> T7
```

```mermaid
%% schedule
gantt
  title Predicted schedule (mm:ss)
  dateFormat X
  axisFormat %M:%S
  section lane 1
  T1 임계값 3종 :t1, 0, 102s
  T7 통합 루프 :t7, 102, 102s
  section lane 2
  T2 db 반복 조회 5종 :t2, 0, 102s
  T12 파생 문서·brief 경로 편입 :t12, 102, 102s
  section lane 3
  T3 토픽 패턴 근거 :t3, 0, 102s
  T13 스키마 버전 기대치 갱신 :t13, 102, 102s
  section lane 4
  T4 write source=pattern :t4, 0, 102s
  T14 v23 테스트 파일 편입 :t14, 102, 102s
  section lane 5
  T5 state open echo·자동 적립 :t5, 0, 102s
  T15 dump jsonb 리터럴 수리 편입 :t15, 102, 102s
  section lane 6
  T6 hot 힌트 :t6, 0, 102s
  T16 ops·wire 게이트 수리 편입 :t16, 102, 102s
  section lane 7
  T8 문서 4종 :t8, 0, 102s
  section lane 8
  T9 approve stub 게이트 :t9, 0, 102s
  section lane 9
  T10 스키마 v23 payload 컬럼 :t10, 0, 102s
  section lane 10
  T11 게이트 파생 파일 편입 :t11, 0, 102s
```

critical path: T2 → T7 (3.4 min) · peak width 10 · predicted build 3.4 min · predicted total ≈ 6.9 min (target ✗ 6.0)

### T1 임계값 3종 · Complexity 1 (O-1) · Est. context 20k

**Owns:** lib/store/thresholds.go, lib/store/thresholds_test.go
**Components:** 1 · **LOC owned:** 25 · **Tests:** fast · **Kind:** mechanical · **Model:** haiku
**Est. time:** 1.5 min
**Produces:** Thresholds.TaskRepeatMin int · Thresholds.PatternConfidence float64 · Thresholds.StateEchoMax int — meta행 task_repeat_min=3(int-neg)·pattern_confidence=0.6(ratio)·state_echo_max=3(count), 그룹 state/write/hot 배치는 인접 키 관례
**Review Focus:** `TestTaskLearnThresholds`: 기본값 3·0.6·3, meta 키 3종 존재·오버라이드 가능(int-neg은 -1 허용)
**Test code (verbatim):**
```go
func TestTaskLearnThresholds(t *testing.T) {
	th := store.DefaultThresholds()
	if th.TaskRepeatMin != 3 || th.PatternConfidence != 0.6 || th.StateEchoMax != 3 {
		t.Fatalf("기본값 불일치: %+v", th)
	}
}
```
**Steps:** 1 실패 테스트, 2 FAIL 확인, 3 등록, 4 PASS
**Probe entry:** call=DefaultThresholds

### T2 db 반복 조회 5종 · Complexity 3 (O-1) · Est. context 30k

**Owns:** lib/db/taskrecurrence.go, lib/db/taskrecurrence_test.go
**Components:** 1 · **LOC owned:** 90 · **Tests:** slow
**Model:** sonnet · **Est. time:** 3 min
**Produces:** type ProcMatch struct{ ID int; Topic string } · (*Repo).TaskInstanceCount(ctx context.Context, stateHash string) (int, error) · (*Repo).ProceduresForTask(ctx context.Context, stateHash string, limit int) ([]ProcMatch, error) · (*Repo).MarkProceduresRecalled(ctx context.Context, ids []int) error · (*Repo).LatestOpenTaskHash(ctx context.Context, session string) (string, error)
**e.g.** TaskInstanceCount(ctx, WorkStateHash(NormalizeWorkTask("릴리스 게이트 확인"))) -> 3
**e.g.** ProceduresForTask(ctx, h, 3) -> [{ID:41 Topic:"릴리스 게이트 절차"}]
**e.g.** LatestOpenTaskHash(ctx, "") -> "e3b0..."
**Notes:** 인스턴스 수 = `SELECT count(*) FROM work_state WHERE state_hash=$1`. 절차 매칭 = `SELECT id, topic FROM knowledge WHERE invalid_at IS NULL AND status='active' AND claim='procedure' AND payload->>'task_hash'=$1 ORDER BY recall_score DESC LIMIT $2`(읽기 전용). MarkProceduresRecalled는 대상 행 last_recalled_at=now() 갱신+recall_events 적립(active만). LatestOpenTaskHash는 session 빈 문자열이면 전체 최신 open.
**Review Focus:** `TestTaskRecurrenceQueries`: open→resolve 3회 후 인스턴스 3, payload.task_hash 조인으로 active만 매칭(pending·invalid 제외), MarkProceduresRecalled 후 last_recalled_at 갱신
**Steps:** 1 Scratch 하네스 실패 테스트, 2 FAIL, 3 구현, 4 PASS
**Probe entry:** call=TaskInstanceCount · call=ProceduresForTask

### T3 토픽 패턴 근거 · Complexity 2 (O-1) · Est. context 24k

**Owns:** lib/db/pattern.go, lib/db/pattern_test.go
**Components:** 1 · **LOC owned:** 35 · **Tests:** slow
**Model:** sonnet · **Est. time:** 1.5 min
**Produces:** (*Repo).PatternEvidence(ctx context.Context, task string) []string — PatternCandidates(기존 메서드, lib/db/pattern.go) 결과 중 정규화 task와 단어 1개 이상 공유 토픽을 "kind:topic" 문자열로 최대 3건
**e.g.** PatternEvidence(ctx, "fix demo parser off by one") -> ["repeat-success:demo parser off-by-one"]
**Review Focus:** `TestPatternEvidence`: 단어 미공유 토픽 제외, 3건 상한, 빈 결과 시 nil
**Steps:** 1 실패 테스트, 2 FAIL, 3 구현, 4 PASS
**Probe entry:** call=PatternEvidence

### T4 write source=pattern · Complexity 4 (O-1) · Est. context 36k

**Owns:** lib/knowledge/write.go, lib/knowledge/write_pattern_test.go
**Components:** 1 · **LOC owned:** 110 · **Tests:** fast
**Model:** sonnet · **Est. time:** 3 min
**Consumes:** Thresholds.PatternConfidence (T1) · LatestOpenTaskHash (T2)
**Produces:** sourceRegistry "pattern" 등록(기본 confidence=PatternConfidence·태그 "pattern" 부착·payload.task_hash 부재 시 LatestOpenTaskHash가 session_label 우선 부착) · validateProcedureContract(rec map[string]any) error · LandPatternCandidate(ctx context.Context, st wire.Store, rec map[string]any) (int, error)
**e.g.** LandPatternCandidate(ctx, st, map[string]any{"task":"릴리스 게이트 확인","task_hash":"e3b0","instances":3,"evidence":[]}) -> 77 (pending)
**Notes:** LandPatternCandidate — topic "절차 후보: <task 40런>", payload{claim:procedure, stub:true, task_hash, evidence{instances,topics}}, source=pattern, confidence=PatternConfidence. validateProcedureContract — claim=procedure && payload.stub!=true일 때 trigger·steps·guards 키 존재 검사(위반 시 exit 3 검증 오류).
**Review Focus:** `TestValidateProcedureContract`: 3키 충족 통과·stub 통과·미충족 거부. `TestPatternSourceDefaults`: 기본 confidence 0.6·태그 pattern·task_hash 자동 부착(fake)
**Test code (verbatim):**
```go
func TestValidateProcedureContract(t *testing.T) {
	ok := map[string]any{"claim": "procedure", "trigger": "릴리스 전", "steps": "게이트 확인", "guards": "서명 누락 주의"}
	if err := validateProcedureContract(ok); err != nil {
		t.Fatalf("충족 계약 거부: %v", err)
	}
	if err := validateProcedureContract(map[string]any{"claim": "procedure", "stub": true}); err != nil {
		t.Fatalf("stub 후보 거부: %v", err)
	}
	if err := validateProcedureContract(map[string]any{"claim": "procedure"}); err == nil {
		t.Fatal("계약 미충족 통과")
	}
}
```
**Steps:** 1 실패 테스트, 2 FAIL, 3 구현, 4 PASS

### T5 state open echo·자동 적립 · Complexity 4 (O-1) · Est. context 38k

**Owns:** lib/knowledge/state_cmd.go, lib/knowledge/state_echo_test.go
**Components:** 1 · **LOC owned:** 130 · **Tests:** fast
**Model:** sonnet · **Est. time:** 3 min
**Consumes:** TaskInstanceCount (T2) · ProceduresForTask (T2) · MarkProceduresRecalled (T2) · PatternEvidence (T3) · LandPatternCandidate (T4) · Thresholds.TaskRepeatMin (T1) · Thresholds.StateEchoMax (T1)
**Produces:** stateOpen 응답 확장 — {"id":N,"status":S,"instances":C,"procedures":[{"id":K,"topic":T}...]} · 자동 적립 트리거(패키지 fn 변수 landPatternCandidate=LandPatternCandidate, 테스트 주입) · taskEchoStore 선택적 인터페이스(부재 시 기존 응답 그대로)
**e.g.** 응답 `{"id":12,"status":"noop","instances":3,"procedures":[]}` — 임계 교차·절차 없음 → landPatternCandidate 1회 호출
**Notes:** instances==TaskRepeatMin(>0) && procedures 빈 때 fn 변수 호출 1회, 실패 무시. echo 성공 시 MarkProceduresRecalled(ids) 호출. echo·카운트 조회 실패 시 해당 필드 생략·exit 0 보존. procedures 상한 StateEchoMax.
**Review Focus:** `TestStateOpenEcho`: 임계 미달(2)은 land 미호출, 조회 에러 시 기존 응답만, echo 후 회상 계상 호출 1회
**Steps:** 1 fake store+fn 변수 실패 테스트, 2 FAIL, 3 구현, 4 PASS
**Probe entry:** call=RunState · call=RunWrite

### T6 hot 힌트 · Complexity 2 (O-1) · Est. context 24k

**Owns:** lib/knowledge/hot.go, lib/knowledge/hot_hint_test.go
**Components:** 1 · **LOC owned:** 40 · **Tests:** fast
**Model:** sonnet · **Est. time:** 1.5 min
**Consumes:** ProceduresForTask (T2) · Thresholds.StateEchoMax (T1)
**Produces:** hot의 work_state 스냅샷 라인에 매칭 active procedure 있을 때 " procedure=#K"(쉼표 구분, 최대 StateEchoMax) 접두 — 읽기 전용(회상 계상 없음)
**Review Focus:** `TestHotHintSuffix`: 매칭 시 접두 존재, 무매칭 시 라인 불변
**Steps:** 1 실패 테스트, 2 FAIL, 3 구현, 4 PASS

### T7 통합 루프 · Complexity 4 (O-1) · Est. context 32k

**Owns:** lib/knowledge/pattern_loop_test.go
**Components:** 1 · **LOC owned:** 80 · **Tests:** slow
**Model:** sonnet · **Est. time:** 2.5 min
**Consumes:** T2·T3·T4·T5·T6 실구현
**Produces:** TestPatternLoopEndToEnd — 합성 데모 시나리오 통합 검증
**Notes:** 시나리오: open→resolve 2회 → 3차 open(신규 행)에서 instances=3·stub 후보 pending 적립·응답 procedures 빈 → noop 재오픈에서 재발화 없음 → trigger/steps/guards 갖춘 절차 write(source=pattern, task_hash 명시) → approve → 4차 open에서 echo에 active procedure·recall_events 계상 1건(24h 쿨다운 — 재오픈 시 미계상)·hot 라인에 procedure=#K 접두 → stub 후보 approve는 exit 3 거부.
**Review Focus:** `TestPatternLoopEndToEnd` 전 시나리오, 계약 미충족 write는 exit 3, stub approve 거부, noop 재발화 없음, 계상 쿨다운
**Steps:** 1 Scratch 하네스 시나리오 테스트, 2 FAIL, 3 누락분 수통, 4 PASS

### T8 문서 4종 · Complexity 2 (O-1) · Est. context 26k

**Owns:** flint-plugin/skills/flint/SKILL.md, docs/contracts/cli.md, docs/TUNING.md, docs/METRICS.md
**Components:** 1 · **LOC owned:** 140 · **Tests:** fast
**Model:** sonnet · **Est. time:** 2.5 min
**Produces:** SKILL.md "반복 과업 절차화 — source=pattern" 절(응답 instances/procedures 해석·stub 후보는 절차 작성 후 만료·실절차 write 계약 trigger/steps/guards·제목 버전 표기 생략) · contracts/cli.md state open 응답 스키마·pattern 소스·exit 불변 · TUNING.md 키 3종 표행 · METRICS.md echo=회상 계상(Tier1 회상 지표 합류)
**Review Focus:** `make ci` 통과(doclint·check_personal), 계약 문서와 구현 정합
**Steps:** 1 문서 갱신, 2 make ci, 3 PASS

### T9 approve stub 게이트 · Complexity 2 (O-1) · Est. context 24k

**Owns:** lib/knowledge/approve.go, lib/knowledge/approve_pattern_test.go
**Components:** 1 · **LOC owned:** 40 · **Tests:** fast
**Model:** sonnet · **Est. time:** 1.5 min
**Produces:** approve 경로의 stub 게이트 — 대상 pending 행의 payload.stub==true면 승격 거부(exit 3, {"error":"stub_procedure","id":N}), 일반 행 승격 불변
**Review Focus:** `TestApproveRejectsStub`: stub 후보 approve → exit 3·상태 pending 유지, 일반 pending 행은 기존 승격 동작 불변
**Steps:** 1 실패 테스트, 2 FAIL, 3 구현, 4 PASS

### T10 스키마 v23 payload 컬럼 · Complexity 2 (O-1) · Est. context 26k

**Owns:** lib/db/admin.go, lib/db/schema_gates.go, lib/db/admin_v23_test.go
**Components:** 1 · **LOC owned:** 30 · **Tests:** slow
**Model:** sonnet · **Est. time:** 1.5 min
**Produces:** EnsureSchemaV23 — knowledge에 payload jsonb NOT NULL DEFAULT '{}' 컬럼 추가(ALTER TABLE ... IF NOT EXISTS, 기존 게이트 관례 준용·게이트 체인 등록)
**Review Focus:** `TestSchemaV23PayloadColumn`: v23 적용 후 payload 컬럼 존재·기존 행 기본 '{}'·재실행 멱등
**Steps:** 1 Scratch 하네스 실패 테스트, 2 FAIL, 3 구현, 4 PASS

### T11 게이트 파생 파일 편입 · Complexity 1 (O-1) · Est. context 20k

**Owns:** lib/knowledge/source_vocab_test.go, lib/knowledge/pipeline.go, lib/knowledge/pipeline_test.go, lib/knowledge/fake_parity_test.go
**Components:** 1 · **LOC owned:** 15 · **Tests:** fast
**Model:** sonnet
**Est. time:** 1.5 min
**Consumes:** T4·T5·T6 실구현(테스트가 그 코드 실행)
**Produces:** 게이트 파생 편집 4파일의 검증·커밋 편입 — 이미 적용된 편집(source 어휘 스냅숏·pipeline matrix·fake 패리티 단언)이 T2 착지 후 실트리에서 통과하는지 확인, 파손 시 이 4파일 범위 내서만 수리
**Review Focus:** `go test ./lib/knowledge` 전체 PASS(실트리, overlay 없음)
**Steps:** 1 실트리 테스트 실행, 2 실패 시 4파일 내 수리, 3 PASS
**Notes:** T2 미착지 시 착수 금지 — db.ProcMatch 의존 컴파일 오류가 진짜 실패를 가린다.

### T12 파생 문서·brief 경로 편입 · Complexity 1 (O-1) · Est. context 22k

**Owns:** lib/knowledge/brief.go, docs/RUNBOOK.md, docs/plans/README.md, docs/plans/2026-12-16-task-procedure-learning.md
**Components:** 1 · **LOC owned:** 15 · **Tests:** fast
**Model:** sonnet
**Est. time:** 1.5 min
**Produces:** ① brief.go briefWorkStateLines의 hotSnapshotLines 호출에 hotProcedureHints(ctx, st) 인자 부착(RunHot 경로와 정합) ② T8이 편집한 docs/RUNBOOK.md pattern 행·docs/plans/README.md 색인 행 검증 ③ 플랜 문서 Status 헤더 유지·플랜 문서 커밋 편입(태스크 블록 바이트 불변)
**Review Focus:** brief 경로 힌트 부착 후 `go test ./lib/knowledge` PASS, make ci의 문서 게이트 전부 녹색
**Steps:** 1 brief.go 인자 부착, 2 테스트·make ci, 3 PASS
**Notes:** T2 미착지 시 착수 금지. 플랜 문서 편집은 Status 헤더 이외 금지.

### T13 스키마 버전 기대치 갱신 · Complexity 1 (O-1) · Est. context 18k

**Owns:** lib/db/admin_test.go
**Components:** 1 · **LOC owned:** 5 · **Tests:** fast
**Kind:** mechanical · **Model:** haiku
**Est. time:** 1.5 min
**Produces:** TestFreshSchemaUntouched의 schema_version 기대치 22 → 23 갱신(T10 v23 게이트 파생)
**Review Focus:** `TestFreshSchemaUntouched`: 기대치 23으로 녹색
**Test code (verbatim):**
```go
func TestFreshSchemaVersion23(t *testing.T) {
	if v := freshSchemaVersion(); v != 23 {
		t.Fatalf("fresh schema_version = %d, want 23", v)
	}
}
```
**Steps:** 1 기존 기대치 위치 확인(admin_test.go 근방), 2 22→23 갱신, 3 go test ./lib/db -run TestFreshSchema 통과

### T14 v23 테스트 파일 편입 · Complexity 1 (O-1) · Est. context 18k

**Owns:** lib/db/admin_payload_v23_test.go
**Components:** 1 · **LOC owned:** 5 · **Tests:** slow
**Model:** sonnet
**Est. time:** 1.5 min
**Produces:** T10이 작성한 admin_payload_v23_test.go의 소유·검증 편입 — 파일명은 admin_v[0-9]*_test.go glob 잔여 금지 게이트와 충돌하므로 현명 그대로 확정(코디네이터 룰링)
**Review Focus:** `TestSchemaV23PayloadColumn` PASS, `TestAdminVersionsCountInvariant` PASS(glob 정합), 파일 내용 불변
**Steps:** 1 두 테스트 실행, 2 PASS 확인, 3 보고

### T15 dump jsonb 리터럴 수리 편입 · Complexity 2 (O-1) · Est. context 22k

**Owns:** lib/backup/dump.go, lib/backup/dump_test.go
**Components:** 1 · **LOC owned:** 30 · **Tests:** fast
**Model:** sonnet
**Est. time:** 1.5 min
**Produces:** sqlLit의 map[string]any/[]any → json.Marshal 문자열 리터럴 처리(fixer-opus 수리분 편입 — v23 payload jsonb가 pgx Rows.Values()로 map 디코딩되며 %v 폴백이 map[] 리터럴을 INSERT에 찍던 42601 회귀 수리)
**Review Focus:** `TestSQLLiteral` jsonb 케이스 3종 — 수리 전 map[] 실패 확인됨, lib/backup ok·tests/regression ok(14.4s·24.7s)
**Steps:** 1 fixer 검증 완료 상태 편입, 2 커밋

### T16 ops·wire 게이트 수리 편입 · Complexity 1 (O-1) · Est. context 20k

**Owns:** lib/ops/report.go, lib/wire/threshold_meta_test.go
**Components:** 1 · **LOC owned:** 10 · **Tests:** fast
**Model:** sonnet
**Est. time:** 1 min
**Produces:** ① ReportDay.DupPattern 필드+buildDailyFlatFields "dup_pattern" setter(dup_* 관례) ② frozenThresholdKeys 3키 삽입(73→76) — fixer 수리분 편입
**Review Focus:** `TestReportCountersDerived`·`TestThresholdRegistrySingleSource` 녹색, go test ./lib/... 24패키지 ok
**Steps:** 1 fixer 검증 완료분 편입, 2 커밋

### Review Focus

- lib/store (library·state): 기본값·meta 키 정합, int-neg 오버라이드.
- lib/db (library·encoding·state): SQL 매개변수화, jsonb 접근, 회상 계상은 active만.
- lib/knowledge (CLI·protocol·state·encoding): 응답 후방호환(기존 필드 보존), 실패 전파 금지(state 무조건 기록 철학), 중복 적립 1회, 상한 StateEchoMax, stub 면제는 LandPatternCandidate 경로만.
- docs (file): 개인 데이터 부재, 계약 정합.

### Self-review

- 커버리지: 설계 5단계 루프가 T2·T4·T5·T7에, 계약이 T4·T8에, 2트랙 로드맵은 비-스코프 명시.
- 플레이스홀더 없음. Consumes/Produces 대소문자·시그니처 일치.
- 동시 실행 가능 태스크 간 파일 공유 없음(T2/T3은 lib/db 내 별 파일).
- 임계 초과 태스크 없음(최대 T5 130 LOC·3분).
