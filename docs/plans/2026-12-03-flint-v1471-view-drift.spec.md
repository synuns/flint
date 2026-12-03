# v1.47.1 스펙 — 뷰 자기수리 사각·버전 동기·게이트 강화 (2026-12-03)

상태: active

## 관측(패치 루프 4단계 중 관측·조사·레퍼런싱 완료분)

1. **flint read 기본 경로 전면 불능 (해당 버전 v1.44.0~v1.47.0 전부)**
   - 증상: `flint read "<쿼리>"` → `{"error":"internal","message":"ERROR: column \"status\" could not be found in any table in scope (SQLSTATE 42703)"}`. `--status` 명시 경로만 생존.
   - 근원: 운영 DB의 `recall_knowledge` 뷰가 v20 마이그레이션 이전 정의(status 컬럼 부재)로 드리프트. `query.BuildRead` 기본 경로는 `recallColumns`(status 포함, lib/query/read.go:52)로 이 뷰를 SELECT.
   - 구조 결함: 뷰 자기수리 장치(lib/db/repo.go Migrate — views_hash+views_sig 이중 검사)는 `lib/sqlfs/views.sql`의 3종(active_knowledge·supersede_chains·hot_view)만 커버. `recall_knowledge`·`open_work_state`는 v20 마이그레이션(lib/db/admin.go)에서만 생성되는 커버 밖 뷰 — 기존 DB에서 뷰가 어떤 경로로든 낡아도 감지·수리 불가.
   - fresh DB 테스트는 최신 정의로 생성돼 통과(fresh-only 맹점). doctor schema 체크는 schema_version 값만 보고 오판(ok).
   - 파급: recall_starved_count 312 누적. 2026-12-03 운영 뷰 수동 복원으로 read 부활 실증 완료(원본 데이터 무변).

2. **버전 동기 정체 — v1.46.0·v1.47.0 발행 시 5곳 미갱신**
   - VERSION=1.45.0·plugin.json=1.45.0·README.md/README.ko.md 배지=release-v1.45.0-blue·versions_test 계약행=TestVersion01450 종점. docs/HISTORY.md는 v1.47.0 항목은 있으나 v1.46.0 항목 누락.
   - 원인: scripts/release_gate.sh가 VERSION 파일 기준 상호 일치(5곳)만 검사하고, VERSION ↔ git 최신 태그 관계는 검사하지 않음. 태그만 올라가면 게이트가 green.

## 계약 (본 패치가 지켜야 하는 것)

- C1: `recall_knowledge`·`open_work_state`가 `lib/sqlfs/views.sql`에 편입되어 Migrate 시점 자기수리(views_hash/views_sig) 대상이 된다. 뷰 정의의 단일 소스는 views.sql(v20 마이그레이션의 뷰 CREATE 문은 제거).
- C2: 옛 정의 뷰가 잔존한 기존 DB에서 Migrate 재실행만으로 뷰가 치유되고 기본 read 경로 쿼리(`SELECT …, status FROM recall_knowledge`)가 성공한다 — 실DB 회귀 테스트로 증명.
- C3: 버전 동기 6곳(VERSION·plugin.json·README 배지 2·HISTORY·versions_test 계약행)이 v1.47.1로 일치. HISTORY에 v1.46.0 항목 소급 + v1.47.1 항목 신설, versions_test에 TestVersion01460/01470/01471 계약행 추가.
- C4: release_gate.sh가 "git 최신 태그가 VERSION을 초과"하는 상태(동기 누락)를 FAIL로 잡는다. VERSION ≥ 최신 태그는 통과(릴리스 준비·재실행·태그와 동일 상태 전부 정상). 태그 부재 클론은 스킵.
- C5: 신규 주석 금지(저장소 규칙). 개인 데이터·실DB 인용 금지. 예시는 합성.

## 범위 밖 (이월)

- doctor schema 체크의 뷰 정합 강화(C2로 근본 차단되어 후순위)
- CI native 잡 플레이크(pending 지식 존재)
- recall_starved_count 리셋 — 운영 조치로 코디네이터가 직접(코드 아님)
