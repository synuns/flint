# flint 지식 큐레이션 에이전틱 전환 — 기획안 (2026-12-18)

상태: active
진행: draft v2 — 기획 리뷰 2각도(방향·계약) 반영 완료, M1 빌드 진행 중

**Goal:** 검수의 행위자를 인간에서 에이전트로 이전해 사용자 접점을 최소화하고, pending을 사람 검수 큐가 아니라 속성 기반 잠정 대기로 재정의한다.
**계열:** 지식 관리 — v1.49~v1.52(recall-utility·curation-meta-loop) 실현분 위의 잔여 델타.
**Architecture:** lib/knowledge(쓰기 게이트·승격) · lib/query(회상 랭킹) · lib/ops(maintain·doctor·report) · lib/db(쿼리 수리).
**Tech stack:** Go, pgx wire.Store, Doltgres 호환 SQL — LLM 0개(T0) 불변.

## 0. 작성 규칙

- 본 문서는 운영 지식 감사의 정성 발견만 인용 — 실측치·개인 데이터 미포함(저장소 최상위 원칙). 시나리오는 전부 합성.
- 신규 주석 금지. 임계값은 lib/store/thresholds.go 코드 기본값 + meta 오버라이드만(CLI 플래그로 유사 임계를 노출하지 않는다).

## 1. 배경 — 관측된 병인과 선점 관계

정기 운영 지식 감사에서 확인된 실태:

1. **관측-처분 단결.** 중복·모순·장기 체류·쓰레기 행이 함께 방치됐다. 관측 지표·해시 중복 검사·후보 명령은 존재했지만 처분을 실행하는 주체가 없었다.
2. **pending 이중 실패.** 막힘(승격 대기 행의 임계일 초과 체류, 검수 처리량 사실상 0)과 뚫림(confidence 상한 이상 쓰기가 큐를 우회해 즉시 활성화 — active는 검증됨을 의미하지 않음).
3. **검수의 본질 오모델링.** 검수는 사용·회상·모순 미발견이 쌓이는 연속적 판단 축적(과정)인데 이산 상태 전이(사건)로 표현 — 미처리 부채와 우회가 동시 발생.
4. **도구 성격과의 어긋남.** 쓰기 주체가 대부분 에이전트(에이전틱 도구)인데 검수 단계만 인간 대기 설계다. 사용자를 타는 과정의 최소화가 본 안의 출발점.

**선점 관계(v1.49~v1.52 실현분 — 본 안에서 재구현하지 않는다):**
- confidence 상한 게이트(tier_cap_hook/manual/import + CheckTierCap exit 3)
- 회상 event-제외(recall_knowledge 뷰 `claim <> 'event'`)
- 후보 명령 3종: `maintain --dup-suspects`(동일 topic 활성 그룹)·`--conflict-suspects`(ConflictDice·ClassifyConflict)·`--merge-audit`(쌍 점수·관계·비용)
- approve의 활성 행 claim 재분류(`--ids` 벌크)·쓰기 시 claim 제안→pending 강제(EnforceClaimPending)
- `flint retrospect`(루프 산출물→pending 광물)·`flint pending --shadow-promote`(3일 경계 승격 관측)
- curation cluster(payload 기반)·hot 헤드라인 `active N · pending N` + `--full` 대기일수 접미
- v20 마이그레이션 claim 백필(`claim='' → 'event'`)

## 2. 목표·비목표

**목표**
- G1 사용자 접점 최소화 — 검수 접점을 "선호 충돌(즉시)"와 "주간 digest(사후)" 2개로.
- G2 처분 자동화 — 판단 불요 처분은 쓰기 즉시, 판단 필요 처분은 차세션 편승 검수가 기존 후보 명령을 소비.
- G3 불변량 보존 — additive 쓰기·maintain 계보·T0(내장 LLM 0개)·P2(기억의 주인은 사용자).

**비목표**
- flint 내장 LLM 판정(T2 미착수 결정 승계) · 신규 데몬·스케줄러 · 스키마 대이동 · 신규 유사도 커맨드(기존 3종으로 충분) · kind·payload 컬럼 DROP(additive 위반; payload는 curation이 사용 중).

## 3. 설계 원칙

- **P-A 사전 승인 → 사후 감사.** 사용자는 큐가 아니라 보고서를 받는다.
- **P-B 가역성과 가시성.** 행 삭제·본문 수정은 영구 금지(상태 전이 UPDATE는 maintain 계보 경로만 — 자동 처분도 이 경로를 벗어나지 않는다). 오류는 digest에서 발견해 계보로 복구.
- **P-C flint는 판정 재료, 하네스 에이전트가 판정 주체.** 관측·후보·계보만 제공(LLM 0개). 확정 주체만 인간→에이전트로 교체.
- **P-D 독립성은 시간 분리.** 검수는 쓰기 세션 이후 세션에서 수행하고, 분리 사실이 관측 가능해야 한다(§5 D5).
- **P-E 선호는 주인의 목소리.** preference 계열은 자동 승격 금지 — 유일한 즉시 사용자 접점.

