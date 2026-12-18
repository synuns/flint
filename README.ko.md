<p align="center">
  <br/>
  ◯ ─────────── ◯
  <br/><br/>
  <img src="assets/flint-mark.svg" width="120" alt="flint 로고">
  <br/><br/>
  <strong>F L I N T</strong>
  <br/><br/>
  ◯ ─────────── ◯
  <br/>
</p>

<p align="center">
  <strong>AI 코딩 에이전트를 위한 버전 관리형 메모리.</strong>
  <br/>
  <sub>에이전트의 기억은 flint에. 배운 결정은 커밋으로 남고, 다음 세션은 그 불씨로 시작합니다.</sub>
  <br/>
  <sub>로컬 우선 · 결정론(무LLM) · 감사 가능 · 18 하니스</sub>
</p>

<p align="center">
  <a href="README.md">English</a> | <a href="README.ko.md">한국어</a>
</p>

<p align="center">
  <a href="https://go.dev"><img src="https://img.shields.io/badge/Go-1.26-00ADD8?logo=go&logoColor=white" alt="Go 1.26"></a>
  <img src="https://img.shields.io/badge/DoltgreSQL-versioned_data-2f7d6f" alt="DoltgreSQL">
  <img src="https://img.shields.io/badge/MCP-native-8b5cf6" alt="MCP">
  <img src="https://img.shields.io/badge/harnesses-8-10b981" alt="8 하니스">
  <a href="https://github.com/synuns/flint/actions/workflows/ci.yml"><img src="https://github.com/synuns/flint/actions/workflows/ci.yml/badge.svg" alt="CI 상태"></a>
  <img src="https://img.shields.io/badge/release-v1.52.0-blue" alt="v1.52.0">
</p>
<p align="center">
  <sub>8종은 자동 등록(A급) 하니스 기준 — 전체 지원 목록은 <a href="docs/adapters/">어댑터 문서</a>에 있습니다.</sub>
</p>

<p align="center">
  <a href="#빠른-시작">빠른 시작</a> ·
  <a href="#왜-flint인가">왜 flint인가</a> ·
  <a href="#동작-원리">동작 원리</a> ·
  <a href="#왜-안전한가">안전성</a> ·
  <a href="#커맨드">커맨드</a> ·
  <a href="#에이전트">에이전트</a> ·
  <a href="docs/COMPARE.md">비교 &amp; FAQ</a>
</p>

**에이전트의 기억에도 Git이 있다면 어떨까요?**

에이전트는 세션이 끝나면 아키텍처를 다시 배우고, 이미 정한 결정을 다시 묻고, 어제 고친 함정을 다시 밟습니다. 실력은 있는데 건망증이 있습니다.

flint는 세션 원문을 통째로 쌓거나 추가 LLM 호출로 대화 로그를 요약하지 않습니다. 남기는 것은 결정, 관례, 주의사항입니다. 무엇을 바꾸는지 보이기 전에는 `pending`이고, 승격된 모든 변경은 로컬 Doltgres의 커밋으로 남아 감사·비교·복구할 수 있습니다.

다음 세션은 그 불씨로 시작합니다. 주입은 최소이고 검색은 전부입니다. flint가 먼저 말하지 않습니다. 기억은 마법이 아니라, 불과 도구를 얻기 위해 두드리는 돌입니다.

<p align="center">
  <img src="assets/flint-demo.gif" width="880" alt="flint 60초 터미널 데모 — 기록, 승인, 다음 세션 회상, 대체, 감사">
</p>
<p align="center"><sub>60초 데모 — <strong>Learn → Preserve → Recall → Audit</strong> (합성 데이터 실녹화).</sub></p>

---

## 빠른 시작

2분 안에 버전 관리되는 에이전트 메모리를 시작할 수 있습니다.

