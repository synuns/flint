# v1.47.0 스펙 — 인간 문서 digest 입구·links 계약 확장 (2026-12-02)

상태: approved — 기획 리뷰 게이트 통과(독립 리뷰 APPROVED-WITH-FIXES 반영 완료·2026-12-02)·빌드 진행
원천: 2026-12-02 영상 대조 리서치(사용자 지시 — 지식 체계·수집 플로우 전면 점검)·
knowledge-pipelines §4·§8·지식 성장 모델(v1.38.0)·릴리스 스코프 §1 vault-bridge 실적
준수: 비간섭 5원칙·K원칙(pipelines §0)·단방향 규칙(옵시디언→flint는 인덱싱·요약만,
복사 금지)·튜닝값은 코드 기본값+meta 오버라이드·실DB 수치 비인용
사용자 결정(2026-12-02): ①digest+links 통합 기획 ②입구는 에이전트 계약 유도
(v1.36.0 교정 입구 B안 승계 — 신규 훅 금지) ③전용 digest 커맨드 미채택

## 0. 목적

영상 대조 리서치에서 도출된 잔여 갭 2건을 메운다.

- **인간 생성 문서를 claim 축 지식으로 소화하는 전용 입구** — 현재 vault 파일은
  "참조 가능한 원본"(vault_files 색인·RRF 회상)까지만이고, 인간 문서를 pending
  지식 후보로 적립하는 경로는 에이전트 세션 종료 판정의 간접 적립뿐이다.
  영상의 "AI가 원본을 읽고 노트를 쓴다"의 정면 구현.
- **links가 전부 수동 생성** — 쓰기 echo가 근사 이웃 후보를 적립해도 관계
  (knowledge_links)로 이어지는 회로가 없어 그래프가 성장하지 않는다.
  그래프가 비면 `read --related`도 빈손.

digest가 links의 성장 원천이 되는 구조 — 소화 시 echo 이웃에서 관계를 같이
판정하면 한 번의 문맥 재구축으로 두 갭이 같이 닫힌다(만남 순간 판정 원리).

## 1. 현행 지반 — 신규 부품 최소의 근거

| 부품 | 상태 | 위치 |
|---|---|---|
| knowledge_links 테이블·어휘 4종(refines/supports/contradicts/duplicates) | v1.20.0 done | lib/db/admin.go:619 |
| write payload `relations` 배열 — 행 적립과 links 1커밋 | v1.20.0 done | lib/knowledge/write.go parseLinkSpecs |
| `read --related <id>` 1-hop 이웃 회상 | v1.24.0 done | lib/knowledge/read.go:330 |
| 쓰기 echo — 근사 이웃(id·스코어) 응답 첨부·echo_candidates 적립 | 실현 | write.go scanEcho·persistEchoCands |
| `flint index --vault` vault_files 색인·read RRF 통합·content_hash 근원 변화 낡음 신호 | v1.21.0/v1.22.0 done | lib/vault/scan.go·lib/cli/index.go |
| source_path·origin provenance 열 | v1.24.0 이월분 실현 | lib/db/admin.go:867 |
| source 등록표 — 코드 단일 소스·스키마 CHECK 없음 | 실현 | write.go:104 sourceRegistry |
| 품질 검증자 — 세션 원문 복사 기계 거부 | v1.38.0 done | write 파이프라인 내장 |
| Δ≠0 판정·유한 보류(pending)→승격 심사→사후 증명 3단 | v1.38.0 done | 수집 3단 |

## 2. 설계 A — vault_digest 계약 입구

원칙: 입구 다각화·종점 수렴(pipelines §4). 세션 경유 수집의 자연 확장 —
**새 하네스 훅 0·새 커맨드 0**.

- **A1 source 어휘 확장** — sourceRegistry에 `vault_digest` 추가(write.go:104,
  코드 단일 소스·스키마 마이그레이션 불필요). 기본 confidence는 thresholds
  신규 키로(초안 0.6 — correction 0.7과 세션 0.5 사이: 사람 원문 기반이지만
  적립은 에이전트 요약). confidence<0.8 → pending(유한 보류)·승격은
  `flint approve` — 수집 3단 그대로.