## 4. 아키텍처 — 4층 비용 위계

| 층 | 내용 | 비용 | 비고 |
|---|---|---|---|
| 불변식 | 자동 처분도 maintain 계보 경로만(supersede·invalidate). 행 삭제·본문 수정 영구 금지 | 0 | 최악 상한 — 전부 복구 가능 |
| Tier 0 결정론 | 길이 하한·dup 조회 상태 수반·선호 룰·충돌 후보 노출 | 구현 1회, 운영 0 | 대부분 v1.52 실현 — 잔여는 D1·D2·D4 |
| Tier 1 편승 검수 | 차세션이 기존 후보 명령 3종 출력을 소비해 처분 | 세션당 소량 | 하네스 계층 — flint는 지지 표면만(D5·D6) |
| Tier 2 사용자 | 선호 충돌 즉시 + 주간 digest | 주 1통 | 감사·최종 주권 |

감사 관측(정성): 문제 행의 대부분은 Tier 0 범주. 판단 필요 잔여는 월 소수 건 — Tier 1 부하 미미.

## 5. 잔여 델타 세부 설계

### D1 쓰기 길이 하한 게이트 (Tier 0, 유일한 미실현 쓰기 게이트)
- topic·summary rune 길이 하한을 thresholds 등록(예: `write_min_topic_runes`·`write_min_summary_runes`)— 위반은 SchemaError exit 3(필드 명시) → 에이전트 자가수정 재시도.
- 회수 경로(브리지 pending 인박스·import)는 하한 미달 행을 거부하지 않고 pending 강제로 우회(EnforceClaimPending과 같은 예외 구조).

### D2 dup 조회 상태 수반 수리 (결함 수선)
- 현행 해시 중복 조회가 상태를 무시해 무효·대체된 행이 동일 내용 재적립을 집어삼킨다 — 대체된 지식이 돌아오지 못하는 결함.
- 처방: 자동 supersede가 아니라 **조회의 활성 행 우선** — 활성 행만 중복 판정에 사용. 무효 행 해시는 무시.
- 회귀: 대체 이후 동일 내용 재적립이 새 행으로 부활하는 테스트.

### D3 pending 랭킹 열위·만료 재정의 (속성 띠 전환의 회상 측)
- 회상은 이미 pending을 포함(recall_knowledge 무상태 필터) — 잔여는 랭킹 열위·출력 표시뿐. 쿼리 측만(view·views.sql 불변).
- pending 상태 의존 만료 임계의 속성 시대 재정의: 잠정 속성 보유 행의 최고령 기준 스윕 — maintain --expire-pending과 동일 명령면 유지, 판정 조건만 속성 기반으로.
- **인간 표면 전면 폐기(2026-12-18 사용자 확정)**: pending은 내부 상태로만 존재한다 —
  - hot 헤드라인의 pending 세그먼트·최고령 일수 제거(검수 대기 정보는 `--json`·MCP 등 기계 경로로만 노출). M1에서 도입한 헤드라인 최고령 필드는 본 항으로 제거(짧은 수명 승인).
  - `flint pending` TUI 검수 뷰 폐기 — `--json` 에이전트 경로만 잔존.
  - nudge·스킬의 "검수하세요"류 인간 안내 문구 전부 제거, 검수는 Tier 1 에이전트 전용 의무로 재작성.
  - `flint approve`·MCP flint_pending·shadow-promote는 에이전트 도구로 유지(인간 실행은 금지 아님 — 노출·권고만 제거).

### D4 충돌 후보 상시 노출 (저장 없는 파생)
- 충돌 마커는 저장하지 않는다 — `--conflict-suspects` 판정을 hot 헤드라인·digest가 파생 이용(쿼리 시점 계산, 스키마 무변경).
- hot 헤드라인에 "충돌 후보 N쌍"·pending 최고령 D일 1필드 추가(주입 예산 내).

### D5 승격 provenance 확장 (Tier 1 지지 표면)
- approve 커밋 계약 확장: 판정 근거(후보 id·사유 한 줄) 기록 — `approve: id=N claim X→Y basis=...`.
- 시간 분리 관측: 작성 session_id와 승격 session_id가 같은 승격을 digest가 카운트(독립성 P-D의 실증 표면).

### D6 주간 digest 렌더링
- report에 주간 큐레이션 섹션: 승격·무효화·충돌 해결·정정·독립성 위반 카운트.
- 발화 주체(2026-12-18 확정): **세션 시작 편승 자동 갱신** — SessionStart 훅이 meta `last_digest_at` 7일 경과 시 digest를 자동 생성(파일)하고 주입은 포인터 1줄. 데몬 없음·flint 자기 발화 없음(훅이 호출 주체)·항상 최신. 수동 실행은 언제나 병행 가능.

### D7 선호 충돌 식별 룰 (M3 선행 확정 필요)
- 권고: domain=preference 기준. 자동 승격 제외 목록으로 연결(P-E).

