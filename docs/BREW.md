# BREW — Homebrew 배포 (tap 운영 중)

> 상태: **tap 개설 완료·운영 중** — synuns/homebrew-tap(2026-11-28,
> v1.42.1 발행부터). formula는 릴리스 태그 **소스 빌드** — 미서명
> 바이너리 formula·cask 경로는 macOS quarantine 전파로 Gatekeeper에
> 막힘(2026-11-28 실증 — 경위는 scope3 §v1.42.1). formula 갱신은
> 릴리스 루프의 수동 단계다(자동화 없음 — .goreleaser.yml brews 블록·
> CI brew 스텝 미구성). 설치 안내는 README 경로 4.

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
충돌로 불가 — **전용 tap 경로만 유효**:

```
brew install synuns/tap/flint
```

이는 BRAND.md 외부 동향 회수(2026-11-24)의 FLINT 항목 회피책과
동일하다. macOS 전용 — Linux는 README 경로 1·2.

## 3. formula(소스 빌드 — 운영 형태)

- 전용 tap: [synuns/homebrew-tap](https://github.com/synuns/homebrew-tap)
  `Formula/flint.rb` 1종.
- 입력은 릴리스 태그 소스 아카이브(`archive/refs/tags/v*.tar.gz`) +
  sha256 — brew가 `go` 의존을 설치해 로컬 빌드한다. ldflags로
  `lib/cli.version`을 주입하고 `flint --version` 출력을 단언.
- 릴리스 루프 수동 단계: 태그 발행 후 소스 아카이브
  (`archive/refs/tags/v*.tar.gz`)의 sha256을 계산해 formula의 url 버전·
  sha256을 갱신 커밋한다(커밋 관례 `flint <version>` — 1.42.1·1.42.2
  실적). 이 단계를 빠뜨리면 brew 설치가 구버전에 고정된다.

## 4. tap repo 운영 비용

- **formula 유지**: 릴리스마다 버전·sha256 수동 갱신(§3 단계·2회
  실적). 언어 런타임 의존은 `go` 1종 — Go 버전 수명 관리만 상시 비용.
- **파손 대응**: 탭 formula 결함(다운로드 URL·체크섬 불일치 등) 시
  사용자 설치가 깨진다 — 릴리스 감시(watch-release) 대상에 tap 커밋
  성공 여부를 포함한다.
- **철회 비용**: tap repo 삭제로 즉시 폐쇄 가능(설치 사용자는 병째
  유지 — 마이그레이션 안내 1회 필요).

## 5. 개설 기록

- v1.28.0 R4 검토 문서 → **2026-11-28 사용자 요청으로 개설**(v1.42.1).
- 실행: ① tap repo 생성(공개) ② 소스 빌드 formula 등록 ③ CI brews
  스텝으로 릴리스 자동 갱신 ④ README 설치 경로 4 편입 ⑤ `brew install`
  실증. 최초 안내·전환 경위는 scope3 §v1.42.1.
