# 회상 효용 계열 기획 v2 — 지식화 병목 해소·회고 채굴·게이트 반전·회상 확장·효용 측정 (2026-12-10~)

상태: active

> 문서 개정 표기는 이 기획서의 초안(개정1)·리뷰 반영(개정2)을 가리킬
> 뿐 flint 제품 버전과 무관하다. 마일스톤의 제품 버전 배정은 v1.x
> 마이너(v1.49.0+)로 진행한다.
> 초안은 2026-12-10 3각 병렬 리뷰를 통과해 아래처럼 수정되었다:
> 치명 2건 — M2 "TTL 자동 승격"이 기존 pending 노화 의미(만료=폐기 검토
> 권고, lib/knowledge/pending.go verdictFor)와 정면 충돌 → promote-vs-expire
> 경계 반전 설계로 재작성. M3 recall 훅이 "먼저 말하지 않는다" 원칙 정면
> 위반(전례 correction_filter는 쓰기 전용) → 조건부 미니 주입 + ADR 승격
> 결정으로 강등. 중요 — M1-b의 tuning_predictions 재사용 폐기(수치 전용
> 스키마), M5 트랜스크립트 소스의 마스킹 부족으로 단계화, M4 분리
> (회귀 기준선 최전선 이동). 반박 확정 — NULL claim 행은 현 엔진에서
> 회상에 포함됨(실측: recall 비가시 active 행은 event 149행뿐).
> 원칙 상기: 비간섭 5원칙·실DB 수치 비인용(본문 수치는 검증용 합성
> 씰·코드 계층 사실)·튜닝값은 코드 기본값 + meta 오버라이드
> (thresholds.go·TUNING §2). 배치·구조는 docs/contracts/ 계약이 최종 권위.

## 0. 문제 정의

- **P-A 오분류 고착** — `recall_knowledge` 뷰가 `claim='event'` 행을 배제
  하는데 claim은 승격 시점에만 기입 가능하다. 오분류 event 행은 배제
  상태로 고착하며, active 행 claim 재분류 CLI 경로가 없다. 부수 정합
  구멍: approve 게이트는 event 행에 `--claim`을 요구하면서 UPDATE는
  pending 행에만 적용 — active 행에서 요구된 플래그를 무시한 채 성공
  반환(조용한 no-op, lib/db/admin.go `Approve`).
- **P-B 승격 유입 병목** — 사람 게이트 방치 시 회상 풀 마름. 자동
  제안(SuggestClaim)은 키워드 3룰(claim_suggest.go)로 규모가 작고,
  현행 pending 판정은 나이·유사도 기반 *권고*만 낸다(verdictFor —
  promote/merge/expire/hold).
- **P-C 자율 루프 사각지대** — 세션 경계 훅은 메인 세션에만 발화.
  파견 에이전트 루프의 실시간 수집은 구조적으로 거의 불가능하고,
  루프가 남기는 사후 산출물(인시던트 로그·진행 기록·리뷰 패킷)은
  flint와 단결된 채 로컬에 축적된다.
- **P-D compact 산출의 성격** — PostCompact 산출은 세션 *요약*(기록)이지
  *지식*(회상 대상 주장)이 아니며 증류 다음 단계가 없다.
- **P-E 효용 측정 부재** — 회상 품질의 결정론 회귀 기준선·외부 비교
  언어 둘 다 없다.

**전 계열 공통 목표로 추가**: 스키마 상향 0 — 아래 설계는 전부
현 스키마(버전 22) 위에서 동작한다(migration 리스크 제거. 뷰 변경
없음·신규 컬럼 없음). 스키마를 건드리는 안이 나오면 그 자체가
기획 리뷰 의제다.

## 1. 비목표

- LLM 자동 추출·정리(무생성 원칙). 로컬 LLM '제안 전용' opt-in은
  별도 방향 결정.
- 벡터·의미 검색·신규 검색 백엔드(trigger-waiting 유지).
- 게이트 0개화 — 목표는 '차단→감사' 반전뿐.
- **신규 신뢰 등급제** — 기존 쓰기 시점 기제(TierChannel·
  DefaultTierCaps, lib/store/thresholds.go) 확장으로 충분하며 별도
  등급제 레지스트리를 신설하지 않는다. (README v1.36 하이라이트의
  "trust tier registry"는 코드에 대응물이 없는 문서-코드 불일치
  부채다 — M2에서 정리한다.)
