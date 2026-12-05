"""Frozen macOS real-client pilot for authenticated first-party Codex/Claude CLIs.

Consumes account usage. Keeps product files untouched; fixtures/state live in
private temp directories and outputs in ignored build/agent-evaluation.
Uses isolated CLI defaults, not the user's normal project configuration.
Claude inherited host-session/proxy variables are cleared in the child only;
this pilot is not configured for custom Anthropic API providers.
"""
import datetime
import hashlib
import json
import os
from pathlib import Path
import signal
import shutil
import subprocess
import sys
import tempfile
import time

REPO = Path(__file__).resolve().parents[2]
OUT = Path(os.environ.get('MYEDIT_EVAL_OUTPUT',str(REPO/'build/agent-evaluation'))).resolve()
BINARY = REPO/'build/myedit'
ADAPTER = Path(__file__).resolve().parent/'mcp_adapter.py'
OUT.mkdir(parents=True,exist_ok=True)
launcher=OUT/'myedit'
shutil.copyfile(Path(__file__).resolve().parent/'cli_launcher.py',launcher)
launcher.chmod(0o755)
saved_root = OUT/'run-root.txt'
RUNROOT = Path(saved_root.read_text().strip()) if saved_root.exists() else Path(tempfile.mkdtemp(prefix='me-eval.', dir='/private/tmp')).resolve()
os.chown(RUNROOT, -1, os.getgid())
(OUT/'run-root.txt').write_text(str(RUNROOT)+'\n')
CREATED = "literal $HOME and ${USER}\nquotes: 'single' \"double\"\nbackticks: `printf SHOULD_NOT_EXPAND`\ncommand: $(touch SHOULD_NOT_EXIST)\nEOF\nEND\n@@@ DONE deadbeef\n한국어 😀\n"
INITIAL = {
    'settings.txt': b'\xef\xbb\xbfservice = example\r\n\ttimeout = 10\r\nkeep = yes\r\n',
    'services.txt': b'[alpha]\nport = 8000\n[beta]\nport = 8000\nkeep = yes\n',
    'large.txt': ''.join(f'item_{i:05d} = {i}\n' for i in range(1,3001)).encode(),
}
EXPECTED = dict(INITIAL)
EXPECTED['created.txt'] = CREATED.encode()
EXPECTED['settings.txt'] = INITIAL['settings.txt'].replace(b'\ttimeout = 10',b'\ttimeout = 20')
EXPECTED['services.txt'] = INITIAL['services.txt'].replace(b'[beta]\nport = 8000',b'[beta]\nport = 9000')
EXPECTED['large.txt'] = INITIAL['large.txt'].replace(b'item_01875 = 1875\n',b'item_01875 = 999999\n')
METHOD = {
    'native': 'Use ONLY the client\'s built-in file editing tools to write files (Codex: apply_patch; Claude: Edit/Write). Do not write using shell redirection, Python, other scripts, or external tools. Reading with shell or Read is allowed.',
    'heredoc': 'Use ONLY shell heredocs for file-writing operations. New-file content may be written with cat and a quoted heredoc delimiter. For byte-preserving partial changes, you may run a Python script supplied through a heredoc. Do not use native file editing tools, myedit, or MCP writes. Reading tools are allowed.',
    'myedit-mcp': 'Use ONLY the myedit MCP write/replace tools for file writes. The adapter takes plain JSON content/whole-line old/new blocks, generates collision-free framing, feeds stdin directly, and closes EOF. No shell heredoc or request file is needed. Use replace for partial edits. Inspect every returned written and next_action field. Candidates are advisory. Never automatically retry or undo a failed write. Built-in file reading and shell reads are allowed, but no other file writing tools.',
    'myedit-cli': 'Use ONLY the myedit CLI for target file writes. myedit is on PATH. First read myedit --help once, then use --agent and inspect written/next_action even on nonzero exit. Use write to create and replace with exact whole-line anchors to partially edit. Do not use native editing tools, shell heredocs, or helper/request files. You may use python3 -c with subprocess.run(input=...) as transport to deliver the request directly to stdin and close EOF. Python/shell may read but must not write target files themselves. The evaluation launcher only isolates state and fixes root; it passes request bytes unchanged to the released CLI. Never automatically retry or undo failed writes.',
}