```bash
# 1. 사전 빌드된 바이너리 설치 (sha256 검증 포함) → ~/.local/bin
curl -fsSL https://raw.githubusercontent.com/synuns/flint/main/scripts/install.sh | bash

# 2. 로컬 Doltgres 기동 · 스키마 마이그레이션 (내장 Docker compose · 저장소 클론 불필요)
#    Docker 없이 쓰려면: flint setup --engine native
flint setup

# 3. 첫 결정 기록 — claim이 없어 pending으로 적립
echo '{"topic":"api 게이트웨이","summary":"API 게이트웨이는 멱등 POST를 2회 재시도합니다","confidence":0.8,"tags":["adr"]}' | flint write knowledge
flint pending                             # 검수 대기열 — 대화형 TUI 또는 승격 커맨드 제안
flint approve --id 1 --claim decision     # Doltgres 커밋으로 확정

# 4. 다음 세션은 그 불씨로 시작 — 필요할 때 전체 검색
flint hot --session next                  # 예산 내 최소 [flint] 맥락 블록
flint read 게이트웨이                      # 결정론 회상
flint audit --limit 3                     # 커밋 이력 확인
```

실제 데이터를 건드리지 않고 설치를 검증하려면 `flint doctor --check smoke`(격리 `_demo` DB에서 연결·훅·쓰기/읽기/주입·정리 일괄 점검)를 실행하거나 `flint seed --demo`로 내장 합성 데이터셋을 격리 데모 DB에 적재할 수 있습니다.

### Claude Code 연결 (가장 빠른 첫 하니스)

```text
/plugin marketplace add synuns/flint
/plugin install flint@flint
```

플러그인은 `flint` 바이너리가 `PATH`에 있어야 합니다 — 훅과 MCP 서버가 모두 이 바이너리를 호출합니다.

### 다른 에이전트 연결

```bash
flint setup --mcp
```

설치된 하네스(Codex, Gemini, OpenCode, Copilot, Cursor, Qwen, Devin, Cline)를 감지해 각 네이티브 CLI로 MCP 서버를 등록합니다 — 파일 설정형 하니스는 doctor 체크와 어댑터 문서로 안내합니다. 기본 DSN `postgresql://flint:flint-dev@localhost:5434/flint`(`FLINT_DSN`으로 재정의), 해제는 `flint teardown`입니다. 훅: SessionStart(`session-start`)·PostCompact(`compact`)·Stop(`session-end`)·UserPromptSubmit(교정 필터) — `flint setup --exposure normal|minimal`로 세션 시작 주입을 줄입니다.

다른 설치 경로:

- **go install** — `go install github.com/synuns/flint/cmd/flint@latest` (모듈 경로 `github.com/synuns/flint`, 버전은 빌드 정보에서, 갱신은 `flint update`).
- **Homebrew(소스 빌드, macOS)** — `brew tap synuns/flint https://github.com/synuns/flint` → `brew install synuns/flint/flint`.
- **수동 다운로드** — [릴리스 페이지](https://github.com/synuns/flint/releases)에 바이너리·`checksums.txt`·플러그인 zip이 자동 첨부됩니다.

> 모든 릴리스 자산에는 SLSA 빌드 증명이 첨부됩니다 — 내려받은 파일은 `gh attestation verify <파일> --repo synuns/flint`로 검증할 수 있습니다.

전체 가이드: [docs/QUICKSTART.md](docs/QUICKSTART.md)

---

## 왜 flint인가

- **코드처럼 버전 관리** — 모든 쓰기·승인·대체가 Doltgres 커밋: `audit`·`diff`·`--as-of` 타임트래블·`restore --drill`.
- **원문 덤프가 아닌 큐레이션** — 세션 원문은 저장하지 않고, `flint approve --claim`으로 검증된 지식만 승격합니다.
- **결정론·무LLM** — 검색·순위·중복 제거·감쇠가 전부 코드: API 비용 0, 완전 오프라인 동작.
- **로컬 우선** — 내 기기에서 실행(Docker 관리형 또는 Docker 없는 `--engine native`). 클라우드·계정·텔레메트리 없음.
- **비간섭 설계** — 예산 내 주입, 조용한 실패, 데이터는 결코 지시가 아님.
- **18 하니스** — Claude Code 플러그인, 나머지는 네이티브 MCP.

### 일반 대화형 에이전트 메모리와의 차이

| 일반적인 대화 메모리 | **flint** |
| :--- | :--- |
| 세션 원문·대화 로그 수집 | 검증된 결정·관례·주의사항·진행 상태만 관리 |
| LLM 호출로 요약·추출 | 100% 결정론 코드 — 추가 LLM API 비용 0, 오프라인 재현 |
| 불투명한 저장소에 누적 | Doltgres 커밋 단위 이력(`audit`, `diff`, `restore`) |
| 커지는 요약을 매번 주입 | 세션 시작은 최소 예산 `[flint]` 불씨, 상세는 필요 시 검색 |
| 클라우드 또는 단일 도구 종속 | 로컬 데이터 소유권 + 18종 코딩 하니스 공유 |

`CLAUDE.md`, `claude-mem`, `Mem0`, `Letta`와의 설계 철학 비교와 **flint를 쓰지 말아야 할 경우**까지 솔직하게 정리한 문서는 [docs/COMPARE.md](docs/COMPARE.md)(영문)를 참고하세요.

---

## 동작 원리

<p align="center">
  <img src="assets/flint-architecture.svg" width="880" alt="flint 아키텍처 다이어그램">
</p>

| 단계 | 하는 일 |
| :--- | :--- |
| **주입** | 세션 시작 훅이 `flint hot` 실행 — 예산 내 `[flint]` 맥락 블록 스트리밍 |
| **작업** | 에이전트가 CLI나 MCP로 읽고 씀 |
| **기록** | `flint write`가 해시 dedup으로 JSONL 추가 |
| **검증** | `flint audit`로 이력 확인 · `flint restore --drill`로 복구 훈련 |

세 가지 규율이 기억을 복리로 쌓게 합니다. **수집은 유한하다** — 검증 전 후보는 만료가 있는 `pending`으로, 해시 dedup을 거쳐 적립됩니다(세션 원문 그대로는 쌓이지 않음). **승격은 판단이다** — `flint approve`는 그 지식이 무엇을 바꾸는지 claim으로 보일 때만 승격합니다. **가치는 사후에 증명된다** — 회상되지 않는 지식은 감쇠 점수로 순위에서 빠집니다. 손으로 청소하는 게 아니라 대사로 가벼워집니다.

<p align="center">
  <img src="assets/flint-lifecycle.svg" width="880" alt="flint 세션 라이프사이클 — 기억이 축적되는 순환">
</p>

### 로컬 대시보드

`flint report --serve`로 세션 시작 요약, 기억 루프 상태, 활동 히트맵을 로컬에서 확인할 수 있습니다(localhost 전용).

<p align="center">
  <img src="assets/flint-dashboard-dark.png" width="880" alt="flint 대시보드 — 세션 시작 요약 · 기억 루프 밴드 · 활동 잔디">
</p>
<p align="center"><sub>로컬 대시보드 — <code>flint report --serve</code>, 합성 데모 데이터.</sub></p>

---

## 왜 안전한가

- **로컬·오프라인.** flint·하네스·Doltgres 전부 내 기기에서 실행됩니다 — 클라우드 서비스도, 계정도, 텔레메트리도 없습니다.
- **비간섭.** 주입은 최소·검색은 풀; 훅은 비차단·타임아웃; flint 장애는 조용한 skip(exit 2); 경고는 임계값 초과 시에만; `[flint]` 블록은 데이터이지 지시가 될 수 없습니다.
- **주입 최소 — 실증 원칙.** 주입 효과는 주간 rollup 소비로만 계측합니다 — 실시간 쿼리는 두지 않습니다. 잔여 예산이 없으면 아무것도 주입하지 않습니다.
- **데이터 소유는 사용자.** 모든 데이터는 내 Doltgres와 `~/.flint`에 있습니다 — export(PAM·Ed25519 서명 가능), `age` 암호화 백업, 기록·백업 시 비밀 스캔.

---

## 커맨드

두 기록 유형이 나란히 존재합니다: **지식**(세상에 대한 주장 — claim 없는 write는 pending으로, `flint approve --claim`이 승격 게이트)과 **진행 상태**(의도 — 무조건 기록, open 동안 `hot` 스냅샷에 합성).

명령과 종료 코드는 [CLI 계약](docs/contracts/cli.md)에 있습니다. 실행 중 목록은 `flint help`입니다. `flint sync`는 Doltgres 원격과 지식을 맞추고, 쓰지 않는 항목은 매일 감쇠합니다.

**종료 코드:** 0 성공(`read` 제로히트도 exit 0 — 텍스트는 침묵, `--json`은 `{"hits":0}` 한 줄) · 1 오류 · 2 저장소 장애 · exit 3 — 잘못된 입력 (값 없는 trailing 플래그, 잘못된 `--status`·`--as-of` 값, `write` 스키마 위반).

`flint read`는 구문 검색이 무결과면 단어 단위 fallback으로 재시도합니다 — fallback 재정렬은 행별 recall 횟수를 additive 신호로 융합합니다. 적중마다 `recall_score`가 강화되고, 미사용 항목은 매일 감쇠하며, `flint maintain --decay-audit`가 archive 후보를 제안합니다 — 실행은 항상 승인제입니다.

### 대화형 TUI

TTY에서 무인수 호출은 대화형 화면을 엽니다: `flint setup`(위저드), `pending`, `export`, `report`, `flint read`, `flint tuning`, 옵트인 `flint maintain --tui`. 파이프 실행과 플래그 지정은 기존 출력을 그대로 유지합니다.

운영: [docs/RUNBOOK.md](docs/RUNBOOK.md) · 튜닝: [docs/TUNING.md](docs/TUNING.md) · 메트릭: [docs/METRICS.md](docs/METRICS.md) · 벤치마크: [docs/BENCHMARK.md](docs/BENCHMARK.md) · 성능: [docs/PERF.md](docs/PERF.md) · 문서 지도: [docs/README.md](docs/README.md)

---

## 에이전트

Claude Code는 위 플러그인으로, 그 외 하니스는 전부 로컬 MCP로 구동합니다 — Codex, Gemini, Cursor, Copilot, OpenCode, Qwen, Devin, Cline, Windsurf, Zed, Amp, VS Code, Continue, Goose, Trae, OpenClaw, Hermes까지 18종 — [전체 목록은 어댑터 문서](docs/adapters/)에서. 로컬 런타임 없는 AI는 브리지를 씁니다: `flint brief [query]`는 마스킹된 읽기 전용 블록(활성 지식만·비밀 치환·`[flint]` 데이터 마커)을 아무 채팅에 붙여넣게 합니다 — 답을 가져올 때는 저신뢰 `flint write knowledge`나 `flint import`로, 둘 다 pending으로 떨어져 검수됩니다.

---

## 더 읽기

- 안내서: [docs/QUICKSTART.md](docs/QUICKSTART.md)
- 비교 & FAQ: [docs/COMPARE.md](docs/COMPARE.md)
- 운영: [docs/RUNBOOK.md](docs/RUNBOOK.md)
- 튜닝: [docs/TUNING.md](docs/TUNING.md)
- 메트릭: [docs/METRICS.md](docs/METRICS.md) · 벤치마크: [docs/BENCHMARK.md](docs/BENCHMARK.md) · 성능: [docs/PERF.md](docs/PERF.md)
- [전체 변경 이력](docs/HISTORY.md)
- 결정 기록(ADR): [docs/adr/](docs/adr/)
- 어댑터 가이드: [docs/adapters/](docs/adapters/)

---

```
flint/
├── cmd/flint/          # 진입점
├── lib/                # store · query · db · cli · backup · mcp
├── flint-plugin/       # Claude Code 플러그인
├── docs/               # PLAN · RUNBOOK · TUNING · COMPARE · ADR · 어댑터
└── docker-compose.yml  # Doltgres 5434
```

---

## 라이선스

flint는 오픈소스로, [MIT 라이선스](LICENSE)로 배포됩니다.

---

<p align="center">
  <em>에이전트의 기억은 flint에.</em>
  <br/><br/>
  <strong>F L I N T</strong>
</p>
