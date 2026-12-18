# flint 기록 기준 카탈로그 — 무엇을 저장하고 무엇을 저장하지 않는가

- **날짜**: 2026-10-22
- **상태**: v0.4 기획 확정 · v2(2026-10-22): 절차 기억·증류 루프 추가(레퍼런스 기반)
- **적용 대상**: `flint write`를 호출하는 모든 에이전트(CLI·MCP 공통)

---

## 1. 기록 유형 카탈로그 (knowledge)

기록할 가치가 있는 정보 8종 — 우선순위 순:

| # | 유형 | 정의 | 예 | confidence 기본 |
|---|---|---|---|---|
| 1 | **확정 결정** | 되돌림 비용이 있는 선택 + 그 이유 | "백업은 pg_dump 실패로 자체 SQL덤프(ADR-0002)" | 0.9 |
| 2 | **사용자 교정** | 사용자가 내 접근을 수정한 사실 + 수정 후 규칙 | "리스트는 5개 상한이다" | 0.95 |
| 3 | **사용자 선호** | 반복 적용되는 취향·제약 | "출력은 한국어, preamble 금지" | 0.9 |
| 4 | **환경 제약** | 이 머신·이 저장소에서만 참인 사실 | "호스트 5432는 로컬 Postgres 선점(ADR-0001)" | 0.9 |
| 5 | **실패 학습** | 시도→실패→원인 (되풀이 방지) | "pg_dump는 REPEATABLE READ 미지원으로 실패" | 0.85 |
| 6 | **프로젝트 상태** | 진행 중 작업의 현재 위치·다음 단계 | "v0.3 mcp 완료, 릴리스 대기" | 0.85 |
| 7 | **외부 사실** | 재조회 비용이 큰 참조 정보 | "Doltgres 1.4.0의 dolt_backup 미지원" | 0.8 |
| 8 | **절차(플레이북)** | 2회 이상 성공한 작업 절차의 증류 — 트리거→단계→완료조건 | "Doltgres 충돌 재현: TCP 프록시로 첫 전송 차단→…" | 0.9 |

session(kind=session)은 세션 단위 요약, project(kind=project)는 프로젝트 생애주기 상태 전용.

## 1a. 자가발전 루프 (v2 — 경험→증류→재사용)

Voyager 스킬 라이브러리·AWM·ReasoningBank의 공통 구조를 flint 계약에 맞게 축소:

```
session(episodic 기록) → maintain 세션에서 패턴 탐지
  (성공 2회 반복 or 실패→성공 전환) → 플레이북 후보 제안(사람/에이전트 승인)
  → knowledge 유형 8로 write → 작업 시 read로 검색·적용
  → 사용 로그(used_at·성공/실패) → 성공률 기반 유지·무효화
```

- **플레이북 summary 계약**: `조건 → 단계(번호) → 완료조건` 3단 구성.
- **사용 기반 강화**: 플레이북 적용 결과는 done 시 기록 — 성공률 하락 플레이북은 maintain 무효화 후보.
- **증류는 반드시 관측 후**: 미검증 절차는 confidence<0.8 pending으로만 존재 가능(안티골 5와 정합).

## 2. 안티골 — 저장 금지 5종

1. **코드·구현 자체** — git이 소스 오브 트루스. "무엇을" 아닌 "왜"만.
2. **일회성 산출물** — 재사용 없는 명령 출력·중간 계산·임시 파일 내용.
3. **Obsidian 원본 복제** — §1 단방향 흐름 위반. 인덱스·요약만.
4. **민감정보** — 자격증명·토큰·비밀번호(백업 파일로 새어나감).
5. **추측·미검증 가설** — confidence<0.8로 쓰되 내용 자체가 검증 불가능한 소문이면 쓰지 않는다.

## 3. 단위·명명 규칙

- **1레코드 = 1사실**: 독립적으로 무효화 가능한 최소 단위. 두 사실이 함께만 의미 있으면 병합, 아니면 분리.
- **summary**: 한 줄(80자 절단 전에 의미 완결). "X는 Y다" 형태 — "Y에 대해" 금지.
- **topic**: 주제명(명사구, 검색 키워드 관점). "flint 저장소"처럼 재사용되는 안정 명칭.
- **entity**: 사실의 주체(시스템·프로젝트·사용자 중 하나, 소문자).

