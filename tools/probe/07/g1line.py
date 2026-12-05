# G1 pass-line check: token and byte ratios on file prefixes (200..full lines).
# Same proxy tokenizer and request shapes as tokens.py.
import sys

import tokens as T


def measure(path, lines, edits, ctx):
    new = list(lines)
    req = ""
    for i, nl in edits:
        new[i] = nl
    for i, nl in edits:
        if ctx == 0:
            req += T.block([lines[i]], [nl], line=i + 1)
        else:
            a, b = max(0, i - ctx), min(len(lines), i + ctx + 1)
            req += T.block(lines[a:b], new[a:b])
    req += T.end()
    n = len(edits)
    resp = "ok replace %s written=yes change=modified removed=%d added=%d check=pass\n" % (path, n, n)
    h = T.heredoc_write(path, "".join(new))
    m = T.myedit_replace(path, req)
    th, tm, tr = T.ntok(h), T.ntok(m), T.ntok(resp)
    bh, bm, br = len(h.encode()), len(m.encode()), len(resp.encode())
    return (tm + tr) / th, (bm + br) / bh


def go_edits(lines):
    n = len(lines)
    gi = next(i for i, l in enumerate(lines) if "return" in l and len(l.strip()) > 12)
    gj = next(i for i, l in enumerate(lines) if i > n // 2 and "if " in l)
    e1 = (gi, lines[gi].replace("return", "return /*x*/"))
    e2 = (gj, lines[gj].replace("if ", "if true && "))
    return [e1], [e1, e2]


def md_edits(lines):
    n = len(lines)
    mi = next(i for i, l in enumerate(lines) if l.startswith("- ") and len(l) > 40)
    mj = next(i for i, l in enumerate(lines) if i > n // 2 and l.startswith("- ") and len(l) > 40)
    e1 = (mi, lines[mi].rstrip("\n") + " 추가.\n")
    e2 = (mj, lines[mj].rstrip("\n") + " 추가.\n")
    return [e1], [e1, e2]


def main():
    go = T.load(sys.argv[1])
    md = T.load(sys.argv[2])
    print("sample lines edit anchor tok_ratio byte_ratio")
    for name, src, fn, path in (("go", go, go_edits, "src/engine.go"), ("ko", md, md_edits, "docs/spec.md")):
        for n in (200, 300, 400, len(src)):
            lines = src[:n]
            one, two = fn(lines)
            for ename, edits in (("1", one), ("2apart", two)):
                for ctx, aname in ((0, "line="), (3, "ctx3")):
                    tr, br = measure(path, lines, edits, ctx)
                    print("%s %d %s %s %.3f %.3f" % (name, n, ename, aname, tr, br))


if __name__ == "__main__":
    main()
