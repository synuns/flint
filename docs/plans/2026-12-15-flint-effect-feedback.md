# flint 실효체감 프로그램 (effect-feedback) — 설계·계획

상태: active

- 날짜: 2026-12-15 · 오케스트레이터: AI(개발 루프 자율 진행 사전 승권)
- 분류: 트랙 1·2 bounded / 트랙 3 architectural — 순서 사용자 지정(1→2→3)
- 관련: docs/METRICS.md · plans/2026-12-07-flint-memory-quality.md(used 원천) · plans/2026-12-10-flint-recall-utility.md(M4a) · archive 2026-11-24-flint-eval-framework.md(비-LLM)

## 0. 배경

"에이전트가 flint로 더 똑똑하게 일하는지 만든 사람도 파악할 수 없다" = 세 겹 부족: **분자 부재**(회수가 결정에 쓰인 사건 미축적) · **인과 계기 부재**(통제 비교 없음) · **체감 표면 부재**(이득이 낭비의 부재로만 나타남). 승계: 비-LLM 결정론 판정 · 외부 벤치 기각 · §13 비간섭 · §5.4(실측 숫자 문서 인용 금지).

## 1. 트랙 1 — used 계기 완성 (bounded)

이미 존재: session-end stdin `{"used_knowledge":[id,...]}` → `knowledge_reads kind='used'`(`lib/knowledge/done.go`)·rollup `used_pct`(num=used · den=hot, `lib/db/rollup.go`). 부족 3가지:

1. **report 지표** — `EffectOutput` windowed `used_pct`. 공식 rollup과 동일(버림 정수 · 0분모 0 · report --days 창). 시임 `collectHotReadChain` 미러.
2. **SKILL.md 계약** — 종료 규칙에 "세션 결정에 실제 사용한 회수 id를 session-end used_knowledge 배열로 태그". id만 전달(§4). 스킬 사용법 안내는 기존 "작업 전 read"와 같은 층위.
3. **METRICS.md** — G8 행(회수 사용·self-report·Tier 2)·§4 정의·§7 kind `used`·rollup 키 문서화. doclint 통과까지.

## 2. 트랙 2 — retrospect --recurrence (bounded)

lesson 기록 전후 동일 실수 패턴 git 재발 비교 — 같은 타임라인 안의 준인과. 결과 로컬 소비만.

1. **날짜 보존** — `ParseGitLog`가 이미 읽는 `%as`(fields[1])를 버리지 않고 `SourcedItem.Date` 추가(선택 필드).
2. **--recurrence** — 등록 소스 git log 스캔, origin 접두 `retrospect:git:` active lesson마다 ingested_at 전/후 분할, `BigramDiceMultiset`(기존) ≥ min_dice 매칭. 판정: blocked(후 재발 0·관측창 ≥ min_days) / recurred(≥1) / insufficient(관측창 미달). dry-run 관례 JSONL+트레일러. 읽기 전용.
3. **thresholds** — `retrospect_recurrence_min_dice`(0.45)·`retrospect_recurrence_min_days`(30) + TUNING §2에 기존 retrospect 2키 포함 등재.

에러: git 실패 소스 스킵(§13) · 미등록 안내 exit 3. 테스트: 임시 합성 git 저장소로 3판정·dice 경계. 기각: LLM judge · 외부 벤치 · A/B 상품화(§13 침범).

## 3. 트랙 3 — 결정론 e2e 벤치마크 (architectural)

다세션 시나리오 조건별 구동 — 과제 해결·비용 변화 측정. 스크립트 에이전트(LLM judge 기각). "floor, not ceiling" 라벨 의무.

1. **코퍼스** — `data/bench_corpus.jsonl`(합성·버전 필드). S1 기록 → S2 과제(질의·갱신·동일 재기록·폐기 지식 회수). recall_ground 관례 승계.
2. **조건 3종** — flint(전체 파이프라인) / naive(store 직접 삽입 — dedup·큐레이션 우회) / none(빈 DB). 운영 코드에 벤치용 분기 없음.
3. **드라이버·판정** — `flint bench` · `cli.Run` 인프로세스 · 격리 엔진 DSN · 옵스-DSN 오가드. 판정 M4a exact-match: 해결률(정답 id 집합)·재발견 차단·주입 bytes·vault 행 수·stale 회수.
4. **산출** — JSON + --text 표 + docs/BENCHMARK.md(방법론·숫자 없음). README 별도 승인. 빌드: `make bench` 수동(make ci 미편입). 테스트: 코퍼스 정합·판정 결정론·옵스 가드·조건 위계 sanity.

## 4. Ruling

