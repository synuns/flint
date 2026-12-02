# BREW — Homebrew 배포 (repo 내 formula·CI 자동 갱신)

> 상태: **flint repo 자체가 tap** — `Formula/flint.rb`(2026-12-02,
> synuns/homebrew-tap에서 이전). formula는 릴리스 태그 **소스 빌드** —
> 미서명 바이너리 formula·cask 경로는 macOS quarantine 전파로
> Gatekeeper에 막힘(2026-11-28 실증 — 경위는 scope3 §v1.42.1). formula
> 갱신은 deploy 잡의 자동 스텝(태그 tarball sha256 → 커밋·main push).
> 구 synuns/homebrew-tap은 전환 릴리스 확인 후 삭제. 설치 안내는
> README 경로 4.

## 1. 전제(실측 — .goreleaser.yml 기준)

- 빌드 산출: `flint` 바이너리 1종 — goos darwin·linux / goarch arm64·amd64
  (순수 Go·cgo 무구). brew 지원 플랫폼(darwin/arm64·amd64, linux/arm64·amd64)
  와 전부 겹친다 — 크로스 컴파일 문제 없음.
- 아카이브: `flint_{version}_{os}_{arch}.tar.gz` + `checksums.txt`
  (goreleaser checksum 블록이 이미 생성). `.mcpb`·플러그인 zip은 brew
  입력 아님(extra_files — Release 자산 전용).
- 서명: checksums.txt에 cosign 서명(ADR-0014). brew 경로의 무결성은
  formula sha256 블록으로 검증한다.

## 2. 이름 충돌 — homebrew core 불가

homebrew-core에 `flint` formula(FLINT 수론 C 라이브러리, flintlib)가
이미 존재한다(2026-11-24 확인: `Formula/f/flint.rb`). core 투고는 이름
충돌로 불가 — **자체 tap 경로만 유효**:

```
brew tap synuns/flint https://github.com/synuns/flint
brew install synuns/flint/flint
```

`homebrew-` 접두사 없는 tap 이름은 brew가 자동 보정한다(2026-12-02
로컬 실증 — clone 경로는 `Library/Taps/synuns/homebrew-flint`). 이는
BRAND.md 외부 동향 회수(2026-11-24)의 FLINT 항목 회피책과 동일하다.
macOS 전용 — Linux는 README 경로 1·2.

## 3. formula(소스 빌드 — 운영 형태)

- formula 위치: 본 repo 루트 `Formula/flint.rb` 1종 — 릴리스마다 CI가
  갱신한다(deploy 잡 "Homebrew formula 갱신" 스텝).
- 입력은 릴리스 태그 소스 아카이브(`archive/refs/tags/v*.tar.gz`) +
  sha256 — brew가 `go` 의존을 설치해 로컬 빌드한다. ldflags로
  `lib/cli.version`을 주입하고 `flint --version` 출력을 단언.
- 자동 갱신: 태그 tarball sha256 계산 → formula의 url·sha256·version
  sed 치환 → `synuns` 작성자로 main 커밋(`[skip ci]`). 멱등 가드 —
  이미 최신이면 스킵. 구 tap의 릴리스 루프 수동 단계는 폐지됨
  (수동 실적: 1.42.1·1.42.2).

## 4. 운영 비용

- **formula 유지**: 자동 — 릴리스 파이프라인 일부. 언어 런타임 의존은
  `go` 1종 — Go 버전 수명 관리만 상시 비용.
- **파손 대응**: formula 결함(다운로드 URL·체크섬 불일치 등) 시 사용자
  설치가 깨진다 — 갱신 스텝이 deploy 잡 안에 있으므로 릴리스 감시
  (watch-release) 대상 런에 포함된다.
- **철회 비용**: formula 파일 삭제 + README 경로 4 제거로 즉시 폐쇄
  가능(설치 사용자는 untap·마이그레이션 안내 1회 필요).

## 5. 기록

- v1.28.0 R4 검토 문서 → **2026-11-28 사용자 요청으로 개설**(v1.42.1,
  별도 repo synuns/homebrew-tap). 실행: ① tap repo 생성(공개) ② 소스
  빌드 formula 등록 ③ README 설치 경로 4 편입 ④ `brew install` 실증.
  최초 안내·전환 경위는 scope3 §v1.42.1.
- **2026-12-02 모노레포 전환** — formula를 flint repo 루트로 이관, CI
  자동 갱신 도입(수동 갱신 폐지). 구 tap repo는 전환 릴리스 확인 후
  삭제 예정.
