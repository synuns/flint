# flint plans — 활성 색인 · 수명주기

> 에이전틱 관리 진입점. 세션(하니스 무관)은 이 표를 먼저 읽고 필요한
> 플랜 전문만 로드한다(progressive disclosure). 색인·헤더 정합은
> internal/doclint 게이트(plans_index_test.go)가 강제한다.

## 활성 색인

| 플랜 | 상태 | 요약 | 다음 액션 | 갱신 |
|---|---|---|---|---|
| `2026-11-21-flint-release-scope.md` | active | 전체 릴리스 스코프 v1.19.0~v1.31.0 — 13 릴리스 편성(2026-11-23 v2.0.0 취소·계열별 3분할)·완료 루프 계약(§4)·상태 표(§5) | 루프 실행 중 — v1.19.0~v1.25.1 done(종결 R83·R90·R95·R99·R103·R107·R110) → **v1.26.0(표면 신뢰 — 원칙 ③ 3회째 교환) 빌드 중** | 2026-11-23 |
| `archive/2026-11/2026-11-23-flint-v1260.md` | done | v1.26.0 표면 신뢰 — 캐시 3원칙(ETag·모순 검출기·checked_at)·seed --demo(격리·--reset)·doctor versions | v1.26.0~.2 발행·R114 종결(2026-11-23) | 2026-11-23 |
| `archive/2026-11/2026-11-23-flint-v1260.spec.md` | done | v1.26.0 표면 신뢰 스펙 — 리서치(v126-research) 권안 채택 | 플랜과 함께 G2 리뷰·종결 | 2026-11-23 |
| `archive/2026-11/2026-11-23-flint-v1263.md` | done | v1.26.3 주석 금지 게이트 — commentlint·csweep·scripts 정리 | G2 APPROVED·v1.26.3 발행·R115 결함 0 종결(2026-11-23) | 2026-11-23 |
| `archive/2026-11/2026-11-23-flint-v1263.spec.md` | done | v1.26.3 스펙 — R1~R4(git 추적 전수·doclint 패턴·역할 분리) | 플랜과 함께 G2 승인·종결 | 2026-11-23 |
| `archive/2026-11/2026-11-23-flint-v1290.md` | done | v1.29.0 격리·점유 — testengine 물리 격리·purge-dropped·doctor 2종·메모리 스파이크 | v1.29.0~.2 발행·R118 발견 0 종결(2026-11-23) | 2026-11-23 |
| `archive/2026-11/2026-11-23-flint-v1290.spec.md` | done | v1.29.0 스펙 — stray_dbs_allow 면제·Doltgres 제약·수렴 셈법 | 2차 리뷰 승인·종결 | 2026-11-23 |
| `archive/2026-11/2026-11-24-flint-v1280.md` | done | v1.28.0 표면 확장·품질 청산 — read·tuning TUI·i18n KO·테스트 통합·브랜드·서명 | building — T1~T6 진행 | 2026-11-24 |
| `archive/2026-11/2026-11-24-flint-v1280.spec.md` | done | v1.28.0 스펙 — R1~R9(무인수만 TUI·최소 카탈로그·BRAND 갱신·R68 철회) | G2 승인(경미 2건 반영)·종결 | 2026-11-24 |
| `archive/2026-11/2026-11-24-flint-v1300.md` | done | v1.30.0 설치 여정 — compose 내장·핀 4방·포트 배정(5499 제외)·악수·외부 모드·스파이크 | T1~T8 빌드 완료 — v1.30.0 발행 대기 | 2026-11-24 |
| `native-spike-v1300.md` | active | v1.30.0 M4 네이티브 L0 스파이크 결론 노트 — 핀 1.4.0 바이너리 기동·CRUD·합성 벤치·무결성 | 결론: 통과 — v1.31.0 착수 판정(checksums 원천·config user 관찰 2건 과제 승계) | 2026-11-24 |
| `2026-11-19-flint-knowledge-pipelines.md` | active | 지식 관리 계열 로드맵 — K원칙·교정 채널·변동성 계층·만남 판정·관측·자율 튜닝(§12·ADR-0017) | §12 편성 확정 — 계측 v1.19.0·자율 shadow v1.23.0·잔여 v1.24.0·적용 v1.25.0(스코프 문서 §2 — 2026-11-23 교환) — 병합·환류는 계측 동반 분해 | 2026-11-21 |
| `2026-11-25-flint-knowledge-growth-model.md` | active | 지식 성장 모델 설계 — K원칙 상속+G1~G4 신설 공리·claim 축(decision/procedure/lesson/event)·work_state 존재론 분리·수집 3단(유한 보류→Δ≠0 승격 심사→사후 증명)·감사 21건+R143 4각도 반영(뷰 10열·보존 90일 갱신) | 1단계 발행 완료(v1.38.0~.4) — 2단계(v1.39.0) 기획 진행 중 | 2026-11-27 |
| `archive/2026-11/2026-11-26-flint-v1.38.0.md` | done | v1.38.0~.4 지식 성장 모델 1단계 — 스키마 v20·10태스크 superlite 빌드·R143 감사 4각도 20건 수리·5버전 발행(마이너+패치 4)·머지 PR #291 | v1.38.x done·머지·정리 완료(2026-11-27) | 2026-11-27 |
| `2026-11-26-flint-release-scope3.md` | active | 릴리스 스코프 3기 — v1.38 완결·v1.39 성장 2단계(환류·순위·프로젝트 연결)·v1.40 낡음 잔여·v1.41 품질 청산·v1.42 표면·v1.27 조건 게이트 — 1기 원칙·done 조건 승계 | **전 계열 done — 스코프3기 완결** | 2026-11-28 |
| `2026-11-28-flint-v1430-optimization.spec.md` | active | v1.43.0 기획 — 경량화·최적화 1단계(5각도 실측: ts 인덱스·meta 일괄·이중 정규화·비동기 공지·인프라)·2차 이월 명시 | 감사 대기 | 2026-11-28 |
| `2026-11-28-flint-v1430.md` | active | v1.43.0 플랜 — T1~T7 taskgraph(벤치마크 선행·행동 불변 원칙) | SDD 대기 | 2026-11-28 |
| `2026-11-28-flint-v1440-dashboard.md` | active | v1.44.0 대시보드 재설계 구현 플랜 — 메인(반응형·경보·설정·잔디)+/graph+/loop·엔진DB 제외·리뷰 게이트 8건 반영 | SDD 대기 | 2026-11-28 |
| `2026-11-30-flint-v1450-components.md` | active | v1.45.0 컴포넌트별 재구축 플랜 — pencil 5프레임 해체 8컴포넌트(C-Topbar~C-GraphPage)·스크린샷 대조 판정·graph 컴포넌트 확정 | SDD 대기 | 2026-11-30 |
| `2026-12-01-flint-v1460-restructure.md` | active | v1.46.0 구조화·컴포넌트 완결 — lib/dashboard 패키지·CSS 분리·컴포넌트 4조각(tmpl+css+data+test)·COMPONENTS.md 레지스트리 | SDD 진행 | 2026-12-01 |
| `2026-12-02-flint-v1470-digest-links.spec.md` | active | v1.47.0 스펙 — 인간 문서 digest 입구(에이전트 계약 유도)·echo→relations 링크 성장·MCP source 전달·D1·D2 계측 | SDD 진행 — 14태스크 빌드 중 | 2026-12-02 |
| `2026-12-02-flint-v1470-digest-links.md` | active | v1.47.0 플랜 — 하드코딩 등록표 수리(T1~T9)+기능 A·B(T10~T14) taskgraph | SDD 진행 | 2026-12-02 |
| `2026-12-03-flint-v1471-view-drift.spec.md` | active | v1.47.1 스펙 — 뷰 자기수리 사각 제거·버전 동기 정체 수리·release 게이트 태그 검사 | SDD 진행 | 2026-12-03 |
| `2026-12-03-flint-v1471-view-drift.md` | active | v1.47.1 플랜 — 3태스크(T1 뷰 편입·T2 버전 동기·T3 게이트) taskgraph | SDD 진행 | 2026-12-03 |
| `2026-12-07-flint-memory-quality.review.md` | active | 기억 품질 개선 리뷰 플랜 — 정화·검수 정합·휴면 회로·회상 완화·사용 계측·잔재 정리 | 완료·merge 대기 | 2026-12-07 |
| `2026-12-07-flint-memory-quality.md` | active | 기억 품질 개선 기계 계획 — T1~T14 taskgraph·리뷰 수리 반영 | 완료·merge 대기 | 2026-12-07 |
| `2026-12-10-structure-regime.md` | active | 구조 관리 체계 — archlint 층위 계약·check_structure 위생 검사·ARCHITECTURE.md·표적 재배치(alias 7파일·plans json·ops embed·mcp 주입화) T1~T11 | 완료·merge 대기(최종 리뷰 CHANGES 7건 중 5건 수리·2건 Ruling) | 2026-12-10 |
| `2026-12-10-flint-recall-utility.md` | active | 회상 효용 계열 기획 — claim 재분류·회고 채굴(retrospect)·게이트 반전(하이브리드: 채널·페널티·shadow)·회상 확장(쿼리층 event 완화·미니 주입 ADR)·벤치마크(결정론 채점)·병렬 조정(브리프-라이트) M1~M6 | M4a+M1 빌드 진행(superlite/recall-utility 워크트리) — M5·M2·M3·M6 후속 편성 | 2026-12-10 |
| `2026-12-10-recall-m4a-m1.md` | active | 회상 효용 M4a+M1 실행 계획 — 기준선 코퍼스(T1)·mRR·bytes 기준선(T2)·claim 재분류(T3)·제안기 어휘·채점(T4) taskgraph | SDD 진행 — 최종 리뷰·프리즈 단계 | 2026-12-10 |
| `2026-12-15-recall-m5m6-shadow.md` | active | 회상 효용 2차·1차 편성 실행 계획 — M5 1단계(retrospect 어댑터·파이프라인·CLI)·M6(work_state·bridge 계약)·M2 shadow 1차 분·hooks.md 교정 단일 소스 T1~T10 taskgraph | SDD 진행 | 2026-12-15 |
| `2026-12-16-task-procedure-learning.md` | active | 반복 과업 절차 학습 — state open 인스턴스 감지→pattern stub 적립→절차 계약(trigger/steps/guards)→echo 재사용·회상 계상 루프 T1~T8 taskgraph | SDD 진행 | 2026-12-16 |
| `2026-12-17-curation-meta-loop.md` | active | 무용 지식 큐레이션 메타 루프 — recall-audit (source×claim) 클러스터 집계→curation 메타 후보(payload.proposal) 적립→검수·캡처 계약 반영 루프 T1~T7 taskgraph | SDD 진행 | 2026-12-17 |
| `2026-12-18-curation-sharpening.md` | active | 지식 범주 점진 정밀화 — 식별도 4층위(L1 summary 갱신·L2 단어 결집 세분화 curation_split_min)·active supersede 체인·범주화 5종 로드맵 T1~T6 taskgraph | SDD 진행 | 2026-12-18 |
| `2026-12-18-gap-sharpening.md` | active | 회상 격차 쿼리 인스턴스(4차 회기) — 격차 후보 질의 앵커 결집→"회상 격차" 메타 후보(maintain --gap-audit)·문서화·적립 검토 절차 T1~T5 taskgraph | SDD 진행 | 2026-12-18 |
| `2026-12-19-read-trails.md` | active | 탐색 이정표·리다이렉트 계약(Track B 5차) — knowledge_reads 동독 쌍 집계→"탐색 이정표" 후보(maintain --read-trails)·리다이렉트 correction 계약 확대·Track B 완결 T1~T5 taskgraph | SDD 진행 | 2026-12-19 |
| `2026-12-15-flint-effect-feedback.md` | active | 실효체감 프로그램 — used 계기 완성(report·SKILL·METRICS)·retrospect --recurrence(재발 코호트)·결정론 e2e 벤치마크(bench 명령·조건 3종·BENCHMARK.md) T1~T3 | taskgraph 편성 중 | 2026-12-15 |
| `2026-12-18-flint-agentic-curation.md` | active | 에이전틱 큐레이션 기획 — 검수 행위자 에이전트 이전·4층 비용 위계·델타 D1~D8·마일스톤 M1~M4 | M1 빌드 진행 — D2~D8은 후속 마일스톤 | 2026-12-18 |
| `2026-12-18-flint-agentic-curation-m1.md` | active | M1 실행 계획 — 쓰기 길이 하한 게이트(D1)·dup 상태 수반 수리(D2)·hot 가시성(최고령 pending·충돌 후보, D4) T1~T4 taskgraph | SDD 진행 | 2026-12-18 |
| `2026-12-18-flint-agentic-curation-m23.md` | active | M2·M3 실행 계획 — pending 인간 표면 전면 폐기(hot 세그먼트·TUI·안내 문구)·회상 랭킹 열위·approve basis 근거·선호 자동 승격 제외·ADR-0013/0015 속성화 T1~T8 taskgraph | SDD 진행 | 2026-12-18 |
| `2026-12-19-tech-debt.md` | active | 기술부채 4종(6차) — probe 어댑터 스킵 가드(14파일)·orphan daily:pattern:* 발행 중단·v06 cleanup 접두 매칭·state_echo_max int-neg 전환 T1~T4 taskgraph | SDD 진행 | 2026-12-19 |
| `archive/2026-11/2026-11-28-flint-v1400-staleness.md` | done | v1.40.0 기획 — 감사 3건 반영(자동 면제 철회·ForSource 분리) | v1.40.0 발행·머지 PR #293(2026-11-27) | 2026-11-27 |
| `archive/2026-11/2026-11-28-flint-v1400.md` | done | v1.40.0 플랜 — 5태스크·4각도 감사 APPROVED | v1.40.x done·머지·정리 완료(2026-11-27) | 2026-11-27 |
| `archive/2026-11/2026-11-28-flint-v1410-quality.md` | done | v1.41.0 기획 — 감사 APPROVED | v1.41.x 발행·머지 PR #294(2026-11-27) | 2026-11-27 |
| `archive/2026-11/2026-11-28-flint-v1410.md` | done | v1.41.0~.1 플랜 — 5태스크·감사 수리 | v1.41.x done·머지·정리 완료(2026-11-27) | 2026-11-27 |
| `archive/2026-11/2026-11-28-flint-v1420-surface.md` | done | v1.42.0 기획 — 감사 APPROVED(3건 반영) | v1.42.0 발행·머지 PR #295(2026-11-28) | 2026-11-28 |
| `archive/2026-11/2026-11-28-flint-v1420.md` | done | v1.42.0 플랜 — 4태스크·4각도 APPROVED | v1.42.x done·머지·정리 완료(2026-11-28) | 2026-11-28 |
| `archive/2026-11/2026-11-27-flint-v1390-growth-phase2.md` | done | v1.39.0 기획 — 성장 모델 2단계(리서치 12사실·감사 6건 반영) | v1.39.x done·머지 PR #292(2026-11-27) | 2026-11-27 |
| `archive/2026-11/2026-11-27-flint-v1390.md` | done | v1.39.0~.1 플랜 — 6태스크 슈퍼라이트 빌드·R143 후속 감사 3건 수리·2버전 발행 | v1.39.x done·머지·정리 완료(2026-11-27) | 2026-11-27 |
| `2026-11-21-flint-vault-bridge.md` | active | 볼트 브리지 — 옵시디언 스냅숏-디프 인덱싱·포인터 저장(원문 비복사)·인사이트 증류 출력(ADR-0018) | v1.21.0(M1 색인·M2 read 통합)·v1.22.0(M3 낡음·M4 distill) 편성 확정 | 2026-11-21 |
| `2026-11-21-flint-engine-ops.md` | active | 엔진 운영 — maintain --gc(접속 단절 계약)·doctor 경고 2종(로그 깊이·db 크기)·컨테이너 footprint 표시·버전업 절차 | v1.25.0 편성 확정(2026-11-23 재교환) — M1 GC·경고 구현 완료 | 2026-11-23 |
| `2026-11-21-flint-surface-trust.md` | active | 표면 신뢰 — 업데이트 캐시 3원칙(ETag 조건부 재검증·모순 검출기)·doctor 버전 정합 표시·`flint seed --demo` 격리 데모 | v1.26.0으로 실행 완료(2026-11-23) — v1.26.0~.2 발행·종결 | 2026-11-23 |
| `archive/2026-11/2026-11-23-flint-v1300.spec.md` | done | v1.30.0 설치 여정 스펙 — compose 내장·프로젝트명 고정·엔진 핀·오류 분류·첫 실행 1회 성공·포트 자동 배정·엔진 확인 악수·외부 엔진 모드(루프백 한정)·네이티브 L0 스파이크 | v1.27.0 뒤 — G2 리뷰 뒤 플랜 작성 | 2026-11-23 |