- **A1-MCP 표면 동기화(독립 리뷰 HIGH-1)** — 현재 lib/mcp/tools.go dispatchWrite가
  `--source mcp` 하드코딩이라 flint_write로 vault_digest 기입 불가. MCP payload의
  source 전달을 허용하고 등록표 검증을 재사용한다 — CLI와 동일 신뢰 모델(선언
  값은 등록 어휘로 한정·위조 방지는 감사 레지스터가 아니라 검증이 담당)으로,
  MCP 전용 세션(스킬 3규칙의 flint_write 경로)이 digest 계약에서 배제되지
  않도록 한다. 이 작업 누락 시 MCP 경로가 전 source를 `mcp`로 오라벨링해
  digest 계측(D2)이 오염된다.
- **A2 SKILL·계약 문서 추가**(flint-plugin skills + docs/contracts/cli.md 동반):
  - 트리거: 에이전트가 vault 원본을 접촉(index·read로 파일 참조 획득)했고
    사용자가 소화를 지시했거나 Δ≠0이 명확할 때.
  - 분해 규칙: 원본을 읽고 claim 단위로 분해 — **한 write=한 claim**
    (decision/procedure/lesson/event 축 선택 — 영상의 "한 노트=한 개념"과
    claim 그래뉬러리티 정합). 요약만 적립·원문 복사 금지(품질 검증자가 기계 거부).
  - payload: `source=vault_digest`·`source_path=원본 경로`·`origin=원본 식별자`
    — provenance로 낡음 신호 ⑤(근원 변화)와 연결되어 원본 개정 시 재점검 큐 대상
    (recall_burst 조인이 vault_files.path = source_path로 실동작 — pending은
    승격 후 진입·지연 JOL 정합). source_path는 export 4형식에 미포함(schema상
    해시·경로 제외 관행 승계 — provenance는 DB 로컬·독립 리뷰 LOW-5 명시).
  - echo 응답의 근사 이웃에 관계성이 보이면 relations 첨부(§3) — 관계 판정은
    에이전트 몫·확정은 지연(승격 시점 — 지연 JOL 규칙 승계).
  - 경계: vault_files를 대체하지 않는다 — 파일 참조 회상은 유지, digest는 그
    위의 파생 claim 계층(단방향 규칙: 요약만·복사 금지 — 원본은 옵시디언 SoT).
