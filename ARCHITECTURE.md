# flint 아키텍처 지도

> 구조 개요와 층위 계약. 문서 색인은 [docs/README.md](docs/README.md),
> 기획·로드맵은 [docs/PLAN.md](docs/PLAN.md).

## 진입점

- `cmd/flint` — 최소 main. 인자 파싱과 조립만 하고 로직은 두지 않는다.
- `lib/cli` — 합성 루트. 명령 정의·의존성 와이어링이 모두 여기서 이루어진다.
  ldflags 버전 변수(`lib/cli.version`)도 이곳에 있다(외부 계약).

## 층위 계약

임포트는 아래 표의 아래층 방향만 허용된다(`>` 뒤 = 허용 임포트).
`internal/archlint`(계약 테스트)가 전 `.go` 파일을 검사해 강제한다.
신규 패키지는 규칙 등록 필수 — 등록 없는 `lib/` 하위 경로의 내부
임포트는 위반(unmatched)으로 처리된다.

| 층 | 패키지 | 허용 임포트 |
|---|---|---|
| 지반 | `lib/wire` | i18n, store |
| | `lib/store` | (표준라이브러리) |
| | `lib/sqlfs` | (표준라이브러리) |
| | `lib/i18n` | (표준라이브러리) |
| 인프라 | `lib/db` | sqlfs, store, wire |
| | `lib/engine` | db |
| | `lib/backup` | db |
| | `lib/query` | store |
| | `lib/render` | query, store |
| | `lib/vault` | db, render, store |
| 도메인 | `lib/knowledge` | backup, db, i18n, query, render, store, wire |
| | `lib/ops` | backup, db, engine, i18n, knowledge, query, render, store, wire |
| 표면 | `lib/tui` | db, i18n, knowledge, ops, render, store, wire |
| | `lib/dashboard`(+`components/`) | db, knowledge, ops, render, store, wire |
| | `lib/mcp` | db, knowledge, query, store, wire(`lib/cli` 금지) |
| 합성 | `lib/cli` | lib 전체 |
| | `cmd/flint` | cli, mcp |

불변식: `lib/cli`를 임포트하는 것은 `cmd/flint`뿐이다.

archlint의 walker는 `_test.go`를 포함해 검사하며, 위 층위 DAG 표는
비테스트 임포트 기준이다. 테스트 전용 임포트(`internal/testengine`,
테스트에서의 상층 참조)는 해당 패키지의 Allow 목록
(`internal/archlint/contract.go`)에 흡수해 관리한다
(2026-12-10 런 룰링). 신규 패키지 unmatched 위반은 위 등록 규칙을
따른다.

## 최상위 디렉터리 지도

| 경로 | 내용 |
|---|---|
| `cmd/` | 진입점 바이너리(`cmd/flint`) |
| `internal/` | 개발 계약·지원 — archlint(층위 계약)·commentlint·doclint(문서 계약)·testengine |
| `lib/` | 패키지 본체(층위 표 참조). `lib/ops/web`은 ops의 서브트리 |
| `data/` | 합성 시드 데이터(`seed.jsonl`·embed) |
| `docs/` | 문서 전체(색인 = [docs/README.md](docs/README.md)) |
| `scripts/` | 빌드·검사 스크립트(§구조 규약 b) |
| `tests/` | 패키지별 통합 테스트 |
| `flint-plugin/` | 하니스 플러그인(commands·hooks·skills) |
| `Formula/` | Homebrew 수식 |
| `mcp-registry/` | MCP 레지스트리 발행 템플릿 |
| `assets/` | 로고·아키텍처 다이어그램 SVG |

## 구조 규약

1. embed 자산은 해당 패키지의 `assets/` 하위에 둔다
   (예: `lib/dashboard/assets/`).
2. `scripts/`의 `.go` 파일은 `//go:build ignore`를 단다(독립 빌드).
3. 루트에 png를 두지 않는다 — 허용 위치는 `assets/`·
   `lib/dashboard/assets/`(검사 = `scripts/check_structure.py`).
4. `docs/plans/`에 빌드 산출물 `*.json`을 두지 않는다 — `archive/`로.
5. 구조(패키지·임포트·문서)를 바꾸면 `internal/archlint`(층위 계약)과
   `internal/doclint`(문서 계약)를 동반 갱신하고 `make ci`로 검증한다.