- **LoCoMo/LongMemEval 리터럴 도입** — LLM 판정 QA라 결정론·무LLM
  원칙 위반. 지표 이름·보고 형식만 차용한다(§6).
- 원격·다중 사용자 표면(ADR-0013).

## 2. M1 정비 — claim 재분류 경로·제안기 확장

**M1-a claim 재분류 경로 (확정 설계)**
- `flint approve --id N --claim X`: active 행 + 명시적 claim이면 claim만
  갱신·커밋(상태·invalid_at 불변). pending 승격 경로는 현행 유지.
  `--ids` 다건 재분류 지원(approve.go 기존 파서 재사용).
- 조용한 no-op 제거 — 갱신 없음은 명시 보고. exit code 배정: 갱신
  0·대상 없음 1·게이트 위반 3(기존 규칙 승계).
- 감사: 커밋 메시지 계약화(`approve: id=N claim X→Y (reclassify)`) —
  dolt_log에서 claim 이력 질의 가능해야 한다.
- 검증 완료된 무파급 사실(설계 근거로 기록): similarActiveIDs는
  topic 전용(approve.go), derivative tagging은 claim 무관 — 재분류가
  병합 제안·echo에 미치는 영향 없음. NULL claim active 행은 현 엔진
  회상에 이미 포함(실측) — 재분류 대상은 event 행으로 한정해도
  회상 풀 손실 없음.
- 완료 기준: 재분류 회귀 테스트·커밋 감사 포맷 테스트·cli.md·README
  명령 표·i18n 키 갱신. 규모: 1 태스크.

**M1-b SuggestClaim 확장 (재설계)**
- tuning_predictions 재사용은 폐기 — 해당 스키마는 threshold 수치
  예측 전용(trigger·key·cur·new·pred_*, lib/db/autotune_shadow.go).
- 관측 경로 신설: `flint retrospect --dry-run`류의 제안 리포트와
  동일한 "dry-run 제안 출력" 표면으로 claim 제안 정확도를 관측한다
  (신규 테이블 불필요 — dry-run 출력을 합성 평가 스크립트가 채점).
- 정답 레이블 원천을 먼저 정의한다(완료 기준의 전제): 합성 픽스처
  코퍼스 + 과거 승격 이력(approve 커밋 로그)의 2원 채점. 레이블
  없으면 "지표 판정 후 반영"은 검증 불가다.
- 어휘는 코드 상수 유지(claim_suggest.go) — meta 오버라이트 대상
  아님을 명시(튜닝값 아님, 분류기 상수).
- 완료 기준: 채점 스크립트·기준선 정확도 기록·어휘 확장 판정.
  규모: 2~3 태스크.

## 3. M5 회고 채굴 — `flint retrospect` (단계화)

**표면·내부 구조 (확정 방향)**
- 신규 표면 `flint retrospect` + 내부는 import 계열 파이프라인 재사용:
  어댑터 → EnforceClaimPending → evidence 게이트 → pending 착지.
  증분 재채굴 방지는 vault index의 snapshot-diff 패턴(content_hash
  기반, lib/vault/scan.go)을 차용한다. distill 확장은 부적합(판독
  대상이 knowledge 테이블 한정 — 계약이 다름).
- evidence 게이트 호환 확인: rule-type 요구는 origin 또는 source_path
  + status(lib/knowledge/write.go) — `origin=retrospect:*`로 통과.
  단 현행 게이트는 import 경로에만 시행되므로 retrospect 경로에도
  *동일 게이트 시행*을 명시한다.
- idempotency: content_hash 도메인에 근거 id(커밋 해시·인시던트 id)를
  포함 — 재실행 중복 pending 방지(derivative hash domain 사고의
  채굴 적용).
- 명령 시그니처: `flint retrospect [--since T] [--source git|incident|
  transcript] [--dry-run] [--budget N]` — **dry-run 기본**, --json
  출력, exit 규칙 승계(0/1/2/3). 즉시 적입은 --commit 명시 시만.
