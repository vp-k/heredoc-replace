# Offline token proxy for 07 G1. Compares a heredoc full write with a myedit replace.
# Tokenizer: Whisper (GPT-2 style byte-level BPE) tokenizer.json from the local HF cache.
# It is a proxy, not the tokenizer of any agent model.
import glob
import os
import sys

from tokenizers import Tokenizer

HF = os.path.expanduser("~/.cache/huggingface/hub/models--Systran--faster-whisper-small/snapshots")
tok_path = glob.glob(os.path.join(HF, "*", "tokenizer.json"))[0]
tok = Tokenizer.from_file(tok_path)
TAG = "9f2c"
CONFIRM = "✓"


def ntok(s):
    return len(tok.encode(s, add_special_tokens=False).ids)


def heredoc_write(path, content):
    return "cat > " + path + " <<'EOF'\n" + content + "EOF\n"


def myedit_replace(path, req):
    return "myedit replace " + path + " <<'MYEDIT_9F2C'\n" + req + "MYEDIT_9F2C\n"


def block(old, new, line=None):
    head = "@@@ OLD " + TAG + (" line=%d" % line if line else "") + "\n"
    return head + "".join(old) + "@@@ NEW " + TAG + "\n" + "".join(new) + "@@@ DONE " + TAG + "\n"


def end():
    return "@@@ END " + TAG + " " + CONFIRM + "\n"


def run(name, path, lines, edits, ctx):
    # edits: list of (index0, new_line). ctx: context lines on each side, 0 means line= anchor.
    new_lines = list(lines)
    req = ""
    removed = added = 0
    for i, nl in edits:
        new_lines[i] = nl
        if ctx == 0:
            req += block([lines[i]], [nl], line=i + 1)
        else:
            a, b = max(0, i - ctx), min(len(lines), i + ctx + 1)
            req += block(lines[a:b], new_lines[a:b])
        removed += 1
        added += 1
    req += end()
    full = "".join(new_lines)
    resp = "ok replace %s written=yes change=modified removed=%d added=%d check=pass\n" % (path, removed, added)
    h = heredoc_write(path, full)
    m = myedit_replace(path, req)
    th, tm, tr = ntok(h), ntok(m), ntok(resp)
    bh, bm, br = len(h.encode()), len(m.encode()), len(resp.encode())
    print("%-34s lines=%4d  heredoc tok=%6d bytes=%6d | myedit req tok=%5d bytes=%5d resp tok=%3d bytes=%3d | ratio tok=%.3f bytes=%.3f"
          % (name, len(lines), th, bh, tm, bm, tr, br, (tm + tr) / th, (bm + br) / bh))


def load(p):
    with open(p, "r", encoding="utf-8", newline="") as f:
        return f.read().splitlines(keepends=True)


def main():
    go = load(sys.argv[1])
    md = load(sys.argv[2])
    print("tokenizer", tok_path.replace(os.path.expanduser("~"), "~"))
    gi = next(i for i, l in enumerate(go) if "return" in l and len(l.strip()) > 12)
    gj = next(i for i, l in enumerate(go) if i > len(go) // 2 and "if " in l)
    run("go 1 line, line= anchor", "src/engine.go", go, [(gi, go[gi].replace("return", "return /*x*/"))], 0)
    run("go 1 line, 3 context lines", "src/engine.go", go, [(gi, go[gi].replace("return", "return /*x*/"))], 3)
    run("go 2 lines apart, line= anchor", "src/engine.go", go,
        [(gi, go[gi].replace("return", "return /*x*/")), (gj, go[gj].replace("if ", "if true && "))], 0)
    run("go 2 lines apart, 3 context", "src/engine.go", go,
        [(gi, go[gi].replace("return", "return /*x*/")), (gj, go[gj].replace("if ", "if true && "))], 3)
    mi = next(i for i, l in enumerate(md) if l.startswith("- ") and len(l) > 40)
    run("ko md 1 line, line= anchor", "docs/spec.md", md, [(mi, md[mi].rstrip("\n") + " 추가.\n")], 0)
    run("ko md 1 line, 3 context lines", "docs/spec.md", md, [(mi, md[mi].rstrip("\n") + " 추가.\n")], 3)
    short = go[:12]
    edits = [(k, short[k].replace("\t", "\t// ", 1)) for k in range(3, 9)]
    # 6 one-line blocks on adjacent lines. Adjacent ranges do not overlap (03 overlap rule).
    run("go 12-line file, 6 blocks, line=", "src/short.go", short, edits, 0)
    # One merged block. Per-edit 3-line context would overlap and be rejected, so merge.
    run_merged("go 12-line file, 1 block, line=", "src/short.go", short, 3, 9, edits, 0)
    run_merged("go 12-line file, 1 block, 3 ctx", "src/short.go", short, 3, 9, edits, 3)


def run_merged(name, path, lines, a, b, edits, ctx):
    new_lines = list(lines)
    for i, nl in edits:
        new_lines[i] = nl
    if ctx == 0:
        req = block(lines[a:b], new_lines[a:b], line=a + 1)
    else:
        lo, hi = max(0, a - ctx), min(len(lines), b + ctx)
        req = block(lines[lo:hi], new_lines[lo:hi])
    req += end()
    n = b - a
    resp = "ok replace %s written=yes change=modified removed=%d added=%d check=pass\n" % (path, n, n)
    h = heredoc_write(path, "".join(new_lines))
    m = myedit_replace(path, req)
    th, tm, tr = ntok(h), ntok(m), ntok(resp)
    bh, bm, br = len(h.encode()), len(m.encode()), len(resp.encode())
    print("%-34s lines=%4d  heredoc tok=%6d bytes=%6d | myedit req tok=%5d bytes=%5d resp tok=%3d bytes=%3d | ratio tok=%.3f bytes=%.3f"
          % (name, len(lines), th, bh, tm, bm, tr, br, (tm + tr) / th, (bm + br) / bh))


if __name__ == "__main__":
    main()