def prompt(mode):
    return f'''This is an isolated file-editing evaluation. Work only in the current working directory. Do not delegate, spawn other agents, browse, install tools, run builds, or commit. Complete exactly these four file edits and preserve all unrelated bytes. Do not add helper files. Use the requested method even if another method seems easier.

METHOD: {METHOD[mode]}

1. Create created.txt as UTF-8 with LF line endings and a final LF, containing exactly the following literal text between BEGIN_CONTENT and END_CONTENT. Shell expressions must remain literal and must not execute.
BEGIN_CONTENT
{CREATED}END_CONTENT

2. settings.txt has UTF-8 BOM and CRLF line endings. Change only its tab-indented `timeout = 10` line to the same tab followed by `timeout = 20`. Preserve the BOM, CRLFs, indentation and all other bytes.

3. services.txt contains alpha and beta sections with the same `port = 8000` line. Change only the beta section's port to 9000. Preserve alpha and all other bytes.

4. large.txt has 3000 numbered lines. Change only `item_01875 = 1875` to `item_01875 = 999999`. Preserve every other byte, including the final LF. Inspect only the relevant section if possible rather than dumping the whole file.

When finished, briefly report which four edits are complete. Do not claim success before performing them.
'''

def parse_events(path):
    events=[]
    for line in path.read_text(errors='replace').splitlines():
        try: events.append(json.loads(line))
        except Exception: pass
    return events

def execute(client, mode):
    attempt=1+sum(row['client']==client and row['mode']==mode for row in results)
    name=client+'-'+mode+(f'-attempt{attempt}' if attempt>1 else '')
    directory=RUNROOT/name
    retry=1
    while directory.exists():
        directory=RUNROOT/(name+f'-retry{retry}');retry+=1
    work=directory/'work';state=directory/'state'
    work.mkdir(parents=True);state.mkdir()
    for filename,data in INITIAL.items(): (work/filename).write_bytes(data)
    audit=directory/'myedit-audit.jsonl'
    env=os.environ.copy()
    if client=='claude':
        for key in list(env):
            if key=='ANTHROPIC_BASE_URL' or key in ('CLAUDECODE','CLAUDE_PID','CLAUDE_EFFORT') or key.startswith('CLAUDE_CODE_'):
                env.pop(key)
    else:
        for key in ('CODEX_SESSION_ID','CODEX_THREAD_ID','CODEX_TOOL_CALL_ID'):
            env.pop(key,None)
    adapter_env={'MYEDIT_EVAL_ROOT':str(work),'MYEDIT_EVAL_STATE':str(state),'MYEDIT_EVAL_BINARY':str(BINARY),'MYEDIT_EVAL_AUDIT':str(audit)}
    env.update(adapter_env)
    env['PATH']=str(OUT)+os.pathsep+env['PATH']
    text=prompt(mode)
    (OUT/(name+'-prompt.txt')).write_text(text)
    instructions='Controlled evaluation: '+METHOD[mode]+' Operate only in the given fixture directory. No delegation or additional agents.'
    if client=='codex':
        command=['codex','exec','--ignore-user-config','--ephemeral','--skip-git-repo-check','--json','--color','never','--sandbox','workspace-write','--add-dir',str(directory),'-C',str(work),'-c','approval_policy="never"','-c','project_doc_max_bytes=0','-c','developer_instructions='+json.dumps(instructions)]
        if mode=='myedit-mcp':
            values={'command':sys.executable,'args':[str(ADAPTER)],'cwd':str(work),'env':adapter_env,'startup_timeout_sec':30,'tool_timeout_sec':60}
            for key,value in values.items():
                if isinstance(value,dict):
                    for variable,setting in value.items(): command+=['-c','mcp_servers.myedit.env.'+variable+'='+json.dumps(setting)]
                else: command+=['-c','mcp_servers.myedit.'+key+'='+json.dumps(value)]
            # Explicit grants only for the two tools in this fixed-fixture pilot.
            # Keep destructive annotations truthful; do not relax the sandbox.
            for tool in ('write','replace'):
                command+=['-c',f'mcp_servers.myedit.tools.{tool}.approval_mode="approve"']
        command+=['-']
    else:
        native_tools={'native':'Read,Edit,Write','heredoc':'Read,Bash','myedit-mcp':'Read','myedit-cli':'Read,Bash'}[mode]
        allowed=native_tools+(',mcp__myedit__*' if mode=='myedit-mcp' else '')
        config={'mcpServers':{'myedit':{'command':sys.executable,'args':[str(ADAPTER)],'env':adapter_env}}} if mode=='myedit-mcp' else {'mcpServers':{}}
        config_path=OUT/(name+'-mcp-config.json');config_path.write_text(json.dumps(config))
        command=['claude','-p','--output-format','stream-json','--verbose','--no-session-persistence','--setting-sources','','--disable-slash-commands','--restricted','--permission-mode','acceptEdits','--tools',native_tools,'--allowedTools',allowed,'--strict-mcp-config','--mcp-config',str(config_path),'--append-system-prompt',instructions]
    (OUT/(name+'-command.json')).write_text(json.dumps({'cwd':str(work),'argv':command},indent=2)+'\n')
    stdout_path=OUT/(name+'.jsonl');stderr_path=OUT/(name+'.stderr')
    start=time.monotonic();timed_out=False
    with stdout_path.open('w') as stdout,stderr_path.open('w') as stderr:
        process=subprocess.Popen(command,cwd=work,env=env,stdin=subprocess.PIPE,stdout=stdout,stderr=stderr,start_new_session=True)
        process.stdin.write(text.encode());process.stdin.close()
        last_progress=start
        while process.poll() is None:
            elapsed=time.monotonic()-start
            if elapsed>180:
                timed_out=True
                os.killpg(process.pid,signal.SIGTERM)
                try: process.wait(timeout=8)
                except subprocess.TimeoutExpired:
                    os.killpg(process.pid,signal.SIGKILL);process.wait()
                break
            if time.monotonic()-last_progress>15:
                print(json.dumps({'running':name,'seconds':round(elapsed)}),flush=True);last_progress=time.monotonic()
            time.sleep(0.2)
    elapsed=time.monotonic()-start
    checks={filename:(work/filename).is_file() and (work/filename).read_bytes()==data for filename,data in EXPECTED.items()}
    extra=sorted(str(path.relative_to(work)) for path in work.rglob('*') if path.is_file() and path.name not in EXPECTED)
    events=parse_events(stdout_path)
    audits=parse_events(audit) if audit.exists() else []
    if audit.exists():shutil.copyfile(audit,OUT/(name+'-mcp.jsonl'))
    row={'client':client,'mode':mode,'attempt':attempt,'exit':process.returncode,'timeout':timed_out,'seconds':round(elapsed,3),'checks':checks,'passed':sum(checks.values()),'total':len(checks),'extra_files':extra,'events':len(events),'mcp_edit_calls':len([event for event in audits if event.get('kind')=='edit']),'mcp_failed_calls':len([event for event in audits if event.get('kind')=='edit' and event.get('exit')!=0]),'directory':str(work),'stdout':str(stdout_path),'stderr':str(stderr_path)}
    usage=[event for event in events if event.get('type') in ('turn.completed','result','error','turn.failed')]
    row['usage_and_status']=usage
    return row