- 스키마 상향 0 — origin은 자유 문자열, 근거는 source_path 단일
  문자열(다중 근거는 세미콜론 결합, 신규 컬럼 불가 원칙).
- 소스 등록 처: 결정 질문 Q2 참조.

**소스 단계화 (마스킹 위계 반영)**
- **1단계(git·인시던트)**: 루프 인시던트 로그(구조화 JSONL — kind
  분류 완료)·git log(fix+회귀테스트→lesson, 계획·ADR→decision,
  런북 변경→procedure). 인시던트 rule-block/rule-rewrite → lesson.
- **2단계(트랜스크립트 — 조건부)**: SanitizeText(lib/store/sanitize.go)
  현 범위(제어문자·thinking/analysis 블록·홈경로·이메일)는 트랜스크립트
  채굴에 부족 — 실명·전화번호·DSN·토큰류·URL 쿼리가 미커버.
  **마스킹 확장 태스크가 완료된 뒤에만 착수**한다(개인 데이터
  불침투 원칙의 전제 조건).
- 교정 정규식 단일 소스화: correction_filter.sh의 bash 정규식을 Go로
  이식할 때 이중 유지 방지 — 정규식 테이블을 Go 단일 소스로 두고
  스크립트가 참조하는 형태(M5 스코프 포함).
- 관측: weekly_rollups 신규 metric retrospect_in·retrospect_promoted
  (lib/db/rollup.go·METRICS.md·registry-sync 게이트 통과 포함).
- thresholds: retrospect_budget(런당 상한)·retrospect_min_runes.
- M5-D 디스커버리 유지: 파견 에이전트 훅 미발화 실증(발화 관측).

완료 기준: 어댑터 2종(1단계)·dry-run 리포트·idempotency 회귀·
게이트 시행 테스트·metric 등록. 규모: 4~6 태스크(2단계 별도).

## 4. M2 게이트 반전 — promote-vs-expire 경계 반전 (shadow 선행)

**의미 충돌 해소 (재설계 핵심)**: 현행 체계에서 pending 노화는
'폐기 검토' 권고다(pending_age_days 7 → "expire review",
verdictFor) — v1 초안의 "TTL 경과=자동 승격"은 같은 축에 반대 의미를
붙이는 것이었다. 재설계: 나이 경계에서 *promote-vs-expire 판정을
관측로 반전*한다.

- **채널·상한 (기존 메커니즘 확장)**: TierChannel에 `auto` 채널 추가
  (origin `auto:retrospect`·`auto:ttl` 등 매핑) + DefaultTierCaps에
  auto 채널 보수적 confidence 상한. 신규 등급제 없음(§1).
- **랭킹 페널티 (RRF 6번째 신호)**: 회상 랭킹에 origin 기반 페널티
  신호 추가(rrfSignalNames = match·read_count·jamo·topic에 1개,
  lib/query/read.go) — 사람 승격 행과 자동 승격 행의 랭킹 구분.
  K3 정합: 회상 예산을 미검증 행에 균등 지출하지 않는다.
- **shadow**: 나이 경계(3d/7d)에서 자동 승격 *했다면*의 결과를
  시뮬레이션 — 승격될 행·이후 무효화율을 dry-run 리포트로 관측
  (M1-b dry-run 표면 공유). auto 전환 판정은 **무효화율 상한 수치를
  문서에 못박는다**(Q1에서 확정) — 임계값 없으면 게이트 리뷰 불가.
- **키 배정**: 기존 pending_promote_days/pending_promote_min_runes는
  '권고'로 잔존시키고 자동 승격은 별도 키(pending_autopromote_days
  등, 기본 = 비활성 0=off)로 둔다 — 기존 의미 재정의 없음.
- **롤백**: auto 승격 행 일괄 철회 경로(origin 마커 쿼리 →
  invalidate 배치, 명령 1회)를 완료 기준에 포함.
- K2 3조건 유지: 증거 동반·사후 무효화 회로 등록·랭킹 상한.
- 완료 기준: shadow 리포트·auto 전환 판정 기록·poisoning 회귀
  통과·롤백 경로 테스트·metric(auto_promoted·auto_invalidated).
  규모: 3~4 태스크.