- Ruling: 오케스트레이터 AI — 사전 승권.
- Ruling: 판정 = 스크립트 에이전트 결정론 — repo 결정 준수.
- Ruling: make bench 수동 — 게이트 최소 원칙.
- Ruling: README·게시 게재 별도 승인 — 발행물 사용자 허불제.

---

## 5. 플랜 — taskgraph

**Goal:** §1~§3을 10태스크로 빌드. **Architecture·Tech:** 기존 lib 구조 승계(ops·knowledge·store·cli·data) · Go · 격리 testengine · 합성 JSONL. **Spec:** 이 파일 §1~§3. **Detail:** tests · **Target-min:** 25

**Global constraints:** 빠른 테스트 `go test ./pkg -count=1` · slow는 FLINT_TEST_DSN + `make test-up` 후만. 주석 금지. gofmt·vet·archlint·doclint(`make ci` 패리티). 문서 한국어. 운영 DB 금지 — 옵스 가드 후 격리 엔진만. 실측 숫자 문서 인용 금지.

```mermaid
flowchart LR
  T1[report used_pct]
  T2[SKILL.md 라인]
  T3[METRICS.md 동기화]
  T4[ParseGitLog 날짜]
  T5[thresholds+TUNING]
  T6[recurrence 흐름]
  T7[벤치 코퍼스]
  T8[조건 러너]
  T9[판정·출력]
  T10[와이어링·문서]
  %% taskgraph
  T4 --> T6
  T5 --> T6
  T7 --> T8
  T8 --> T9
```

**파일 구조:** lib/ops/report.go · flint-plugin/skills/flint/SKILL.md + internal/doclint/skill_contract_test.go · docs/METRICS.md · lib/knowledge/retrospect_git.go · lib/store/thresholds.go + docs/TUNING.md · lib/knowledge/retrospect_cmd.go · data/bench_corpus.jsonl + data/embed.go · lib/cli/bench_runner.go · lib/cli/bench_judge.go · lib/cli/bench.go + docs/contracts/cli.md + Makefile + docs/BENCHMARK.md.

### T1 report used_pct · Complexity 3 (O-2) · Est. context 22k
**Owns:** lib/ops/report.go, lib/ops/report_test.go
**Components:** 1 · **LOC owned:** 60 · **Tests:** fast · **Model:** sonnet · **Est. time:** 2 min
**Produces:** `collectUsedPct(rows []RecallRow) int` · `EffectOutput.UsedPct int`(json `used_pct`)
e.g. rows(used 3 · hot 12) -> 25 · e.g. rows(hot 0) -> 0 · e.g. rows(used 1 · hot 3) -> 33
**Review Focus:** `TestCollectUsedPctFloor` 1/3→33 · `TestCollectUsedPctZeroDen` →0 · `TestReportEffectHasUsedPct` JSON 키
**Test code (verbatim):**
```go
func TestCollectUsedPctFloor(t *testing.T) {
	if got := collectUsedPct([]RecallRow{{Kind: "hot"}, {Kind: "hot"}, {Kind: "hot"}, {Kind: "used"}}); got != 33 {
		t.Fatalf("got %d", got)
	}
}

func TestCollectUsedPctZeroDen(t *testing.T) {
	if got := collectUsedPct(nil); got != 0 {
		t.Fatalf("got %d", got)
	}
}
```
**Steps:** 1 실패 테스트 · 2 FAIL · 3 collectHotReadChain 시임 미러 · 4 PASS · 5 EffectOutput 필드·JSON 접속
**Notes:** 공식 = rollup과 동일 — report가 정밀원.

### T2 SKILL.md 계약 라인 · Complexity 1 (O-4) · Est. context 24k
**Owns:** flint-plugin/skills/flint/SKILL.md, internal/doclint/skill_contract_test.go(신규)
**Components:** 1 · **LOC owned:** 15 · **Tests:** fast · **Kind:** mechanical · **Model:** haiku · **Est. time:** 1.5 min
**Produces:** SKILL.md 종료 규칙에 used_knowledge 태그 계약 + doclint 검증
**Review Focus:** `TestSkillMentionsUsedKnowledge`
**Test code (verbatim):**
```go
func TestSkillMentionsUsedKnowledge(t *testing.T) {
	b, err := os.ReadFile("../../flint-plugin/skills/flint/SKILL.md")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), "used_knowledge") {
		t.Fatal("계약 누락")
	}
}
```
**Steps:** 1 테스트 · 2 FAIL · 3 종료 규칙에 "세션 결정에 실제 사용한 회수 id를 session-end stdin used_knowledge 배열로 태그" · 4 PASS
**Notes:** id만 전달(§4).