## 4. 어휘표 (tags·domain 표준)

- **domain**: `main`(기본)·`infra`(환경·도구)·`preference`(사용자 선호)·`decision`(레거시 호환) — 4종.
- **결정 기록의 정준 경로는 `tag='adr'`**(v0.24.2 — hot_view '최근 결정' 팔은 tag 기준으로 판정한다. domain='decision'은 실사용 0건으로 레거시).
- **tags** 소관(필요시 확장하되 본 표에 먼저 추가):
  `adr`(결정 기록)·`correction`(교정)·`failure`(실패 학습)·`env`(환경)·`process`(작업 방식)·`contract`(계약·인터페이스)·`playbook`(증류된 절차)
- **기계 부착 소스 태그**(사전 등록): `flint write`가 소스별로 자동 병합 부착하는
  `hook`(수집 통로)·`mcp`(MCP 통로)·`pattern`(절차 후보)·`curation`(캡처 정책 후보)·`vault_digest`(볼트 요약 적립).
  사전 등록 태그이므로 해당 소스 write의 `unknown tag` 경고는 발생하지 않는다(사용자가 직접 지정해도 동일).
- **변동성 3계층 태그**(v1.13.0 — 감쇠 차등 적용, 태그 없음=일반 기존 동작):
  `vol:immutable`(감쇠 면제 — effective=score 유지·last_recalled만 갱신)·
  `vol:conditional`(기존 감쇠 승계 — 조건부 지식임을 문서화로만 표시, 면제는 immutable만)·
  `vol:volatile`(기존 감쇠 배율 승계). 콜론 포맷은 사전 등록 전용 — 콜론이 든 사용자 태그 토큰은 거부된다(vol:*는 본 표 등록 태그로만 존재).
- **변동성 자동 분류 제안**(v1.22.0 — `maintain --age-audit` 행의 `suggested_vol`,
  제안 전용): topic·tags 키워드의 결정론 매핑으로 3계층 중 하나를 제안한다.

  | 매칭 순서 | 키워드(topic+tags, 대소문자 무시 부분 일치) | 제안 |
  |---|---|---|
  | 1 | adr · decision · decided · history · immutable · 결정 · 역사 | `vol:immutable` |
  | 2 | version · path · command · tool · 버전 · 경로 · 명령 · 도구 | `vol:volatile` |
  | 3 | (미매칭 기본값) | `vol:conditional` |

  다중 매칭은 **immutable > volatile > conditional** 고정 우선순위로 확정한다
  (immutable급 행이 우연한 volatile 키워드로 강등되지 않는다). 제안은 보고
  자료일 뿐 — `vol:immutable` 감쇠 면제의 자동 부여는 승인제 원칙과 충돌하므로
  채택은 기존 write 승인 경로를 거친다(사전 3종 자체는 무변경).
- **conditions 조건 태그**(v1.22.0 — 스키마 v17 `knowledge.conditions`):
  `flint write` stdin의 선택 `conditions` 문자열(≤500 룬, 스키마 검증)이 행에
  그대로 저장된다. 조건부 지식의 재검토 조건("Go 1.26 한정" 등)을 적어두는
  칸으로, `maintain --recheck N`이 vol:* 계층과 함께 이 값을 보고한다.
  conditions는 `hashVolatile` 제외 대상이다(valid_at·ts·relations 선례) —
  같은 본문 ±conditions는 동일 해시로 중복 재전송 멱등이 유지된다.
- **재확신(reaffirm) 처분**(v1.22.0): 여전히 참인 조건부 지식을 재검토했음을
  기록하는 처분 — `maintain --reaffirm (--id N | --ids 1,2) --yes`가
  `valid_at`을 now()로 리셋하고 `maintenance_runs`(kind=reaffirm)에 이력을
  남긴다. 무효화(--invalidate)·병합(--merge)과 나란히 하는 세 번째 처분으로,
  승인(`--yes`) 없이는 실행되지 않는다.