## 5. M3 회상 확장 — event 완화(쿼리층)·조건부 미니 주입

**event 완화 — 쿼리층으로 강등 (뷰 동결)**
- recall_knowledge 뷰는 변경하지 않는다(views.sql 단일 소스·자가치유
  계약 — 변경 시 전 소비자 파급). 대신 read가 *강한 일치*일 때만
  event 대상 2차 쿼리 UNION + 순위 페널티 + top-N 상한
  (thresholds: event_recall_max·event_recall_min_score).
- **착수 조건부**: M1(재분류)+M5(채굴)가 오분류 event 풀을 줄인 뒤
  잔여 규모를 관측해서 뚫고 들어갈 가치가 확정될 때만 착수.
- 완료 기준: 랭킹 회귀·zero/near 지표 감시 항목. 규모: 2 태스크.

**조건부 미니 주입 (recall 훅 재설계 — ADR 승인됨 2026-12-10, 사용자 결정. ADR 문서화·계약 테스트는 완료 기준에 유지)**
- 원칙 변경이다: "flint는 먼저 말하지 않는다"의 예외 조항을 ADR로
  못박는다 — *확실할 때만 아주 작게*: 매치 강도≥역치일 때 top-1,
  K-rune 상한, 세션 예산 차감, 타임아웃·실패 무음(skip exit 2),
  off 스위치(환경 변수). 전례 correction_filter의 비간섭 패턴
  (>/dev/null·|| true·off) 승계.
- 선행 문서 빚: docs/contracts/hooks.md는 3훅만 다룬다 —
  UserPromptSubmit 절을 신설하며 교정 필터를 포함해 정리한다
  (M3 착수 전 1 태스크).
- 토큰 회계: 주입 bytes를 read_events.bytes와 구분 집계(hot와 별도
  귀속) — 최소 주입 원칙의 효과 측정 가능성이 완료 기준.
- 완료 기준: ADR 채택·hooks.md 계약 갱신·비간섭 계약 테스트(예산
  소진 시 0주입·실패 무음)·회계 분리. 규모: 3 태스크 + ADR.

## 6. M4 효용 측정 — 분리 (기준선 최전선·보고 말단)

**M4a 회귀 기준선 (최전선 이동 — M1-a·M3보다 먼저)**
- 기반 실재: tests/regression/recall_ground_test.go(합성 시드·
  exact-match reach 판정·엔진 격리). 이것을 확장: claim 혼합
  코퍼스(decision/procedure/lesson/event + NULL)·mRR·토큰 예산
  대비 지표. 판정은 전부 결정론.
- 회상 랭킹을 건드리는 변경(M1-a·M2 RRF 신호·M3)의 회귀 게이트로
  CI 편성 여부 판정 포함(release_gate ↔ make ci 패리티 원칙).

**M4b 외부 비교 보고 (말단)**
- LoCoMo/LongMemEval은 *지표 이름·보고 형식만* 차용(회수율·mRR·
  예산 대비) — 판정은 M4a의 결정론 채점. 외부 시스템과 비교 가능한
  언어 확보가 목적.

규모: M4a 2 태스크(선행)·M4b 1 태스크(말단).

## 7. M6 병렬 조정 — 브리프-라이트 루프

서브에이전트 경로는 훅이 발화하지 않으므로(§0 P-C) 프로토콜 기반만
가능하다 — M3 미니 주입 ADR(Q4) 결과와 무관하게 독립 진행한다.

```
파견 전   코디네이터: flint brief <과제 키워드> → 파견 프롬프트에 삽입
작업 중   서브에이전트: flint read <질의> (브리프에 사용 안내 1줄 포함)
회수 시   보고서 → flint write 후보 지식 (공유 세션 라벨)
루프 후   flint retrospect가 아티팩트 일괄 채굴 (§3과 협공)
```

- **M6-a brief 확장**: 열린 work_state(같은 프로젝트 라벨 우선 —
  v1.39 project-first 스냅샷 재사용)를 brief 블록에 포함. brief 기존
  계약 유지 — 마스킹·active-only(지식)·읽기 전용·[flint] 데이터
  블록. 오케스트레이션 아님: 인지(읽기) 한정, 락·예약 없음.