### T3 METRICS.md 동기화 · Complexity 2 (O-4) · Est. context 27k
**Owns:** docs/METRICS.md
**Components:** 1 · **LOC owned:** 30 · **Tests:** fast · **Kind:** mechanical · **Model:** haiku · **Est. time:** 1.5 min
**Consumes:** `EffectOutput.UsedPct`(T1 — 문서 기술)
**Produces:** G8 GSM 행 · §4 정의 · §7 kind `used` 갱신 · §4.9 rollup 키 문서화
**Review Focus:** doclint `TestMetricsRegistrySync` PASS · G8 행 존재
**Test code (verbatim):** 기존 doclint 통과가 계약 — `go test ./internal/doclint/ -count=1`
**Steps:** 1 G8 행(self-report·Tier 2 인과 서술 금지) · 2 §4 정의(T1 공식) · 3 §7 kind에 used · 4 doclint PASS

### T4 ParseGitLog 날짜 보존 · Complexity 2 (O-2) · Est. context 20k
**Owns:** lib/knowledge/retrospect_git.go, lib/knowledge/retrospect_git_test.go, lib/knowledge/retrospect_incident.go
**Components:** 1 · **LOC owned:** 25 · **Tests:** fast · **Model:** sonnet · **Est. time:** 1.5 min
**Produces:** `SourcedItem.Date string`(빈 값 허용) — ParseGitLog가 fields[1] 채움
e.g. "\x1eabc1234\x1f2026-11-01\x1ffix: demo parser\x1f본문" -> "2026-11-01" · e.g. 빈 필드 -> ""
**Review Focus:** `TestParseGitLogKeepsDate` · `TestParseGitLogEmptyDate`
**Test code (verbatim):**
```go
func TestParseGitLogKeepsDate(t *testing.T) {
	items := ParseGitLog("\x1eabc1234\x1f2026-11-01\x1ffix: demo parser off-by-one\x1f본문\n")
	if items[0].Date != "2026-11-01" {
		t.Fatalf("got %q", items[0].Date)
	}
}
```
**Steps:** 1 테스트 · 2 FAIL · 3 fields[1] 폐기 제거·필드 추가 · 4 PASS

### T5 thresholds 2종 + TUNING §2 · Complexity 2 (O-4) · Est. context 20k
**Owns:** lib/store/thresholds.go, lib/store/thresholds_test.go, docs/TUNING.md , lib/wire/threshold_meta_test.go
**Components:** 1 · **LOC owned:** 40 · **Tests:** fast · **Kind:** mechanical · **Model:** haiku · **Est. time:** 2 min
**Produces:** `RetrospectRecurrenceMinDice float64`(retrospect_recurrence_min_dice · 0.45)·`RetrospectRecurrenceMinDays int`(retrospect_recurrence_min_days · 30)·TUNING §2 retrospect 4키
e.g. 기본 로드 -> 0.45 · 30
**Review Focus:** `TestThresholdDefaultsRecurrence`
**Test code (verbatim):**
```go
func TestThresholdDefaultsRecurrence(t *testing.T) {
	th := Defaults()
	if th.RetrospectRecurrenceMinDice != 0.45 || th.RetrospectRecurrenceMinDays != 30 {
		t.Fatalf("got %v %v", th.RetrospectRecurrenceMinDice, th.RetrospectRecurrenceMinDays)
	}
}
```
**Steps:** 1 테스트 · 2 FAIL · 3 필드+meta 행+기본값 · 4 TUNING §2 4행 · 5 PASS

