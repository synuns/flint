#!/usr/bin/env python3
import re
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
DASH = ROOT / "lib" / "dashboard"
TOKENS = DASH / "assets" / "tokens.css"
COMMON_STYLESHEET = "lib/dashboard/assets/base.css"

ALLOWED_COLORS = [
]

SCOPE_TOKENS = (
    "heat", "hero", "banner", "loop", "band", "panel", "topbar", "brand",
    "db", "popover", "ph", "pr", "settings", "seg", "tab", "tabs",
    "graph", "grass", "tooltip", "gnode", "gid", "edge", "health",
    "hidden", "lineage", "spark", "stat", "delta", "tag", "help",
    "alert", "line", "chart", "modal",
)

COMMON_CLASSES = {
    "card", "chip", "badge", "btn", "label", "mono", "num", "value",
    "help-btn", "is-alert", "is-warn", "is-on",
}

HEX_RE = re.compile(
    r"#[0-9a-fA-F]{3}\b|#[0-9a-fA-F]{4}\b|#[0-9a-fA-F]{6}\b|#[0-9a-fA-F]{8}\b")
FN_RE = re.compile(r"rgba?\([^()]*\)")
GAP_PROPS = {"gap", "row-gap", "column-gap"}
FLOW_DISPLAYS = {"flex", "inline-flex", "grid", "inline-grid"}
CONTAINER_AT = ("@media", "@supports", "@layer", "@container", "@scope")
KEYFRAMES_AT = ("@keyframes", "@-webkit-keyframes")
STYLE_RE = re.compile(r"<style[^>]*>(.*?)</style>", re.S | re.I)


def rel(p):
    return p.resolve().relative_to(ROOT).as_posix()


def blank_comments(text):
    return re.sub(r"/\*.*?\*/",
                  lambda m: re.sub(r"[^\n]", " ", m.group(0)), text, flags=re.S)


def parse_decls(text, base, start, end):
    decls = []
    i = start
    while i < end:
        j = text.find(";", i, end)
        if j < 0:
            j = end
        part = text[i:j]
        c = part.find(":")
        if c > 0:
            decls.append((part[:c].strip().lower(), part[c + 1:].strip(), base + i + c))
        i = j + 1
    return decls


def parse_rules(text, base, start, end, out):
    i = start
    while i < end:
        b = text.find("{", i, end)
        if b < 0:
            return
        raw = text[i:b]
        off = i + len(raw) - len(raw.lstrip())
        sel = raw.strip()
        depth = 1
        k = b + 1
        while k < end and depth:
            if text[k] == "{":
                depth += 1
            elif text[k] == "}":
                depth -= 1
            k += 1
        if sel.startswith(CONTAINER_AT):
            parse_rules(text, base, b + 1, k - 1, out)
        elif sel and not sel.startswith(KEYFRAMES_AT):
            out.append((sel, base + off, parse_decls(text, base, b + 1, k - 1)))
        i = k


def load_sources():
    srcs = []
    for p in sorted(DASH.rglob("*.css")):
        if p.resolve() == TOKENS.resolve():
            continue
        srcs.append((rel(p), p.read_text(encoding="utf-8"), 0))
    tmpl = [p for p in sorted(DASH.rglob("*.tmpl.html"))]
    tmpl += [p for p in sorted(DASH.rglob("*.go"))
             if p.name == "tmpl.go" or p.name.endswith(".tmpl.go")]
    for p in tmpl:
        raw = p.read_text(encoding="utf-8")
        for m in STYLE_RE.finditer(raw):
            srcs.append((rel(p), m.group(1), m.start(1)))
    return srcs


def rules_of(text, base):
    out = []
    parse_rules(blank_comments(text), base, 0, len(text), out)
    return out


def line_of(text, off):
    return text.count("\n", 0, off) + 1


def literals_in(value):
    lits = [m.group(0) for m in HEX_RE.finditer(value)]
    rest = HEX_RE.sub(" ", value)
    lits += [m.group(0) for m in FN_RE.finditer(rest)]
    return lits


