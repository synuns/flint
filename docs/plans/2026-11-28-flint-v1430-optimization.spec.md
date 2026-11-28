# v1.43.0 기획 — 경량화·최적화 1단계 (2026-11-28)

**Status:** active

> 사용자 지시(2026-11-28): 전체 점검 → graph·loop 설계 → 완료 시점까지 작업,
> 각 기획 시점마다 리뷰. 본 스펙은 5각도 병렬 조사(바이너리·할당·SQL·표면·
> 인프라) 실측 기반 1차 스코프다. 리뷰 게이트(APPROVED) 후 빌드.

## 1. 배경 실측 (2026-11-28 조사)

- 배포 바이너리·의존·에셋은 이미 건전(-s -w 적용·의존 8종 전부 실사용·
  미사용 코드 0) — 개선 대상 아님.
- ~~이벤트 테이블 4종 ts 인덱스 전무~~ **오판 정정(2026-11-28, T2 구현 중
  실증)**: 4종 flint_*_ts_idx가 admin.go V9/V10 게이트(매 기동
  ensureSchemas)로 이미 존재 — schema.sql만 읽은 조사·1차 감사 오판.
  max(ts)·기간 조회는 이미 인덱스 섬김.
- hot 헤드라인(매 세션 시작 주입)이 순차 왕복 8-9회 — meta 계열이
  키당 1왕복(hot.go:46-54) + LoadThresholds와 별도.
- read fallback 재순위가 행×토큰마다 NFKC+Lower 재정규화(호출부에서
  이미 정규화한 텍스트의 이중 처리, read.go:83-93·466-476).
- 세션훅 nudge 경로의 갱신 공지가 캐시 만료 시 동기 HTTP(타임아웃 5s,
  sessionhook.go:105-111·update.go:34) — 네트워크 불량 시 세션 시작 블록.
- 핫경로(재순위·echo·제안·hot 조립) 벤치마크 0개 — 측정 인프라 부재.
- 로컬 make 빌드에 -s -w 부재(25.3→17.7MB). CI가 매 런 staticcheck 설치.
  dev compose가 latest 미고정.
- (2차 조사 별도 실측) 테스트 엔진 flint_test 재팽창 1.37GiB·dolt_log
  5,964커밋 누적, 테스트 스윗 강직렬(-p 1) 237s.

## 2. 스코프 — v1.43.0 (1차: 확실 win·저위험)

| # | 항목 | 근거 |
|---|---|---|
| T1 | 핫경로 벤치마크 기반(재순위·echo·제안·hot 조립, 합성 픽스처) | 측정 인프라 선행 |
| T3 | hot·status meta 일괄 조회(IN 배치) — 왕복 8-9→3-4 + 신규 골든 | 최빈 경로 |
| T4 | read fallback 정규화 1회화(행 텍스트 이중 처리 제거·토큰 루프 밖 사전 정규화) | NFKC 멱등·결과 불변 |
| T5 | 갱신 공지 타임아웃 500ms 단축(동기 유지 — 비동기 안 함) | 세션 시작 블록 상한 |
| T6 | Makefile -s -w·CI staticcheck 캐시·dev compose 엔진 핀 | 인프라 경량 |

## 3. 원칙

- 행동 불변: 주입 출력 바이트·CLI JSON 계약·판정 로직 전부 불변(예외
  T5 — 공지 타이밍만 변화, 출력 내용 불변).
- 벤치마크·테스트는 합성 데이터만(개인 운영 DB 금지 — 저장소 최상위 원칙).
- 아키텍처 방향 재론 금지(단일 Postgres/Doltgres 경로 유지).
- TDD: T2~T5 회귀 테스트 선행, T1이 벤치마크 기반 제공.
- 튜닝값 원칙 준수(코드 기본값 — 본 스펙에 개인값 없음).

## 5. 2차 이월 — v1.44.0 후보 (별도 기획·감사 후)

echo/suggest 행마다 쿼리측 빅램 재구축(재사용)·빅램 키 uint64 패킹·
echo summary SQL 절단·hot recall 90일 집계 스냅숏화·report rollup 정합
전환·명령마다 스키마 이중 실행 fast-path·테스트 순수/실DB 패키지 분리
병렬화·테스트 기본 DB 커밋의 스크래치 전환(엔진 재팽창 근본).

## 6. done 조건

전 태스크 커밋·패키지 리뷰·시임 verified·run_tests full green·
final-reviewer APPROVED·release_gate 통과·v1.43.0 발행·tap formula
갱신·벤치마크 before/after 수치 기록(합성).

## 4. 리뷰 게이트 기록 (2026-11-28)

1차 감사(contrarian): CHANGES_REQUESTED 4건 — ①T2 Owns 경로 결함(기존 DB
미적용·migration_test.go 부재 — EnsureSchemaV21/admin.go:962·schema_gates.go
구조로 수정) ②T5 비블로킹 옵션 계약 위반(동기+500ms 단일안으로 확정)
③T4 이중 정규화 서술 혼합(행 텍스트 이중 처리·토큰 반복 정규화 분리 명시)
④T3 골든 인프라 부재(신규 작성 편입). 4건 전부 반영

**T2 취소(2026-11-28 룰링)**: 전제(인덱스 부재)가 실측으로 기각 — 구현자
pg_indexes 실증·admin.go V9/V10 DDL 확인. no-op 버전 승격·기본 꺼짐 경로
인덱스 추가 모두 주제 역행. 후보는 2차 이월. — 감사자 판정 "1번
수정 후 재검토 없이 승인 가능". 실측 주장 4건·taskgraph·2차 이월 무결함 확인.

## 7. 링크

- 기계 플랜(%% taskgraph): docs/plans/2026-11-28-flint-v1430.md
- 조사 원본: 2026-11-28 세션 5각도 fork 보고(측정치 상기 배경에 편입).
