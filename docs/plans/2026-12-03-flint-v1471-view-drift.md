# v1.47.1 — 뷰 자기수리 사각 제거·버전 동기·게이트 강화 (2026-12-03)

상태: active

**Spec:** docs/plans/2026-12-03-flint-v1471-view-drift.spec.md
**Detail:** tests | **Target-min:** 6 | **Budget-usd:** 3

## Global constraints

- 버전: `1.47.1`(슬러그 `view-drift`). 배지 형식 `release-v1.47.1-blue`.
- 뷰 정의 단일 소스 = `lib/sqlfs/views.sql`(spec C1).
- 신규 주석 전면 금지. 개인 데이터·실DB 인용 금지, 예시는 합성.
- 테스트: fast = `go test <pkg> -count=1`, slow = 실DB(testengine). 전 suite는 코디네이터가 `run_tests`로.

## Architecture

기존 Go 모놀리스 위 패치. 접속 시 `Migrate`가 views_hash/views_sig로 뷰 최신화(repo.go) — 커버에 v20산 뷰 2종을 편입. 발행 위생은 6곳 버전 동기 + 게이트 신규 검사.

```mermaid
flowchart LR
  A["lib/sqlfs/views.sql<br/>(+2 views)"] --> B["repo.go Migrate<br/>자기수리"]
  B --> C["flint read 기본 경로<br/>recallColumns(status)"]
  D["release_gate.sh"] --> E["태그 > VERSION 차단"]
```

## File structure

- `lib/sqlfs/views.sql` — 뷰 정의 단일 소스(recall_knowledge·open_work_state 추가)
- `lib/db/admin.go` — v20 게이트(뷰 문 제거로 테이블만)
- `lib/db/repo.go` — reapplyViews DROP 목록
- `lib/db/views_drift_test.go` — 뷰 드리프트 치유 회귀(slow)
- `VERSION`·`README.md`·`README.ko.md`·`flint-plugin/.claude-plugin/plugin.json`·`docs/HISTORY.md`·`internal/doclint/versions_test.go` — 버전 동기 6곳
- `scripts/release_gate.sh` — 태그 초과 검사

## Task graph

```mermaid
flowchart LR
  T1["T1 뷰 자기수리 편입"]
  T2["T2 버전 동기 1.47.1"]
  T3["T3 게이트 태그 검사"]
  %% taskgraph
```

```mermaid
%% schedule
gantt
  title Predicted schedule (mm:ss)
  dateFormat X
  axisFormat %M:%S
  section lane 1
  T1 뷰 자기수리 커버 확장 :t1, 0, 122s
  section lane 2
  T2 버전 동기 6곳 → 1.47.1 :t2, 0, 95s
  section lane 3
  T3 release_gate 태그 초과 검사 :t3, 0, 90s
```

critical path: T1 (2.0 min) · peak width 3 · predicted build 2.0 min · predicted total ≈ 5.5 min

엣지 없음 — 3태스크 병렬. 파일 소유 불교차.

---

## Section: lib/db (data pipeline · categories: state, protocol)

**Probe entry:** call=db.NewRepo+Migrate · run=`flint read demo`

위험: 뷰 드리프트 미감지(state)·컬럼 집합 계약(protocol)·gates 테스트의 v20 뷰 문 기대.

### T1 뷰 자기수리 커버 확장 · Complexity 4 (O-1) · Est. context 24k
**Owns:** lib/sqlfs/views.sql, lib/db/admin.go, lib/db/repo.go, lib/db/views_drift_test.go, lib/db/migrate_gate_test.go, lib/db/admin_versions_test.go
**Components:** 2 | **LOC owned:** 65 | **Tests:** slow | **Model:** sonnet
**Est. time:** 3.5 min (2 components, 65 LOC, slow 실DB)
**Produces:** views.sql이 recall_knowledge·open_work_state 포함(자기수리 대상 5종)
**Review Focus:** `TestMigrateHealsDriftedRecallView`: 옛 정의(status 부재)로 되돌린 뷰가 Migrate 재실행만으로 치유되고 `SELECT id, status FROM recall_knowledge`가 성공. gates 기존 테스트 전부 green 유지(신규 주석 금지).
**Test code (verbatim):**
```go
package db

import (
	"context"
	"testing"
)

func TestMigrateHealsDriftedRecallView(t *testing.T) {
	ctx := context.Background()
	r := newScratchTestRepo(t, ctx)
	if _, err := r.pool.Exec(ctx, `CREATE OR REPLACE VIEW recall_knowledge AS
		SELECT id, topic, summary, tags, entity, domain, claim, confidence, conditions
		FROM knowledge WHERE invalid_at IS NULL AND claim <> 'event'`); err != nil {
		t.Fatalf("regress: %v", err)
	}
	if err := r.Migrate(ctx); err != nil {
		t.Fatalf("heal: %v", err)
	}
	var has int
	if err := r.pool.QueryRow(ctx, `SELECT count(*) FROM information_schema.columns
		WHERE table_name = 'recall_knowledge' AND column_name = 'status'`).Scan(&has); err != nil {
		t.Fatalf("cols: %v", err)
	}
	if has != 1 {
		t.Fatal("recall_knowledge.status not healed")
	}
	if _, err := r.pool.Exec(ctx, `SELECT id, status FROM recall_knowledge LIMIT 1`); err != nil {
		t.Fatalf("read path: %v", err)
	}
}
```
**Steps:** 1 신규 테스트 파일에 verbatim 테스트, slow 실행 FAIL 확인 2 views.sql에 두 뷰 추가(정의는 admin.go v20 문에서 그대로 이동, 문장 순서는 viewsSQLFn이 기대하는 형태) 3 admin.go v20 게이트에서 `CREATE OR REPLACE VIEW recall_knowledge/open_work_state` 두 문 제거 4 repo.go reapplyViews의 DROP 문에 두 뷰명 추가 5 gates 관련 기존 테스트(migrate_gate·admin_versions)가 뷰 문 기대 시 views.sql 기준으로 수정, slow PASS.
**Notes:** Scratch DB는 Migrate+gates 후 베이스라인 dolt 커밋됨(newScratchTestRepo) — 재 Migrate는 views_current 검사만 탄다. v20 제거가 fresh DB 경로를 깨면 gates 순서(테이블 v20 → views 재적용)로 수렴해야 정상.