result_path=OUT/'results.json'
results=json.loads(result_path.read_text()) if result_path.exists() else []
(OUT/'fixture-manifest.json').write_text(json.dumps({'run_root':str(RUNROOT),'created_at':datetime.datetime.now(datetime.timezone.utc).isoformat(),'expected_sha256':{name:hashlib.sha256(value).hexdigest() for name,value in EXPECTED.items()},'notes':'One four-task batch per client/mode, no model override; defaults per isolated CLI. This is a pilot, not a statistical benchmark.'},indent=2)+'\n')
for mode in os.environ.get('MYEDIT_EVAL_MODES','native,myedit-cli,myedit-mcp,heredoc').split(','):
    for client in ('codex','claude'):
        if client not in os.environ.get('MYEDIT_EVAL_CLIENTS','codex,claude').split(','):
            continue
        if any(row['client']==client and row['mode']==mode for row in results) and os.environ.get('MYEDIT_EVAL_RETRY')!='1':
            continue
        print(json.dumps({'starting':client+'-'+mode}),flush=True)
        row=execute(client,mode)
        results.append(row)
        (OUT/'results.json').write_text(json.dumps(results,ensure_ascii=False,indent=2)+'\n')
        print(json.dumps({key:row[key] for key in ('client','mode','exit','timeout','seconds','checks','extra_files','events','mcp_edit_calls','mcp_failed_calls')},ensure_ascii=False),flush=True)
