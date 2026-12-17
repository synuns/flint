# flint 결정론 벤치마크 — 방법론

> 이 문서는 방법론만 담는다. 실측 숫자는 게재하지 않는다 — 합성
> 코퍼스 실행 결과는 각자 로컬에서 `flint bench`로 확인한다.

## 라벨 — floor, not ceiling

이 벤치마크의 모든 결과는 **"floor, not ceiling"** 라벨을 달아야
한다. 결정론 판정(스크립트 판정 — LLM judge 없음)이 확인하는 해결·
차단은 실제 사용에서 에이전트가 얻는 이득의 하한선이지 상한이
아니다. 어느 결과도 성능 상한으로 인용하지 않는다.

## 조건 3종

| 조건 | 구성 |
|---|---|
| flint | 전체 파이프라인 — `cli.Run` 인프로세스 구동(write · approve · read · 중복 감지 · 폐기 전 경로) |
| naive | store 직접 삽입 — 중복 감지 · 큐레이션 우회(회수 없는 기록 누적의 대조군) |
| none | 빈 DB — 회수 원천 없음 |

운영 코드에 벤치용 분기는 없다 — 조건은 드라이버 조합으로만
만든다(동일 코퍼스 · 동일 엔진 · 조건만 교차).

## 지표

| 지표 | 뜻 |
|---|---|
| 해결률(exact-match) | S2 질의의 회상 id 집합이 정답 id 집합과 정확히 일치한 비율 — 부분 일치는 인정하지 않는다(M4a 관례) |
| 재발견 차단 | 동일 지식 재기록(s2_dup)이 중복으로 차단된 수 |
| 주입 bytes | 벤치 read 경로 bytes — 벤치 질의가 유발한 read 트래픽(read_events)의 바이트 합 |
| vault 행 수 | 종료 시점 knowledge 행 수 |
| stale 회수 | 폐기(invalidate) 대상이 된 지식의 회수 수 |

해결 판정은 상위 |want|개 결과(`--limit` 적용)가 want 집합과
완전히 일치할 때만 성립한다 — top-k 집합 일치이며, 이는 정성 성능이
아니라 정직성 라벨의 일부다.

## 코퍼스 버전 관리

- 코퍼스는 `data/bench_corpus.jsonl`(바이너리 임베드) — 전부 중성
  합성 데모 데이터다.
- 버전 필드 `bench-1` — `--json` 출력의 `"version"`으로 함께
  발행된다.
- 코퍼스 내용을 바꾸면 버전을 올린다 — 결과 비교는 같은 버전
  안에서만 유효하다.

## 실행법

```sh
make test-up         # 격리 테스트 엔진 기동
make bench           # flint bench --text
flint bench --json   # {"version":"bench-1","results":[...]}
```

- DSN은 `FLINT_TEST_DSN`(기본
  `postgresql://flint:pw@127.0.0.1:5499/flint_test`).
- 운영 DSN과 일치하면 실행을 거부한다(exit 1).
- `make bench`는 수동 타깃 — `make ci`에 편입하지 않는다(게이트
  최소 원칙).
