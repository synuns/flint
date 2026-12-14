# 대시보드 화면 검증 절차 — 동적 검증 체크리스트 (2026-12-10)

정적 검사(`scripts/dash_css_audit.py`)는 잡지 못하는 렌더링·동작 결함을
브라우저에서 잡는 절차다. 대시보드 화면(CSS·마크업·스크립트) 작업을
"완료"라고 선언하기 전에 아래 전항목을 실행한다. 한 항목이라도 건너뛴
검증은 검증이 아니다.

## 0. 정적 감사 선행

```
python3 scripts/dash_css_audit.py
```

왜: 동적 검증으로 들어가기 전에 기계적으로 잡히는 것(토큰 외 색·클래스
충돌·gap-display)부터 비용 없이 걸러낸다.

## 1. 빌드 후 실제 서빙 바이너리로 확인

1. `make build`
2. 서빙 프로세스 재시작
3. 브라우저 강력 새로고침(캐시 무시)

왜: 소스만 고치고 낡은 바이너리·캐시 화면을 보며 "반영됐다"고 오판하는
실수가 반복됐다. 화면은 소스가 아니라 서빙 중인 바이너리의 산물이다.

## 2. 다크·라이트 양 테마 스크린샷

1. 라이트 테마 전체 화면 캡처
2. 테마 토글 후 다크 테마 캡처
3. 두 장을 나란히 놓고 같은 컴포넌트의 밀도·정렬·색 대비 비교

왜: 토큰 치환이 한 테마에만 적용되는 "부분 적용"이 대표적 결함이었다.
한 테마만 보면 발견 자체가 불가능하다.

## 3. 언어 전환 후 잔여 한글 DOM 스캔

언어를 영어로 전환한 뒤 브라우저 콘솔에서:

```js
[...document.querySelectorAll('body *')]
  .filter(el => el.children.length === 0 && /[가-힣]/.test(el.textContent))
  .map(el => `${el.tagName}.${el.className} — ${el.textContent.trim().slice(0, 40)}`)
```

결과가 빈 배열(`[]`)이어야 한다. 잔여가 나오면 해당 요소의 `data-i18n`
키 누락 또는 번역 파일 미등록이다.

왜: i18n 키가 빠지면 원문 한국어가 그대로 남는데, 육안 스크롤 검사는
놓치기 쉽다. DOM 스캔은 빠짐없이 나열한다.

## 4. WCAG 텍스트 대비 스캔

같은 콘솔에서:

```js
const lum = c => {
  const v = c.match(/[\d.]+/g).slice(0, 3).map(Number).map(n => {
    n /= 255;
    return n <= 0.03928 ? n / 12.92 : ((n + 0.055) / 1.055) ** 2.4;
  });
  return 0.2126 * v[0] + 0.7152 * v[1] + 0.0722 * v[2];
};
const ratio = (fg, bg) => {
  const [l1, l2] = [lum(fg), lum(bg)].sort((a, b) => b - a);
  return (l1 + 0.05) / (l2 + 0.05);
};
[...document.querySelectorAll('body *')]
  .filter(el => {
    if (el.children.length || !el.textContent.trim()) return false;
    const s = getComputedStyle(el);
    if ((s.backgroundColor.match(/[\d.]+/g)?.[3] ?? '1') === '0') return false;
    return ratio(s.color, s.backgroundColor) < 4.5;
  })
  .map(el => {
    const s = getComputedStyle(el);
    return `${el.tagName}.${el.className} ${ratio(s.color, s.backgroundColor).toFixed(2)}:1 — ${el.textContent.trim().slice(0, 30)}`;
  });
```

본문 텍스트 기준 4.5:1 미만이면 나열된다. 배경이 투명인 요소는 부모
배경과 겹쳐 보고 판단한다. 두 테마 모두에서 실행한다.

왜: 색 값을 조정한 뒤 대비가 퇴보해도 눈에 당장 티가 나지 않는다.
숫자로 걸러야 한다.

## 5. 버튼 동작 스모크

개발 세션에서만(운영 데이터 향 접근·부수효과 가능):

```js
const errs = [];
window.addEventListener('error', e => errs.push(e.message));
[...document.querySelectorAll('button')].filter(b => !b.disabled).forEach(b => b.click());
setTimeout(() => console.log(errs.length ? errs : '버튼 에러 없음'), 500);
```

콘솔 에러 0건, 그리고 클릭 가능했던 버튼 각각이 의도한 DOM 변화(탭
전환·모달 개폐·설정 반영)를 일으키는지 육안 확인한다.

왜: 클래스명 충돌이나 셀렉터 수정이 버튼의 이벤트 바인딩·`data-*` 훅을
조용히 끊는 경우가 있었다. 스타일만 바꾼 커밋에서도 실행한다.

## 6. 커밋 후 재빌드·재검증

화면 변경 커밋을 보고한 직후마다 세트로 실행한다:

1. `make build`
2. 서빙 프로세스 재시작
3. 해당 변경이 사용자 화면에 실제로 반영됐는지 브라우저에서 재확인

왜: 수리 커밋은 됐지만 재빌드가 누락돼 사용자 화면에 옛 빌드가 노출된
사례가 있었다. 커밋 완료는 반영 완료가 아니다 — 빌드·재시작·화면 확인까지
끝나야 한 건의 수리가 닫힌다.

## 완료 기준

- 전항목 통과 시에만 완료 선언.
- 화면 변경 커밋은 §6 재빌드·재검증 세트까지 마쳐야 완료.
- 실패 항목은 수리 후 해당 항목만이 아니라 절차 전체를 재실행한다(한
  수리가 다른 항목을 깨는 경우가 있었다).
- `--check` 게이트 편입(예: release gate)은 별도 승인 후 추가한다.