def literal_key(lit):
    if lit.startswith("#"):
        v = lit.lower()
        if len(v) in (4, 5):
            return "#" + "".join(c * 2 for c in v[1:])
        return v
    nums = []
    for part in lit[lit.find("(") + 1:-1].split(","):
        part = part.strip()
        if part.endswith("%"):
            part = "{:.3f}".format(float(part[:-1]) * 2.55)
        try:
            nums.append(float(part))
        except ValueError:
            return re.sub(r"\s+", "", lit).lower()
    kind = "rgb" if len(nums) == 3 else "rgba"
    return kind + "(" + ",".join(str(n) for n in nums) + ")"


def token_color_set():
    text = TOKENS.read_text(encoding="utf-8")
    colors = set()
    for sel, off, decls in rules_of(text, 0):
        for prop, val, voff in decls:
            for lit in literals_in(val):
                colors.add(literal_key(lit))
    return colors


def first_classes(selector):
    names = set()
    for chain in selector.split(","):
        chain = chain.strip()
        if not chain or chain[0] in "@%*:":
            continue
        first = re.split(r"[\s>+~]", chain, maxsplit=1)[0]
        if "#" in first:
            continue
        found = re.findall(r"\.([A-Za-z_][A-Za-z0-9_-]*)", first)
        if found:
            names.add(found[0])
    return names


def is_scoped(name):
    return any(name == t or name.startswith(t + "-") for t in SCOPE_TOKENS)


def main():
    toks = token_color_set()
    srcs = load_sources()
    common = set(COMMON_CLASSES)
    bad_colors = []
    candidates = []
    seen_colors = set()
    conflicts = {}
    gap_warnings = []
    rules_by_src = []
    for rpath, text, base in srcs:
        rules_by_src.append((rpath, text, rules_of(text, base)))
    for rpath, _, rules in rules_by_src:
        if rpath == COMMON_STYLESHEET:
            for sel, off, decls in rules:
                common |= first_classes(sel)
    for rpath, text, rules in rules_by_src:
        for sel, off, decls in rules:
            line = line_of(text, off)
            for prop, val, voff in decls:
                for lit in literals_in(val):
                    if any(rpath == ar and lit.lower() == av.lower()
                           for ar, av in ALLOWED_COLORS):
                        continue
                    key = literal_key(lit)
                    vline = line_of(text, voff)
                    if (rpath, vline, key) in seen_colors:
                        continue
                    seen_colors.add((rpath, vline, key))
                    entry = (rpath, vline, lit)
                    if key in toks:
                        candidates.append(entry)
                    else:
                        bad_colors.append(entry)
            for name in first_classes(sel):
                if is_scoped(name) or name in common:
                    continue
                conflicts.setdefault(name, []).append((rpath, line))
            if any(prop in GAP_PROPS for prop, val, voff in decls):
                displays = [val.lower() for prop, val, voff in decls
                            if prop == "display"]
                if not any(d in FLOW_DISPLAYS for d in displays):
                    gap_warnings.append((rpath, line, sel.split("\n")[0]))
    print("flint dash CSS 감사 — lib/dashboard 정적 검사")
    print(f"소스 {len(srcs)}개 · tokens.css 색 {len(toks)}종")
    print()
    print(f"[위반] 토큰 외 색 리터럴 {len(bad_colors)}건")
    for rpath, line, lit in bad_colors:
        print(f"  {rpath}:{line}  {lit}")
    print()
    dup = {n: v for n, v in conflicts.items() if len({x[0] for x in v}) > 1}
    print(f"[위반] 소스 간 클래스 중복 정의 {len(dup)}건")
    for name in sorted(dup):
        seen = []
        for rpath, line in dup[name]:
            if rpath not in [s for s, _ in seen]:
                seen.append((rpath, line))
        where = ", ".join(f"{r}:{ln}" for r, ln in seen)
        print(f"  .{name} — {where}")
    print()
    print(f"[안내] 토큰화 후보 {len(candidates)}건 (tokens.css 정의값과 일치)")
    for rpath, line, lit in candidates:
        print(f"  {rpath}:{line}  {lit}")
    print()
    print(f"[확인] gap 선언에 display:flex/grid 없음 {len(gap_warnings)}건")
    for rpath, line, sel in gap_warnings:
        print(f"  {rpath}:{line}  {sel}")
    violations = len(bad_colors) + len(dup)
    print()
    print(f"요약: 위반 {violations} (색 {len(bad_colors)} · 클래스 {len(dup)}) "
          f"· 안내 {len(candidates)} · 확인 {len(gap_warnings)}")
    if "--check" in sys.argv and violations:
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