- **M6-b 파견 템플릿 계약화**: flint 코드가 아니라 관례 문서(스킬·
  QUICKSTART·어댑터 문서)에 "파견 프롬프트 = brief 출력 + read 안내
  1줄" 규격. 계약 조항은 docs/contracts/bridge.md 갱신.
- **M6-c 회수 write-back 관례**: 코디네이터가 회수 보고서에서 후보
  지식을 write — 코드 변경 없음(관례 문서).
- 효과: 한 서브에이전트의 발견이 다음 파견 브리프에 즉시 실림(실시간
  전파)·형제 세션 의도 인지(충돌 사전 인지)·실시간+사후 채굴 협공.
- 완료 기준: brief work_state 포함 회귀(마스킹·라벨 스코프)·bridge.md
  계약 갱신·템플릿 문서 갱신·합성 2세션 병렬 실증. 규모: 1~2 태스크
  + 문서. M6-b·c는 M5와 무관하게 즉시 착수 가능.

## 8. 편성·의존 순서 (확정)

```
M4a 기준선   → 랭킹 변경의 회귀 게이트 확보
M1  정비     → 재분류(회상 풀 즉시 확대)·제안기
M5  채굴     → 유입 양 문제 직격(1단계 소스)
M6  병렬 조정 → 브리프-라이트(파견 브리프·write-back 관례·brief 확장)
M2  반전     → M5가 늘린 pending을 소개(하이브리드: 채널·페널티·shadow)
M3  확장     → event 완화는 M1+M5 후 잔여 관측 조건부 / 미니 주입은 ADR 승인 완료·문서화 조건부
M4b 보고     → 말단
```

M5-2단계(트랜스크립트)는 마스킹 확장 완료 조건부로 어디에나 낄 수
있다. 각 마일스톤은 기존 흐름(브레인스토밍→기획→리뷰 게이트→빌드)
승계. M2는 shadow 선행이라 되돌림 비용 0.

1차 편성(M4a+M1) 완료 — 2차 1행(M5 1단계·M6·M2 shadow 1차)은
2026-12-15-recall-m5m6-shadow.md 실행 계획으로 진행 중(2026-12-15).

## 9. 리스크 (갱신)

- **브리프 형제 의도 노출(M6)** — 프로젝트 라벨 스코프·마스킹 유지·
  인지 한정(락 없음)을 계약 테스트로 동결.

- **자동 승격 오염** — auto 채널 상한·RRF 페널티·shadow 무효화율
  상한·poisoning 회귀 4중 방어.
- **회고 개인 데이터 유입** — 1단계 소스(git·인시던트) 한정 착수,
  트랜스크립트는 마스킹 확장 전제. dry-run 기본.
- **미니 주입의 비간섭 침해** — ADR 없이 착수 금지, 예산·무음·off
  스위치를 계약 테스트로 동결.
- **event 완화 노이즈** — 쿼리층 상한·잔여 풀 관측 조건부.
- **문서-코드 부채 확대** — trust tier registry README 정리(M2),
  hooks.md UserPromptSubmit 절(M3 전)을 각 마일스톤 완료 기준에
  포함해 부채가 남지 않게 한다.

## 10. 결정 질문 (기획 리뷰 게이트 의제)

1. **M2 무효화율 상한 수치** — auto 전환 판정의 임계값(관측 없이
   못박을 수 없으므로 shadow 1주기 분량의 합성 기준 제안 포함).
2. **M5 소스 등록 처** — config.json 확장 vs `retrospect --add-source`
   플래그 저장(config 스키마 변경은 contracts/engine.md 파급).
3. **M1-b 정답 레이블 원천 확정** — 합성 코퍼스+과거 승격 이력 2원
   채점으로 충분한지.
4. ~~**M3 미니 주입 ADR**~~ — **해결(2026-12-10 사용자 승인)**: 예외
   조항 채택. ADR 문서화·계약 동결은 M3 완료 기준에 잔존.
5. **retrospect 다중 근거 인코딩** — source_path 세미콜론 결합 vs
   최다 1근거 제한(단순화).
