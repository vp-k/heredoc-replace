# Crossover: file length where a 1-line myedit replace (3 context lines) costs as much as a heredoc full write.
# Same proxy tokenizer as tokens.py. Uses prefixes of sample_engine.go.
import sys

import tokens as T  # noqa: E402  (tokens.py runs main() on import, so guard below)


def main():
    go = T.load(sys.argv[1])
    for n in (8, 12, 16, 20, 24, 32, 48, 64, 96, 128):
        lines = go[:n]
        i = n // 2
        nl = lines[i].rstrip("\n") + " // x\n"
        new = list(lines)
        new[i] = nl
        lo, hi = max(0, i - 3), min(n, i + 4)
        req = T.block(lines[lo:hi], new[lo:hi]) + T.end()
        resp = "ok replace src/a.go written=yes change=modified removed=1 added=1 check=pass\n"
        h = T.heredoc_write("src/a.go", "".join(new))
        m = T.myedit_replace("src/a.go", req)
        th, tm, tr = T.ntok(h), T.ntok(m), T.ntok(resp)
        print("lines=%4d heredoc tok=%5d myedit tok=%4d ratio=%.3f" % (n, th, tm + tr, (tm + tr) / th))


if __name__ == "__main__":
    main()