- **knowledge 행의 kind 열 값 집합**(v1.24.0 — 스키마 v19): `preference`
  (사용자 선호·교정 규칙) 또는 `fact`(그 외의 검증된 사실), 미지정 NULL
  (미분류 허용). `flint write` stdin의 선택 입력 키 **`knowledge_kind`**로
  받아 열에 매핑한다 — 레코드 판별자 rec["kind"]="knowledge"와는 별개
  키다(키 분리 규칙). 어휘 밖 값은 스키마 검증으로 거부되며, 값 집합 확장은
  차기 버전에서만 이뤄진다(v1.24.0 룰링 — 2종 확정). 교정 출처
  (source=="correction") write는 kind값별로 `correction_preference`·
  `correction_fact` 카운터에 분기 적립된다(D2).
- **source_path 관례**(v1.24.0): 지식의 근거 문서 경로(vault 파일 등)를
  `flint write` stdin의 선택 `source_path` 문자열로 남긴다. 개인 절대경로
  대신 저장소 상대경로·합성 경로 관례를 따르고, 값은 저장 전 살균된다.
  `maintain --recheck N` 실행 시 source_path가 일치하는 vault_files 행의
  `content_changed_at` 소거가 자동 수반된다(행 연결 승격). conditions와
  같이 content_hash 제외 대상 — 같은 본문 ±source_path는 중복 재전송
  멱등이 유지된다.
- **병합·환류 감사 사용법**(v1.24.0): `maintain --merge-audit`는 활성 행
  상호 multiset Dice ≥ `conflict_dup_threshold`인 중복 쌍을 점수순으로
  리스팅한다(비용 추정 동반 — 스캔 상한 `suggest_scan_cap`). `maintain
  --recall-audit`는 같은 topic의 무효화·대체 행 중 회상 이력
  (`recall_events`)이 `recall_audit_min_bad`(기본 2) 이상인 활성 행을
  나쁜 회상 수 내림차순으로 리스팅한다. 둘 다 **리스팅만** — 처분은 기존
  승인제 서브커맨드(--merge·--supersede·--invalidate·--reaffirm)로
  위임된다(decay-audit 관례).

## 5. confidence 의미론

| 구간 | 의미 |
|---|---|
| 0.9~1.0 | 문서·사용자 발언·실측 근거 |
| 0.8~0.89 | 세션에서 확정했으나 단일 출처 |
| <0.8 | 추정 → **pending**(검수 게이트 진입, 승인 대기) |

## 6. 수명 규칙 (valid_at·invalid_at)

- **환경 제약(유형 4)**: 환경이 바뀌면 사망하는 사실 — invalid_at 후보 1순위.
- **무효화는 `maintain --invalidate --reason` 전용** — write 경로에서 갱신 금지(부록 계약).
- 프로젝트 완료(project status=done)는 레코드 무효화가 아니라 상태 갱신.

## 7. 시딩 정합

`data/seed.jsonl`의 모든 레코드는 본 카탈로그의 유형·어휘표를 따른다(검증: `docs/tuning_test.go`와 동일 grep 방식 — v0.4에서 `flint write` 시 어휘 경고로 승격).

## 8. 레퍼런스 (v2 근거)

- Voyager 스킬 라이브러리 — 절차 기억으로 파인튜닝 없이 자가발전, 재해 학습 없음 (arXiv:2305.16291)
- Agent Workflow Memory — 궤적에서 "작업 레시피" 유도·재사용, 분포 이동에서 +8.9~14.0pt (arXiv:2409.07429)
- ReasoningBank (Google, 2025) — 성공·실패 양쪽에서 범용 추론 전략 증류
- Memory in the Age of AI Agents 서베이 (Hu et al. 2025) — 기능적 분류: Factual(사실) vs Experiential(경험·스킬)
- mem0 — 추출→갱신 파이프라인(ADD/UPDATE/DELETE/NOOP) — flint maintain 세션의 선례
- Anthropic 컨텍스트 엔지니어링 — 주입은 예산 내 큐레이션(compaction·메모리 도구) — flint hot과 정합
