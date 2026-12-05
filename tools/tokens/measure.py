import argparse
import csv
import hashlib
import importlib.metadata
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import tempfile

REPO = Path(__file__).resolve().parents[2]
SAMPLES = REPO / "testdata" / "tokens"
EXPECTED_TOKENIZER = "fb7b63191e9bb045082c79fd742a3106a12c99513ab30df4a0d47fa6cb6fd0ab"
TOKENIZER_VERSION = "0.23.1"
PROGRAM = "heredoc-replace"
TAG = "9f2c"
WRITE_TAG = "f3a7"
CONFIRM = f"@@@ END {TAG} ✓\n"


def source_lines(filename, length=None):
    data = (SAMPLES / filename).read_bytes().decode("utf-8")
    lines = data.splitlines(keepends=True)
    if any(not line.endswith("\n") for line in lines):
        raise ValueError(f"fixture has a line ending that cannot be sent by heredoc: {filename}")
    return lines[:length]


def edits_for(kind, lines):
    far = len(lines) // 2
    if kind == "go":
        a = next(i for i, line in enumerate(lines) if "return" in line and len(line.strip()) > 12)
        b = next(i for i, line in enumerate(lines) if i > far and "if " in line)
        return [(a, lines[a].replace("return", "return /*x*/")), (b, lines[b].replace("if ", "if true && "))]
    choices = [i for i, line in enumerate(lines) if line.startswith("- ") and len(line) > 40]
    a, b = choices[0], next(i for i in choices if i > far)
    return [(i, lines[i].rstrip("\n") + " 추가.\n") for i in (a, b)]


def commands(path, request, result):
    if "EOF\n" in result.splitlines(keepends=True) or "MYEDIT_9F2C\n" in request.splitlines(keepends=True):
        raise ValueError("fixture collides with a heredoc delimiter")
    baseline = f"cat > {path} <<'EOF'\n{result}EOF\n"
    patch = f"{PROGRAM} patch {path} <<'MYEDIT_9F2C'\n{request}MYEDIT_9F2C\n"
    delimiter = f"MYEDIT_{WRITE_TAG.upper()}"
    if delimiter in result.splitlines() or re.search(rf"(?m)^@@@ \S+ {WRITE_TAG}(?=\s|$)", result):
        raise ValueError("write fixture collides with a request marker or heredoc delimiter")
    payload = f"@@@ WRITE {WRITE_TAG}\n{result}@@@ DONE {WRITE_TAG}\n@@@ END {WRITE_TAG} ✓\n"
    write = f"{PROGRAM} write --overwrite {path} <<'{delimiter}'\n{payload}{delimiter}\n"
    return baseline, patch, write


def freeze():
    rows = []
    data = SAMPLES / "cases"
    data.mkdir(exist_ok=True)
    for kind, source, target in (("go", "sample_engine.go", "src/engine.go"), ("ko", "sample_ko.md", "docs/spec.md")):
        for length in (200, 300, 400, len(source_lines(source))):
            lines = source_lines(source, length)
            edits = edits_for(kind, lines)
            for count in (1, 2):
                edited = list(lines)
                for index, value in edits[:count]:
                    edited[index] = value
                result = "".join(edited)
                for context in (0, 3):
                    request = ""
                    for index, _ in edits[:count]:
                        start, end = max(0, index-context), min(length, index+context+1)
                        anchor = lines[start:end]
                        matches = sum(lines[i:i+len(anchor)] == anchor for i in range(length-len(anchor)+1))
                        if matches != 1:
                            raise ValueError(f"{kind} {length}: anchor at line {index+1} has {matches} matches")
                        line = f" line={index+1}" if context == 0 else ""
                        request += f"@@@ OLD {TAG}{line}\n" + "".join(anchor)
                        request += f"@@@ NEW {TAG}\n" + "".join(edited[start:end]) + f"@@@ DONE {TAG}\n"
                    request += CONFIRM
                    name = f"{kind}-{length}-{count}-ctx{context}"
                    (data / f"{name}.request").write_bytes(request.encode())
                    if context == 0:
                        (data / f"{kind}-{length}-{count}.expected").write_bytes(result.encode())
                    rows.append({"name": name, "source": source, "path": target, "lines": length,
                                 "edits": count, "context": context, "request": f"cases/{name}.request",
                                 "expected": f"cases/{kind}-{length}-{count}.expected"})
    (SAMPLES / "cases.json").write_bytes((json.dumps(rows, indent=2) + "\n").encode())
    paths = sorted(set(
        [p.relative_to(REPO).as_posix() for p in (REPO / "tools/probe").rglob("*") if p.is_file()] +
        [p.relative_to(REPO).as_posix() for p in (REPO / "testdata").rglob("*")
         if p.is_file() and p.name != "SHA256SUMS"]))
    manifest = "".join(f"{digest((REPO/path).read_bytes())}  {path}\n" for path in paths)
    (REPO / "testdata" / "SHA256SUMS").write_bytes(manifest.encode())


def digest(data):
    return hashlib.sha256(data).hexdigest()


def tokenizer_at(path):
    from tokenizers import Tokenizer
    if importlib.metadata.version("tokenizers") != TOKENIZER_VERSION:
        raise ValueError(f"expected tokenizers {TOKENIZER_VERSION}")
    actual = digest(path.read_bytes())
    if actual != EXPECTED_TOKENIZER:
        raise ValueError(f"tokenizer SHA-256 {actual} does not match {EXPECTED_TOKENIZER}")
    print(f"tokenizer_sha256={actual}")
    return Tokenizer.from_file(str(path))


