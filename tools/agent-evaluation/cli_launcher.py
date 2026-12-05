#!/usr/bin/env python3
"""Evaluation launcher: isolate state/audit, leave the CLI request unchanged."""
import json
import os
from pathlib import Path
import subprocess
import sys
import time

env=os.environ.copy()
state=env['MYEDIT_EVAL_STATE']
env.update(HOME=state,XDG_STATE_HOME=state,LOCALAPPDATA=state)
command=[env['MYEDIT_EVAL_BINARY'],*sys.argv[1:]]
if '--help' not in sys.argv[1:] and '--version' not in sys.argv[1:]:
    command+=['--root',env['MYEDIT_EVAL_ROOT']]
data=sys.stdin.buffer.read()
started=time.monotonic()
result=subprocess.run(command,input=data,stdout=subprocess.PIPE,stderr=subprocess.PIPE,env=env,cwd=env['MYEDIT_EVAL_ROOT'])
try: structured=json.loads(result.stdout)
except Exception: structured=None
with Path(env['MYEDIT_EVAL_AUDIT']).open('a') as stream:
    stream.write(json.dumps({'kind':'cli','arguments':sys.argv[1:],'exit':result.returncode,'result':structured,'request_bytes':len(data),'seconds':round(time.monotonic()-started,6)},ensure_ascii=False)+'\n')
sys.stdout.buffer.write(result.stdout)
sys.stderr.buffer.write(result.stderr)
sys.exit(result.returncode)
