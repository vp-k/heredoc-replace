"""Isolated evaluation adapter, not a shipped myedit MCP implementation."""
import hashlib
import json
import os
from pathlib import Path
import secrets
import subprocess
import sys
import time

ROOT = Path(os.environ['MYEDIT_EVAL_ROOT']).resolve()
STATE = Path(os.environ['MYEDIT_EVAL_STATE']).resolve()
BINARY = os.environ['MYEDIT_EVAL_BINARY']
AUDIT = Path(os.environ['MYEDIT_EVAL_AUDIT'])
TARGETS = {'created.txt', 'settings.txt', 'services.txt', 'large.txt'}

def log(entry):
    with AUDIT.open('a') as stream:
        stream.write(json.dumps(entry, ensure_ascii=False) + '\n')

def target_path(value):
    candidate = (ROOT / value).resolve()
    if candidate.parent != ROOT or candidate.name not in TARGETS:
        raise ValueError('Only the four named fixture files may be edited')
    return candidate.name

def body(value):
    if not value:
        return ''
    return value if value.endswith('\n') else value + '\n'

def invoke(name, args):
    path = target_path(args['path'])
    command = [BINARY, name, path, '--root', str(ROOT), '--agent']
    request = ''
    if name != 'undo':
        serialized = json.dumps(args, ensure_ascii=False)
        tag = secrets.token_hex(4)
        while tag in serialized:
            tag = secrets.token_hex(4)
        if name == 'write':
            content = args['content']
            if args.get('overwrite', False):
                command.append('--overwrite')
            no_eol = ' noeol' if content and not content.endswith('\n') else ''
            request = f'@@@ WRITE {tag}{no_eol}\n' + body(content) + f'@@@ DONE {tag}\n'
        else:
            for edit in args['edits']:
                line = f" line={edit['line']}" if edit.get('line') else ''
                request += f'@@@ OLD {tag}{line}\n' + body(edit['old'])
                request += f'@@@ NEW {tag}\n' + body(edit['new']) + f'@@@ DONE {tag}\n'
        request += f'@@@ END {tag} ✓\n'
        command.append('--input-timeout=5s')
        if args.get('expected_sha256'):
            command += ['--expect-sha256', args['expected_sha256']]
    env = os.environ.copy()
    env.update(HOME=str(STATE), XDG_STATE_HOME=str(STATE), LOCALAPPDATA=str(STATE))
    started = time.monotonic()
    completed = subprocess.run(command, input=request.encode(), stdout=subprocess.PIPE,
                               stderr=subprocess.PIPE, cwd=ROOT, env=env)
    result = json.loads(completed.stdout)
    log({'kind': 'edit', 'tool': name, 'arguments': args, 'exit': completed.returncode,
         'result': result, 'seconds': round(time.monotonic()-started, 6),
         'request_bytes': len(request.encode())})
    return {'content': [{'type': 'text', 'text': json.dumps(result, ensure_ascii=False)}],
            'structuredContent': result, 'isError': False}

path_schema = {'type': 'string', 'description': 'One of created.txt, settings.txt, services.txt, large.txt'}
hash_schema = {'type': 'string', 'pattern': '^[0-9a-fA-F]{64}$'}
annotations = {'readOnlyHint': False, 'destructiveHint': True, 'idempotentHint': False, 'openWorldHint': False}
TOOLS = [
    {'name': 'write', 'description': 'Create a UTF-8 text file, or overwrite only with overwrite=true. Tags/framing and EOF are handled by the adapter. Existing BOM and line endings are preserved. Inspect written and next_action in every result; never blindly retry or undo.',
     'inputSchema': {'type': 'object', 'properties': {'path': path_schema, 'content': {'type': 'string'}, 'overwrite': {'type': 'boolean'}, 'expected_sha256': hash_schema}, 'required': ['path','content'], 'additionalProperties': False}, 'annotations': annotations},
    {'name': 'replace', 'description': 'Replace exact whole-line anchors. Supply one or several old/new text blocks, with LF-delimited lines and optional final LF. Preserve target BOM/CRLF automatically. Add surrounding full-line context or line=N to disambiguate. No fuzzy edits: candidates are advisory. Adapter handles framing and EOF. Inspect written and next_action even on errors.',
     'inputSchema': {'type': 'object', 'properties': {'path': path_schema, 'edits': {'type': 'array','minItems': 1,'items': {'type': 'object','properties': {'old': {'type': 'string'},'new': {'type': 'string'},'line': {'type': 'integer','minimum': 1}},'required': ['old','new'],'additionalProperties': False}}, 'expected_sha256': hash_schema}, 'required': ['path','edits'], 'additionalProperties': False}, 'annotations': annotations},
    {'name': 'undo', 'description': 'Undo the last edit only. Never use automatically after a failed edit.',
     'inputSchema': {'type': 'object','properties': {'path': path_schema},'required': ['path'],'additionalProperties': False}, 'annotations': annotations},
]

for line in sys.stdin:
    message = {}
    try:
        message = json.loads(line)
        method = message.get('method')
        log({'kind':'method','method':method})
        if 'id' not in message:
            continue
        if method == 'initialize':
            result = {'protocolVersion': message['params']['protocolVersion'], 'capabilities': {'tools': {'listChanged': False}}, 'serverInfo': {'name': 'myedit-evaluation', 'version': '0.0.0'}}
            log({'kind':'initialize','protocol':message['params']['protocolVersion']})
        elif method == 'tools/list':
            result = {'tools': TOOLS}
        elif method == 'tools/call':
            params = message['params']
            if params['name'] not in {'write','replace','undo'}:
                raise ValueError('Unknown tool')
            result = invoke(params['name'], params.get('arguments', {}))
        elif method == 'ping':
            result = {}
        else:
            print(json.dumps({'jsonrpc':'2.0','id':message['id'],'error':{'code':-32601,'message':'Unsupported method: '+str(method)}}),flush=True)
            continue
        response = {'jsonrpc':'2.0','id':message['id'],'result':result}
    except Exception as error:
        log({'kind':'adapter-error','error':str(error)})
        response = {'jsonrpc':'2.0','id':message.get('id'), 'error': {'code':-32603,'message':str(error)}}
    print(json.dumps(response, ensure_ascii=False), flush=True)