def run_command(temp, args, source, script, binary, verb, expected):
    root = Path(temp) / "root"
    state = Path(temp) / "state"
    bindir = Path(temp) / "bin"
    state.mkdir()
    bindir.mkdir()
    target = root / args["path"]
    target.parent.mkdir(parents=True)
    target.write_bytes(source)

    env = os.environ.copy()
    for name in ("MYEDIT_ROOT", "BASH_ENV", "ENV"):
        env.pop(name, None)
    env.update({"LOCALAPPDATA": str(state), "XDG_STATE_HOME": str(state), "HOME": str(state)})
    env["PATH"] = os.pathsep.join(str(p) for p in [bindir, args["gofmt"], args["bash"].parent, env.get("PATH", "")])
    if binary is not None:
        executable = bindir / (PROGRAM + (".exe" if os.name == "nt" else ""))
        shutil.copy2(binary, executable)
    result = subprocess.run([str(args["bash"]), "--noprofile", "--norc", "-s"], cwd=root, env=env,
                            input=script.encode(), stdout=subprocess.PIPE, stderr=subprocess.PIPE, timeout=30)
    valid_output = result.stdout.startswith(f"ok {verb} ".encode("ascii")) if verb else not result.stdout
    if result.stderr or result.returncode not in (0, 10) or not valid_output:
        raise RuntimeError(f'{args["name"]}: exit {result.returncode}, stdout={result.stdout!r}, stderr={result.stderr!r}')
    sha = digest(target.read_bytes())
    if sha != expected:
        raise ValueError(f'{args["name"]}: result SHA-256 {sha}, expected {expected}')
    check_time = 0.0
    traces = list(bindir.glob("myedit-trace-*.txt"))
    if traces:
        trace = traces[0].read_text(encoding="utf-8")
        start = re.search(r"(?m)^(\d+) check\.begin before ", trace)
        end = re.search(r"(?m)^(\d+) quarantine\.remove before ", trace)
        if start and end:
            check_time = (int(end[1]) - int(start[1])) / 1_000_000
    return result.stdout.decode("ascii"), check_time


def run_matrix(opts):
    tokenizer = tokenizer_at(opts.tokenizer)
    count_tokens = lambda text: len(tokenizer.encode(text, add_special_tokens=False).ids)
    rows = json.loads((SAMPLES / "cases.json").read_text(encoding="utf-8"))
    threshold_failed = False
    with opts.output.open("w", encoding="utf-8", newline="") as report:
        writer = csv.writer(report, delimiter="\t", lineterminator="\n")
        writer.writerow(["case", "lines", "edits", "anchor_context", "result_sha256", "baseline_tokens",
                         "patch_request_tokens", "patch_response_tokens", "write_request_tokens",
                         "write_response_tokens", "token_ratio", "byte_ratio", "isolated_check_ms"])
        for row in rows:
            source = "".join(source_lines(row["source"], row["lines"])).encode()
            request = (SAMPLES / row["request"]).read_bytes().decode()
            result = (SAMPLES / row["expected"]).read_bytes()
            sha = digest(result)
            baseline, patch, write = commands(row["path"], request, result.decode())
            args = dict(row, bash=opts.bash, gofmt=opts.gofmt_dir)
            runs = ((baseline, None, None), (patch, opts.release_binary, "patch"),
                    (write, opts.release_binary, "write"), (patch, opts.fault_binary, "patch"))
            measurements = []
            for cmd, executable, verb in runs:
                with tempfile.TemporaryDirectory(prefix="myedit-g1-") as temp:
                    if any((parent / ".git").exists() for parent in Path(temp).resolve().parents):
                        raise ValueError("token measurement directory is in a work tree")
                    measurements.append(run_command(temp, args, source, cmd, executable, verb, sha))
            _, (patch_out, _), (write_out, _), (_, check_time) = measurements
            baseline_tokens = count_tokens(baseline)
            token_ratio = (count_tokens(patch) + count_tokens(patch_out)) / baseline_tokens
            byte_ratio = (len(patch.encode()) + len(patch_out.encode())) / len(baseline.encode())
            writer.writerow([row["name"], row["lines"], row["edits"], row["context"], sha,
                             baseline_tokens, count_tokens(patch), count_tokens(patch_out),
                             count_tokens(write), count_tokens(write_out), f"{token_ratio:.6f}",
                             f"{byte_ratio:.6f}", f"{check_time:.3f}"])
            if row["lines"] >= 300 and token_ratio > 0.15:
                threshold_failed = True
    return int(threshold_failed)


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--freeze", action="store_true")
    resolve_path = lambda text: Path(text).resolve()
    for arg in ("tokenizer", "bash", "gofmt-dir", "output"):
        parser.add_argument(f"--{arg}", type=resolve_path)
    parser.add_argument("--release-binary", "--myedit", type=resolve_path)
    parser.add_argument("--fault-binary", "--fault-myedit", type=resolve_path)
    opts = parser.parse_args()
    if opts.freeze:
        freeze()
        return 0
    for name in ("tokenizer", "bash", "gofmt_dir", "release_binary", "fault_binary", "output"):
        if getattr(opts, name) is None:
            parser.error(f"--{name.replace('_', '-')} is required")
    return run_matrix(opts)


if __name__ == "__main__":
    raise SystemExit(main())