### T6 retrospect --recurrence · Complexity 5 (O-1) · Est. context 34k
**Owns:** lib/knowledge/retrospect_cmd.go, lib/knowledge/retrospect_recurrence_test.go(신규)
**Components:** 2 · **LOC owned:** 140 · **Tests:** fast · **Model:** sonnet · **Est. time:** 4.5 min
**Consumes:** `SourcedItem.Date`(T4) · `RetrospectRecurrenceMinDice/MinDays`(T5)
**Produces:** `runRecurrence(st *store.Store, sources []string, th Thresholds, w io.Writer) int`
e.g. 이후 동일 subject fix 1건 -> {"verdict":"recurred","after_n":1} · e.g. 이후 0건·창 40일 -> "blocked" · e.g. 창 10일 -> "insufficient"
**Review Focus:** `TestRecurrenceVerdicts`(합성 git 저장소 3판정) · `TestRecurrenceReadonly`(행 수 불변) · `TestRecurrenceGitFailSkips`
**Test code (verbatim):**
```go
func TestRecurrenceVerdicts(t *testing.T) {
	dir := t.TempDir()
	exec.Command("git", "init", dir).Run()
	commit := func(msg, dt string) {
		c := exec.Command("git", "-C", dir, "commit", "--allow-empty", "-m", msg, "--date", dt)
		c.Env = append(os.Environ(), "GIT_AUTHOR_DATE="+dt, "GIT_COMMITTER_DATE="+dt)
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("%s: %s", msg, out)
		}
	}
	commit("fix: demo parser off-by-one add test", "2026-11-01T10:00:00")
	commit("feat: demo unrelated", "2026-11-05T10:00:00")
	commit("fix: demo parser off-by-one add test", "2026-12-10T10:00:00")
	var b bytes.Buffer
	if code := runRecurrence(newTestStore(t), []string{dir}, Defaults(), &b); code != 0 || !strings.Contains(b.String(), "\"verdict\"") {
		t.Fatalf("code %d out %s", code, b.String())
	}
}
```
**Steps:** 1 테스트 · 2 FAIL · 3 --recurrence 플래그(읽기 전용 분기) · 4 lesson 조회→전/후 분할→dice 매칭→JSONL+트레일러 · 5 PASS
**Notes:** git 실패 스킵 · 미등록 exit 3 · 기록 없음.

### T7 벤치 코퍼스 · Complexity 3 (O-2) · Est. context 24k
**Owns:** data/bench_corpus.jsonl, data/embed.go, data/bench_corpus_test.go(신규)
**Components:** 1 · **LOC owned:** 90 · **Tests:** fast · **Model:** sonnet · **Est. time:** 2.5 min
**Produces:** `BenchCorpusJSONL() string` · 줄 종류 5종(s1_write{topic,summary,tags,domain,claim} · s1_approve{id} · s2_query{query,want_ids} · s2_dup{topic,summary} · s2_invalidate{subject_id,supersede})
e.g. `{"phase":"s2_query","query":"demo parser off-by-one","want_ids":[3]}` — demo/ 접두 15줄: write 4 · approve 4 · query 4 · dup 2 · invalidate 1 · 버전 "bench-1"
**Review Focus:** `TestBenchCorpusValid` · `TestBenchCorpusVersion`
**Test code (verbatim):**
```go
func TestBenchCorpusValid(t *testing.T) {
	for _, line := range strings.Split(strings.TrimSpace(BenchCorpusJSONL()), "\n") {
		var m map[string]any
		if err := json.Unmarshal([]byte(line), &m); err != nil {
			t.Fatalf("%v: %s", err, line)
		}
	}
}
```
**Steps:** 1 테스트 · 2 FAIL · 3 코퍼스 15줄(demo/ 접두·한영·claim 4종) · 4 embed · 5 PASS
**Notes:** 전부 중성 합성 — 개인 표현 금지.

### T8 조건 러너 · Complexity 6 (O-1) · Est. context 28k
**Owns:** lib/cli/bench_runner.go(신규), lib/cli/bench_runner_test.go(신규), data/bench_corpus.jsonl, data/bench_corpus_test.go, .gitignore
**Components:** 2 · **LOC owned:** 160 · **Tests:** slow · **Model:** sonnet · **Est. time:** 4.5 min
**Consumes:** `BenchCorpusJSONL() string`(T7)
**Produces:** `runConditions(dsn string, corpus string) ([]ConditionLog, error)` · `ConditionLog{Condition string, ResolvedIDs, MissedIDs [][]int64, DupBlocked, VaultRows, Bytes, StaleRecalls int}`
e.g. flint 조건 query 4중 4 해결 · naive는 DupBlocked 0·VaultRows 6 · none은 전원 Missed
**Review Focus:** `TestRunnerOpsGuard`(운영 DSN 에러) · `TestRunnerNaiveGrows`(naive vault > flint)
**Test code (verbatim):**
```go
func TestRunnerNaiveGrows(t *testing.T) {
	dsn := os.Getenv("FLINT_TEST_DSN")
	if dsn == "" {
		t.Skip("engine down")
	}
	logs, err := runConditions(dsn, BenchCorpusJSONL())
	if err != nil {
		t.Fatal(err)
	}
	var naive, flint ConditionLog
	for _, l := range logs {
		if l.Condition == "naive" {
			naive = l
		}
		if l.Condition == "flint" {
			flint = l
		}
	}
	if naive.VaultRows <= flint.VaultRows {
		t.Fatalf("naive %d flint %d", naive.VaultRows, flint.VaultRows)
	}
}
```
**Steps:** 1 slow 테스트 · 2 FAIL · 3 옵스-DSN 오가드(config engine_url 비교) · 4 flint=cli.Run 인프로세스 · naive=store 직접 삽입 · none=빈 DB · 5 PASS
**Notes:** 운영 코드 분기 없음 — 조건은 드라이버 조합.