| `archive/2026-11/2026-11-24-flint-v1310.md` | done | v1.31.0 네이티브 엔진 — lib/engine·다운로더·서비스 등록·전환·M4 4항·이월 2건 | G2 APPROVED(2차) — T1~T8 빌드 중 | 2026-11-24 |
| `archive/2026-11/2026-11-23-flint-v1310.spec.md` | done | v1.31.0 네이티브 엔진 모드 스펙 — 배치 모드 3종 단일 인터페이스·전용 다운로더(해시·버전 검증)·서비스 등록(launchd·systemd user)·모드 전환 | G2 승인 확정(2차) — 플랜과 함께 빌드 중 | 2026-11-24 |

| `archive/2026-11/2026-11-24-flint-v1320.md` | done | v1.32.0 구조 청산 — context 데드라인·thresholds 단일 소스·god file 분리·스키마 게이트 | G2 APPROVED — T1~T7 빌드 완료·발행 대기 | 2026-11-24 |
| `archive/2026-11/2026-11-24-flint-v1320.spec.md` | done | v1.32.0 스펙 — 4각도 리뷰 발견 청산(M1~M3) | G2 APPROVED(2차) — 빌드 완료·발행 대기 | 2026-11-24 |
| `2026-11-24-flint-next-phase-roadmap.md` | draft | 다음 단계 로드맵 마스터 인덱스 — 9 영역 기획 분할·편성(v1.33~v1.37)·의존·전역 미결정 | 기획 완결 — 각 버전 착수 시 G2 재검토 | 2026-11-24 |
| `archive/2026-11/2026-11-24-flint-release-scope2.md` | done | 릴리스 스코프 2기 — v1.33.0~v1.37.0 5 릴리스 편성·done 조건(1기 승계)·2기 루프 계약·영역 9종 매핑 | **2기 완결** — 전 행 done(R142 발견 0 종결)·완료 보고: release-scope2.md §7 | 2026-11-25 |
| `archive/2026-11/2026-11-24-flint-v1.33.0.spec.md` | done | v1.33.0 스펙 — 대시보드 에이전틱+관측 건강·Ruling 9건(포트·poll·동기 검사 등) | G2 APPROVED·v1.33.0~.1 발행·R134 발견 0 종결 | 2026-11-24 |
| `archive/2026-11/2026-11-24-flint-v1.33.0.md` | done | v1.33.0 빌드 플랜 — T0~T9 태스크 그래프(serve·HTML 골격·폐기·doctor 5종·METRICS 총목록) | G3 완료·v1.33.1 패치 루프 종결 | 2026-11-24 |
| `archive/2026-11/2026-11-24-flint-v1.34.0.spec.md` | done | v1.34.0 스펙 — 지식 체계 I 전달 4종·Ruling 6건(잔여 예산·선별 쿼리·지표명) | G2 APPROVED·v1.34.0~.1 발행·R136 발견 0 종결 | 2026-11-25 |
| `archive/2026-11/2026-11-24-flint-v1.34.0.md` | done | v1.34.0 빌드 플랜 — T1~T6 태스크 그래프(파열 선별·why 확장·주입 코어·배선·abstention·문서) | G3 완료·v1.34.1 패치 루프 종결 | 2026-11-25 |
| `archive/2026-11/2026-11-25-flint-v1.35.0.spec.md` | done | v1.35.0 스펙 — AX 점검+작업 시스템·slow 격리 진단 선행·Ruling 6건 | G2 APPROVED·v1.35.0~.1 발행·R138 발견 0 종결 | 2026-11-25 |
| `archive/2026-11/2026-11-25-flint-v1.35.0.md` | done | v1.35.0 빌드 플랜 — T1~T6 태스크 그래프(진단·수리·삭제스킵 감지·T2 린트·표면 가드·D 감사) | G3 완료·v1.35.1 패치 루프 종결 | 2026-11-25 |
| `2026-11-25-ax-matrix.md` | active | 영역 D 감사 보고 — 5축×접점 매트릭스(CLI 33·MCP 5·훅 4)·하니스 호환·교정 입구 권고(B안 기본)·발견 F1~F5(v1.35.1 수리)·F6 관찰 | v1.35.0 산출 — F6는 다음 루프 반영 | 2026-11-25 |
| `archive/2026-11/2026-11-25-flint-v1.36.0.spec.md` | done | v1.36.0 스펙 — 지식 체계 II 추출 5종·교정 입구 B안 편입·Ruling 7건 | G2 APPROVED·v1.36.0~.1 발행·R140 발견 0 종결 | 2026-11-25 |
| `archive/2026-11/2026-11-25-flint-v1.36.0.md` | done | v1.36.0 빌드 플랜 — T1~T5 태스크 그래프(echo 계약·파생 태깅·근거 동봉·tier·문서) | G3 완료·v1.36.1 패치 루프 종결 | 2026-11-25 |
| `archive/2026-11/2026-11-25-flint-v1.37.0.spec.md` | done | v1.37.0 스펙 — 신뢰 기반 3영역(smoke·주입 방어·회귀 세트)·Ruling 8건 | G2 APPROVED·v1.37.0~.1 발행·R142 발견 0 종결 | 2026-11-25 |
| `archive/2026-11/2026-11-25-flint-v1.37.0.md` | done | v1.37.0 빌드 플랜 — T1~T5 태스크 그래프(회귀 지반·abstention·포이즈닝 3종·경계 문서·smoke) | G3 완료·v1.37.1 패치 루프 종결 | 2026-11-25 |
| `2026-11-24-flint-dashboard.md` | draft | 영역 A 대시보드 리빌딩 — report --serve+Basecoat·유일한 사람용 시각 표면·에이전틱/휴먼인루프 분리 | 에이전틱 부분 v1.33.0 발행 — 휴먼인루프 트랙 대기 | 2026-11-24 |
| `2026-11-24-flint-knowledge-system.md` | draft | 영역 B 지식 체계 — 추출 5종·전달 5종·census·검색 재판정 | 전달 v1.34.0·추출 v1.36.0 발행 — census·재판정은 트리거 대기 | 2026-11-25 |
| `2026-11-24-flint-agent-work-system.md` | draft | 영역 C 작업 시스템 — 에이전트 실수 결정론 린트 일반화(pstack 채택) | v1.35.0으로 실행 완료(5종+쌍 표) — archive 대기 | 2026-11-25 |
| `2026-11-24-flint-ax-audit.md` | draft | 영역 D AX 점검 — 전수 감사·멀티 하니스 매트릭스 | v1.35.0으로 실행 완료(매트릭스·권고) — archive 대기 | 2026-11-25 |
| `2026-11-24-flint-marketing-docs.md` | draft | 영역 E 마케팅·문서 — 영어 디폴트·README 핵심 가치·확산(B·A·G 전제) | 선행 영역 완료 후 착수 | 2026-11-24 |
| `2026-11-24-flint-collection-health.md` | draft | 영역 F 관측 건강 — 수집 단절 자기감시(doctor 확장 5종)·원천 데이터 총목록(METRICS 편입) | v1.33.0으로 실행 완료 — archive 대기 | 2026-11-24 |
| `2026-12-10-flint-recall-utility.md` | draft | 회상 효용 계열 기획 v2 — 지식화 병목 해소·회고 채굴·게이트 반전·회상 확장·효용 측정·병렬 조정(M1~M6) | 기획 리뷰 게이트 대기 | 2026-12-10 |
| `2026-12-18-flint-v1520-knowledge-browser.md` | active | v1.52.0 지식 브라우저 탭 — 대시보드 6번째 Knowledge 탭(탐색·열람 2단 로딩)·loopband aria 수리 동반 | SDD 빌드 — 최종 리뷰 수정 라운드 중 | 2026-12-18 |
| `2026-12-18-flint-v1520-knowledge-browser.spec.md` | active | v1.52.0 지식 브라우저 탭 스펙 — 표면·데이터 계약·i18n·loopband 수리·경계·검증 6장 | 플랜과 함께 진행 | 2026-12-18 |
| `archive/2026-11/2026-11-24-flint-onboarding.md` | done | 영역 G 온보딩 — 설치→첫 주입 E2E smoke | v1.37.0 발행·smoke 옵트인 전환(v1.37.1) | 2026-11-25 |
| `archive/2026-11/2026-11-24-flint-injection-defense.md` | done | 영역 H 주입 방어 — 포이즈닝 회귀 테스트·쓰기 경계 명문화 | v1.37.0 발행·restore 예외 문서화(v1.37.1) | 2026-11-25 |
| `archive/2026-11/2026-11-24-flint-eval-framework.md` | done | 영역 I 평가 체계 — 합성 질의 회귀·abstention·데코이 공용 지반 | v1.37.0 발행·지반-소비자 연결 확정 | 2026-11-25 |
> v1.12.0~v1.25.1(2026-11-23 릴리스)의 플랜·스펙은
> `archive/2026-11/`로 이동 완료 — 이력은 HISTORY.md 해당 버전 행 참조.

## 수명주기

`draft → active →` 릴리스 확정 시 `archive/YYYY-MM/` · 폐기·거절 시 `closed/`

- 상태 전환 시 이 표와 플랜 머리의 `상태:` 줄을 함께 갱신한다(게이트가
  동기를 강제).
- `closed/` — 거절·폐기 기획도 "왜 안 했는가"의 회수 원천으로 보존한다.
  본문에 사유를 남기고 삭제하지 않는다(재론 방지).
- `archive/`는 릴리스 시점의 스냅숏 — 다시 고치지 않는다. 원천은
  PLAN.md·HISTORY.md의 해당 버전 행이다.

## 신규 플랜 헤더 템플릿

```markdown
# <제목> (YYYY-MM-DD)
상태: draft
원천: docs/PLAN.md §6 <해당 행> (역링크)
준수: CLAUDE.md(비간섭·합성 데이터) · LOOP.md(루프 원칙) · ADR-<NNNN>(해당 시)
```

- 파일명은 `YYYY-MM-DD-flint-vX.Y.Z.md`(점 구분 버전 — 무점 표기 금지).
- 상태 값: `draft`(기획 중) · `active`(진행 중) · `blocked`(막힘 — 다음
  액션에 해제 조건 명시).