### D8 ADR-0015 속성화 개정 (절차적 선행 포함)
- ADR-0013(신뢰 경계) 개정이 선행 조건(ADR-0015 결정 5).
- 노출 기준을 상태에서 "검수 통과" 속성으로 재명세하되 부여 주체(차세션 검수)를 명시.
- 기존 문언-구현 괴리 정리 포함: 결정 4는 pending 배제를 말하나 active_knowledge 뷰는 invalid_at만 필터 — 문언과 뷰를 정합.
- pending 상태 폐지 후에도 브리지 회수 경로(import→pending 인박스→approve)가 생존하도록 회로를 속성으로 재명세.

## 6. 합성 시나리오

- **A 일반.** 에이전트가 project-alpha 절차 적립(claim 제안→pending) → 차세션 hot 노출 → 편승 검수가 후보 명령 소비·승격(근거 기록) → digest 1행.
- **B 재적립.** 동일 주제 재적립 → dup-suspects 후보 → 차세션 supersede(계보 기록·승인 필요 경로 유지).
- **C 대체 부활.** 옛 지식이 supersede된 뒤 동일 내용 재적립 → 활성 우선 조회로 새 행 부활(D2).
- **D 선호 충돌.** "보고 주기는 금요일" 선고 vs 상충 발언 → 예외 큐 즉시 → 사용자 판정.
- **E 사실 모순.** "엔진 포트 6433" 활성 vs "6434" 신규 → conflict-suspects → hot 충돌 후보 노출 → 검수 세션이 시점·출처 비교 → 최신 확정 supersede, 판단 불가 시 보류+digest.
- **F 쓰레기.** topic "x"·summary "y" → D1 게이트 exit 3 거부.

## 7. 지표(GSM 후보)

- 검수 체류 p50/p95 — 일 단위에서 시간 단위 수렴.
- 후보 명령 소비율(Tier 1이 처분한 후보 / 발견 후보).
- 예외 큐 도달 빈도 — 희소 유지.
- 오처분 정정 건수(digest 발견) — 상승 시 층 강화 트리거.
- 독립성 위반 카운트(동일 세션 작성·승격) — 0 유지.

## 8. 리스크·완화

| 리스크 | 완화 |
|---|---|
| Tier 1 미이행(pending 부활) | hot 상시 노출 + 만료 스윕 + digest 잔존 — 3겹 상한 |
| Tier 1 판단 오류 | maintain 계보 가역성 + digest 사후 발견 + 정정 건수 지표화 |
| 선호 오염 | D7 식별 룰의 자동 승격 제외(P-E) — 룰 확정은 M3 선행 |
| 독립성 훼손 | D5 session 분리 관측(위반 카운트 지표) |

**안 만드는 것:** 전용 리뷰 에이전트 상시 운영 · 내장 LLM 판정 · 사실 모순 자동 판정 · 신규 데몬 · 신규 유사도 커맨드.

## 9. 선행 계열과의 관계

- v1.49(recall-baseline)·v1.50(recall-inflow)·v1.52(curation-meta-loop): 본 안의 기반 — §1 선점 목록 참조. 잔여 델타는 이 위의 완결.
- v1.17 echo(만남 판정): 후보 제공 원칙 승계, 확정 주체만 에이전트로 교체.
- ADR-0015(브리지)·ADR-0013(신뢰 경계): D8에서 개정(선행 순서 준수).
- 뷰 계약: views.sql 단일 소스 불변 — 본 안의 모든 필터는 쿼리 측.

## 10. 마일스톤(파동 표면 명시)

- **M1 = 이번 빌드.** D1(길이 게이트)+D2(dup 상태 수반 수리)+D4(hot 노출 확장: 충돌 후보 수·pending 최고령일).
  파동: lib/store/thresholds.go 등록표 · docs/TUNING.md · docs/contracts/cli.md(게이트·hot 행) · docs/METRICS.md(핫 라인 계약 변경분) · doctor 검사 등록(신규 없음 확인) · usage 브리지 가드(커맨드 무변경 확인) · doclint.
- **M2.** D3(pending 랭킹 열위·만료 재정의 + 인간 표면 전면 폐기 — hot pending 세그먼트·TUI 검수 뷰·안내 문구) — recall 베이스라인 회귀(mrr·bytes-cap 게이트) 동반.
- **M3.** D5(provenance)+D7(선호 룰 선행)+D8(ADR-0013→0015 개정) — approve 커밋 계약·cli.md.
- **M4.** D6(digest 렌더링)+§7 GSM 지표 — report·METRICS·doclint.

## 11. 결정 사항(2026-12-18 사용자 확정)

1. 이력성 기록 적립 정책 — **현행 유지**: 적립 허용 + claim=event 고정 + 회상 기본 제외. 관측 후 부ви 문제 발생 시 재론.
2. D7 preference 식별 룰 — **domain=preference 기준** 확정. M3 자동 승격 제외 목록에 직결.
3. D1 하한 기본값 — topic 2·summary 8 rune(M1 실현 확정).
4. digest 발화 주체 — **세션 시작 편승 자동 갱신** 채택(수동 기각·OS 스케줄러 기각 — D6 참조).