### T9 판정·출력 · Complexity 4 (O-2) · Est. context 26k
**Owns:** lib/cli/bench_judge.go(신규), lib/cli/bench_judge_test.go(신규), lib/cli/bench_runner.go
**Components:** 1 · **LOC owned:** 110 · **Tests:** fast · **Model:** sonnet · **Est. time:** 3 min
**Consumes:** `ConditionLog`(T8 — 페이크·예시 값)
**Produces:** `judgeBench(logs []ConditionLog) BenchResult` · `renderBench(r BenchResult, text bool, w io.Writer)` · `BenchResult{Condition string, Resolved, Total, DupBlocked, VaultRows, Bytes, StaleRecalls int}`
e.g. 해결 1·dup 2 -> {Resolved:1, DupBlocked:2} · e.g. Total 0 -> 0
**Review Focus:** `TestJudgeExactMatch`(집합 일치 — M4a 관례) · `TestJudgeZeroTotal` · `TestRenderDeterministic`
**Test code (verbatim):**
```go
func TestJudgeExactMatch(t *testing.T) {
	r := judgeBench([]ConditionLog{{Condition: "flint", ResolvedIDs: [][]int64{{1}}, MissedIDs: [][]int64{{}}, DupBlocked: 2}})
	if r.Resolved != 1 || r.DupBlocked != 2 {
		t.Fatalf("got %+v", r)
	}
}

func TestRenderDeterministic(t *testing.T) {
	var a, b bytes.Buffer
	renderBench(judgeBench(nil), false, &a)
	renderBench(judgeBench(nil), false, &b)
	if a.String() != b.String() {
		t.Fatal("nondeterministic")
	}
}
```
**Steps:** 1 페이크 테스트 · 2 FAIL · 3 집합 일치 판정·JSON/--text 렌더(조건 순 고정) · 4 PASS

### T10 와이어링·문서 · Complexity 3 (O-4) · Est. context 30k
**Owns:** lib/cli/bench.go(신규), lib/cli/bench_test.go(신규), lib/cli/exit_contract_v101_test.go, lib/cli/wire_v08_test.go, lib/cli/write_versions_test.go, internal/doclint/test_delete_skip_test.go, lib/wire/registry.go, lib/wire/usage_registry_test.go, lib/wire/run.go, lib/i18n/i18n.go, docs/contracts/cli.md, Makefile, docs/BENCHMARK.md(신규)
**Components:** 1 · **LOC owned:** 120 · **Tests:** fast · **Model:** sonnet · **Est. time:** 3 min
**Consumes:** `runConditions`(T8) · `judgeBench`·`renderBench`(T9 — JSON 예시)
**Produces:** `Register("bench", RunBench)` · usageOrder 행 · `make bench` · cli.md 계약행 · BENCHMARK.md(방법론)
e.g. `flint bench --text` -> 표 3행(flint·naive·none) · e.g. --json -> {"version":"bench-1","results":[...]}
**Review Focus:** `TestBenchCommandRegistered`
**Test code (verbatim):**
```go
func TestBenchCommandRegistered(t *testing.T) {
	if _, ok := wire.Lookup("bench"); !ok {
		t.Fatal("bench 미등록")
	}
}
```
**Steps:** 1 테스트 · 2 FAIL · 3 등록·usageOrder·--text/--json · 4 cli.md·Makefile · 5 BENCHMARK.md(조건·지표·floor 라벨·실행법 — 숫자 없음) · 6 PASS
**Notes:** README 게시는 별도 승인(§4).

**Probe entries:** lib/ops `run=go run ./cmd/flint report --days 7 --json` · lib/knowledge `run=go run ./cmd/flint retrospect` · lib/cli `run=go run ./cmd/flint bench --text` · lib/store·data `run=go test ./lib/store ./data -count=1`

## 6. Review Focus 요약

lib/ops(lib·numeric) · skill 문서(protocol) · docs(encoding — doclint·Tier) · lib/knowledge(protocol·file·state) · lib/store(numeric) · data(encoding) · lib/cli(protocol·state·numeric — 가드·결정론).

## 7. 자기검토

커버리지 §1→T1·T2·T3 · §2→T4·T5·T6 · §3→T7~T10. 플레이스홀더 없음 · Consumes/Produces 일치 · 병렬 파일 공유 없음(T9는 페이크) · slow T8만 · 최대 4.5분.