---

## Section: 발행 위생 (file/generator · categories: file, encoding, protocol)

위험: 6곳 어긋남(file)·배지/계약행 형식(encoding)·태그-VERSION 관계(protocol).

### T2 버전 동기 6곳 → 1.47.1 · Complexity 2 (O-1) · Est. context 20k
**Owns:** VERSION, README.md, README.ko.md, flint-plugin/.claude-plugin/plugin.json, docs/HISTORY.md, internal/doclint/versions_test.go
**Components:** 1 | **LOC owned:** 45 | **Tests:** fast | **Model:** sonnet
**Est. time:** 2 min (1 component, 45 LOC, fast)
**Produces:** 버전 동기 6곳 v1.47.1 + versions_test 계약행 3종(01460·01470·01471)
**Review Focus:** `TestVersion01471Milestone` 등 3행이 HISTORY 실제 항목과 정합(wants의 슬러그가 헤딩 슬러그와 일치). 배지 2개 `release-v1.47.1-blue`·alt `v1.47.1`. HISTORY 헤딩 형식 `### v1.47.1 (2026-12-03) — view-drift` 준수.
**Test code:** 계약행 템플릿(기존 형식 그대로):
```go
{name: "TestVersion01460Milestone", doc: "HISTORY.md", wants: []string{"v1.46.0", "restructure"}},
{name: "TestVersion01470Milestone", doc: "HISTORY.md", wants: []string{"v1.47.0", "digest-links"}},
{name: "TestVersion01471Milestone", doc: "HISTORY.md", wants: []string{"v1.47.1", "view-drift"}},
```
**Steps:** 1 versions_test에 3행 추가 → `go test ./internal/doclint -count=1` red 2 HISTORY에 v1.46.0 항목 소급(`### v1.46.0 (<git log -1 --format=%cs v1.46.0> 날짜) — restructure` — lib/dashboard 패키지 추출 8컴포넌트·brew in-repo formula 전환 요약)와 v1.47.1 항목(뷰 자기수리 사각 제거·버전 동기 수리·게이트 태그 검사 — 2~3문장) 3 VERSION·plugin.json `version`·양 README 배지(및 alt) → 1.47.1 4 doclint green.
**Notes:** v1.47.0 항목은 이미 존재(9행) — 수정 금지, 계약행만 추가. wants의 슬러그는 각 헤딩 실제 슬러그와 일치해야 함.

### T3 release_gate 태그 초과 검사 · Kind: mechanical · Complexity 2 (O-1) · Est. context 14k
**Owns:** scripts/release_gate.sh
**Components:** 1 | **LOC owned:** 8 | **Tests:** fast | **Model:** haiku
**Est. time:** 1.5 min (1 component, 8 LOC, fast)
**Review Focus:** FAIL 케이스 — 워크트리에서 `bash scripts/release_gate.sh` 실행 시 현재 상태(VERSION 1.45.0 < 태그 v1.47.0)에서 `release-gate FAIL: ... 뒤처짐` 메시지와 exit 1로 종료하는 것을 출력으로 증명. `bash -n` 통과. 신규 주석 금지.
**Steps:** 1 ver 정의(`ver="$(cat VERSION)"`) 직후에 검사 삽입:
```bash
latest_tag="$(git describe --tags --abbrev=0 2>/dev/null || true)"
if [ -n "$latest_tag" ]; then
  tag_nu="${latest_tag#v}"
  top="$(printf '%s\n%s\n' "$tag_nu" "$ver" | sort -V | tail -1)"
  [ "$top" = "$ver" ] || fail "VERSION(${ver}) 최신 태그(${tag_nu}) 뒤처짐 — 버전 동기 누락"
fi
```
2 `bash -n scripts/release_gate.sh` 3 현재 워크트리(T2 완료 전)에서 실행해 FAIL 메시지·exit 1 실측해 보고(T2가 VERSION을 올린 뒤엔 통과로 전환되는 것이 정상).
**Notes:** 태그 부재 클론은 스킵(latest_tag 空). VERSION == 태그(재실행)·VERSION > 태그(릴리스 준비) 전부 통과.

---

## Review Focus (전체)

| 패키지 | 타입 | 카테고리 | 위험 |
|---|---|---|---|
| lib/db | data pipeline | state, protocol | 뷰 드리프트 미감지·컬럼 집합 계약·v20 게이트 정합 |
| docs+doclint | file/generator | file, encoding | 6곳 정합·배지/헤딩/계약행 형식 |
| scripts/release_gate.sh | CLI 게이트 | protocol, state | 태그-VERSION 관계·sort -V 경계·태그 부재 |

## Self-review

- 커버리지: 관측(패치 루프 4단계 중 관측·조사·레퍼런싱 완료분)은 T1 근거, 계약 (본 패치가 지켜야 하는 것)은 C1(T1)·C2(T1)·C3(T2)·C4(T3)·C5(전역 제약), 범위 밖 (이월)은 태스크 없음이 의도.
- 플레이스홀더 없음. Consumes 불일치 없음(소비 없음). 엣지 0·파일 소유 불교차.
- 측정 필드 전 기입. 플랜 크기 약 9k.
