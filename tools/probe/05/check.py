import sys
import warnings

def out(line):
    sys.stdout.buffer.write(line.encode("utf-8", "backslashreplace") + b"\n")
    sys.stdout.flush()

def report(name, lineno, col, msg):
    if isinstance(lineno, int) and lineno > 0:
        col = col if isinstance(col, int) and col > 0 else 0
        out("%s:%d:%d: %s" % (name, lineno, col, msg))
    else:
        out("%s: %s" % (name, msg))
    return 3

def check_py(name, src):
    warnings.simplefilter("ignore")
    try:
        compile(src, name, "exec", dont_inherit=True)
    except SyntaxError as e:
        return report(name, e.lineno, e.offset, e.msg)
    except ValueError as e:
        return report(name, 0, 0, str(e))
    return 0

class BadConstant(Exception):
    pass

def bad_constant(c):
    raise BadConstant("invalid constant " + c)

def check_json(name, src):
    import json
    try:
        text = src.decode("utf-8-sig")
    except UnicodeDecodeError as e:
        line = src.count(b"\n", 0, e.start) + 1
        return report(name, line, 0, "invalid UTF-8: " + e.reason)
    try:
        json.loads(text, parse_constant=bad_constant, parse_int=str)
    except json.JSONDecodeError as e:
        return report(name, e.lineno, e.colno, e.msg)
    except BadConstant as e:
        return report(name, 0, 0, str(e))
    return 0

def main():
    if len(sys.argv) != 3 or sys.argv[1] not in ("py", "json"):
        sys.stderr.write("usage: check.py py|json FILE\n")
        return 4
    with open(sys.argv[2], "rb") as f:
        src = f.read()
    check = check_py if sys.argv[1] == "py" else check_json
    return check(sys.argv[2], src)

try:
    sys.exit(main())
except SystemExit:
    raise
except BaseException as e:
    sys.stderr.write("internal: %s: %s\n" % (type(e).__name__, e))
    sys.exit(4)