- **A3 품질·빈도 가드**:
  - 원문 복사 거부 — 기존 품질 검증자 재사용(신규 부품 0).
  - 빈도 상한 — session_knowledge_days 패턴 준용 thresholds 키(초안 -1 끔,
    활성 여부는 착수 시 실측 판단).
  - Δ≠0 판정 — 기존 세션 종료 계약과 동일 질문("이 write가 다음 행동을
    바꾸는가"). 세션 요약 원문 복사와 동일한 실패 모드를 digest가 재현하지
    않도록 계약에 명시.

## 3. 설계 B — links 계약 확장 (echo→relations)

- **B1 계약**: write echo가 근사 이웃(id·topic·score·relation)을 응답에 첨부
  (withEcho — echo 배열)하고, 에이전트가 관계 4종 중 해당하는 것을 판정하면
  write `relations`로 동시 적립 — NOOP/UPDATE(supersede)/ADD 판정과 같은
  순간에. echo의 relation 필드는 기계 제안(duplicates·contradicts 휴리스틱)이고
  확정은 에이전트 몫 — 제안과 확정의 역할 구분을 계약에 명시. 기계 자동 삽입
  없음(관계 판정은 문맥 판단 — P1·K5 정합).
- **B2 링크의 수명 정합**: 링크는 소유 행과 같이 시작하고 승격 시 함께 유효화.
  구현 세부는 착수 시 확정 — (a) knowledge_links 상태 열 추가(additive) vs
  (b) 소유 행 상태 승계(from_id 행이 pending이면 링크 미표시). 초안은 (b) —
  스키마 변경 0. **단 (b)만으로는 불충분(독립 리뷰 HIGH-2)**: active_knowledge
  뷰는 `invalid_at IS NULL` 한정이라 pending 행을 포함하므로, 현재
  BuildRelatedRead(lib/query/read.go:675)는 pending 링크를 그대로 표시한다.
  (b) 채택 시 BuildRelatedRead 양측 조인에 `status='active'` 필터를 추가한다
  (쿼리 변경·뷰 불변 — 회상 품질의 active 한정 유지).
- **B3 계측** — D1 확장: echo→links 전환율·관계별 분포(daily 플랫 카운터·
  주간 rollup — 파생 비율 금지 규약). digest 계열 D2 준용: vault_digest 적립
  건수·승격률·원문복사 거부율. 전부 기존 카운터 회로 편승 — 신규 이벤트 테이블 없음.
  **소비처 확장 필요(독립 리뷰 MEDIUM-3)**: RecordUsageCount는 source별 카운터를
  동적으로 적립해도 소비처가 MeteringKindRegistry 고정 목록 순회
  (lib/ops/diagnosis.go)라 새 키가 보고서에 노출되지 않음 — usage·curation
  그룹 레지스트리 확장을 작업 목록에 포함한다.

## 4. 스키마·임계값 비용

- 스키마: 초안 기준 변경 0(B2-b). B2-a 채택 시에만 additive 1열.
- thresholds 등록표 신규 키 2~3종: digest 기본 confidence·digest 빈도 상한·
  (필요 시) 계측 보존. 전부 코드 기본값+meta 오버라이드·TUNING §2 문서 동반.

## 5. 미결정 (착수 시 결정 — 자율)

- source 명명 확정(`vault_digest` vs `doc_digest` — 비볼트 문서 포함 여지).
  초안은 vault_digest — 원천이 vault_files 스캔 범위와 일치.
- B2 링크 수명 표현 (a) vs (b).
- digest 기본 confidence·빈도 상한 기본값 확정.
- ~~`read --related`의 pending 링크 취급~~ — 해소(독립 리뷰 HIGH-2): active
  한정을 목표로 확정 — B2-b 소유 행 승계 + BuildRelatedRead `status='active'`
  필터(쿼리 변경·뷰 불변).

## 6. 단계 편성 (초안 — 스코프 문서 갱신 대상)

1. A1+A1-MCP+A2 — source 어휘 확장+MCP source 전달(등록표 검증 재사용)+계약·문서
   (TDD·계약 테스트 동반) — 소형.
2. A3+B1 — 가드+echo→relations 계약·계약 테스트 — 소형.
3. B2(Read 필터 포함)+B3(레지스트리 확장 포함) — 링크 수명 정합+D1·D2 계측 — 중형.
- 버전: **v1.47.0 후보** — v1.46.0(구조화) 발행 후 편성 확정.
  발행 자체는 발행 게이트(사용자 허용제 — 2026-12-01) 별도 대기.
- 개발 실행은 pstack(/poteto-mode·comment-sicko 리뷰)·오케스트레이션은
  superlite — 기존 루프 계약 승계.

## 7. 비목표

- 전용 digest 커맨드(`flint digest <path>`) — 사용자 결정(2026-12-02): 계약
  유도 단일. 소화 판정(Δ≠0·관계)은 에이전트 문맥을 필요로 하므로 결정론
  커맨드가 판정을 대신할 수 없다는 리서치 판단도 일치.
- 멀티홉 회상·PPR(HippoRAG류) — 스코프 문서 비편성(트리거 대기) 승계.
- 녹음·비마크다운 소스 수집 — 옵시디언 SoT 원칙상 외부 형식 변환은 원본 측
  책임. flint는 vault_files 범위만.
- 하네스 신규 훅 — v1.36.0 결정(신규 훅 금지·기존 훅 확장만) 승계.
- vault_files 인덱스의 대체·재편 — 참조 회상 계층은 현행 유지.

## 8. 문서 동반 갱신

- SKILL.md·docs/contracts/cli.md(source 어휘)·TUNING §2(신규 키)·
  PLAN §6(이월 행)·릴리스 스코프 §1·§5(편성 추가)·HISTORY.md(버전 엔트리).
- 스코프 문서 §5 상태 표 정정 병행 — v1.38.0 "building" 잔존(2026-12-02
  확인: 발행·태그 완료) → released/done으로 갱신.
- `make docs-sync` 문서 계약 게이트 통과 조건 포함.
