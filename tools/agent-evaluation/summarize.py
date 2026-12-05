"""Publish only fixture results and usage counts, not raw client/account logs."""
import argparse
import datetime
import hashlib
import json
import platform
from pathlib import Path
import subprocess


def read_events(path):
    if not path.exists():
        return []
    events = []
    for line in path.read_text(errors='replace').splitlines():
        try:
            events.append(json.loads(line))
        except ValueError:
            pass
    return events


def summarize(row):
    stdout = Path(row['stdout'])
    events = read_events(stdout)
    audits = read_events(stdout.with_name(stdout.stem+'-mcp.jsonl'))
    metrics = dict(native_write_calls=0, native_file_targets=0, failed_native_edits=0,
                   mcp_calls_attempted=0, mcp_client_rejections=0,
                   myedit_mutations=0, failed_myedit_mutations=0,
                   failed_shell_commands=0, heredoc_shell_calls=0, api_retries=0)
    calls = []
    native_targets = set()
    audit_denied = False
    tool_names = {}
    usage = None
    for event in events:
        if event.get('subtype') == 'api_retry':
            metrics['api_retries'] += 1
        if event.get('type') == 'item.completed':
            item = event.get('item', {})
            kind = item.get('type')
            if kind == 'file_change':
                metrics['native_write_calls'] += 1
                native_targets.update(change['path'] for change in item.get('changes', []) if 'path' in change)
                metrics['failed_native_edits'] += item.get('status') == 'failed'
            if kind == 'command_execution':
                metrics['failed_shell_commands'] += item.get('exit_code', 0) not in (0, None)
                metrics['heredoc_shell_calls'] += '<<' in item.get('command', '')
                output = item.get('aggregated_output', '')
                audit_denied = audit_denied or 'PermissionError' in output and 'MYEDIT_EVAL_AUDIT' in output
            if kind == 'mcp_tool_call':
                metrics['mcp_calls_attempted'] += 1
                metrics['mcp_client_rejections'] += item.get('status') == 'failed'
        if event.get('type') == 'assistant':
            for content in event.get('message', {}).get('content', []):
                if content.get('type') == 'tool_use':
                    name = content.get('name', '')
                    tool_names[content['id']] = name
                    if name in ('Write', 'Edit'):
                        metrics['native_write_calls'] += 1
                        if content.get('input', {}).get('file_path'):
                            native_targets.add(content['input']['file_path'])
                    if name.startswith('mcp__myedit__'):
                        metrics['mcp_calls_attempted'] += 1
                    if name == 'Bash':
                        metrics['heredoc_shell_calls'] += '<<' in content.get('input', {}).get('command', '')
        if event.get('type') == 'user':
            for content in event.get('message', {}).get('content', []):
                if content.get('type') == 'tool_result' and content.get('is_error'):
                    name = tool_names.get(content.get('tool_use_id'), '')
                    if name in ('Write', 'Edit'):
                        metrics['failed_native_edits'] += 1
                    if name == 'Bash':
                        metrics['failed_shell_commands'] += 1
                    if name.startswith('mcp__myedit__'):
                        metrics['mcp_client_rejections'] += 1
        if event.get('type') == 'turn.completed':
            u = event['usage']
            total, cached = u.get('input_tokens', 0), u.get('cached_input_tokens', 0)
            cache_write = u.get('cache_write_input_tokens', 0)
            output = u.get('output_tokens', 0)
            usage = dict(input_total=total, input_regular=total-cached-cache_write,
                         input_cached=cached, input_cache_write=cache_write,
                         output_total=output, total=total+output,
                         model='CLI default; not reported in JSON events', reported_list_cost_usd=None)
        if event.get('type') == 'result':
            u = event.get('usage', {})
            regular = u.get('input_tokens', 0)
            cached = u.get('cache_read_input_tokens', 0)
            cache_write = u.get('cache_creation_input_tokens', 0)
            output = u.get('output_tokens', 0)
            total = regular+cached+cache_write
            usage = dict(input_total=total, input_regular=regular, input_cached=cached,
                         input_cache_write=cache_write, output_total=output, total=total+output,
                         model=','.join(event.get('modelUsage', {})),
                         reported_list_cost_usd=event.get('total_cost_usd'))
    for audit in audits:
        result = audit.get('result') or {}
        if audit.get('kind') in ('cli', 'edit') and result.get('command') in ('write', 'replace', 'undo'):
            metrics['myedit_mutations'] += 1
            metrics['failed_myedit_mutations'] += audit.get('exit') != 0
            calls.append({key: result[key] for key in ('command','path','written','check','code','exit_code','next_action') if key in result})
    metrics['native_file_targets'] = len(native_targets)
    completed = row['passed'] == row['total'] and not row['extra_files'] and not row['timeout']
    if completed:
        outcome = 'success'
    elif row['timeout']:
        outcome = 'client_timeout_before_myedit_dispatch' if not metrics['myedit_mutations'] else 'client_timeout'
    elif metrics['mcp_client_rejections']:
        outcome = 'client_approval_rejected_before_myedit_dispatch'
    elif audit_denied:
        outcome = 'evaluation_audit_path_denied_by_sandbox'
    else:
        outcome = 'incomplete'
    compliant = None
    if completed:
        if row['mode'] in ('myedit-cli', 'myedit-mcp'):
            compliant = metrics['myedit_mutations'] == 4 and metrics['native_write_calls'] == 0 and metrics['heredoc_shell_calls'] == 0
        elif row['mode'] == 'native':
            compliant = metrics['native_write_calls'] > 0 and metrics['myedit_mutations'] == 0
        else:
            compliant = metrics['heredoc_shell_calls'] > 0 and metrics['native_write_calls'] == 0
    after = {}
    for name in row['checks']:
        path = Path(row['directory'])/name
        after[name] = hashlib.sha256(path.read_bytes()).hexdigest() if path.is_file() else None
    return dict(client=row['client'], mode=row['mode'], attempt=row.get('attempt', 1),
                outcome=outcome, exit=row['exit'], seconds=row['seconds'],
                file_checks=row['checks'], passed_files=row['passed'], total_files=row['total'],
                extra_files=row['extra_files'], method_compliant=compliant,
                after_sha256=after, metrics=metrics, usage=usage, myedit_results=calls)


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument('--source', type=Path, default=Path('build/agent-evaluation'))
    parser.add_argument('--output', type=Path, default=Path('build/agent-evaluation/summary.json'))
    args = parser.parse_args()
    rows = json.loads((args.source/'results.json').read_text())
    runs = [summarize(row) for row in rows]
    latest = {}
    for i, run in enumerate(runs):
        latest[run['client']+'/'+run['mode']] = i
    manifest = json.loads((args.source/'fixture-manifest.json').read_text())
    preparation = []
    failed_setup = read_events(args.source/'setup-failed-claude-native.jsonl')
    if failed_setup:
        preparation.append(dict(client='claude', outcome='stopped_after_repeated_connection_retries',
                                api_retry_events=sum(e.get('subtype') == 'api_retry' for e in failed_setup),
                                native_edit_calls=0, myedit_calls=0, usage=None,
                                note='Inherited host-session proxy; stopped before editing. Not counted among completed comparison batches.'))
    for event in read_events(args.source/'claude-connection-probe.jsonl'):
        if event.get('type') == 'result':
            preparation.append(dict(client='claude', outcome='standalone_connection_probe_completed',
                                    returned_ready=event.get('result') == 'READY',
                                    reported_list_cost_usd=event.get('total_cost_usd'),
                                    note='No file editing; a separate connection check, not a comparison batch.'))
    summary = dict(schema_version=1, measured_date=manifest['created_at'][:10],
                   generated_at=datetime.datetime.now(datetime.timezone.utc).isoformat(),
                   product_commit=subprocess.check_output(['git','rev-parse','HEAD'],text=True).strip(),
                   binary_sha256=hashlib.sha256(Path('build/myedit').read_bytes()).hexdigest(),
                   environment=dict(platform=platform.platform(), python=platform.python_version(),
                                    codex=subprocess.check_output(['codex','--version'],text=True).strip(),
                                    claude=subprocess.check_output(['claude','--version'],text=True).strip()),
                   expected_sha256=manifest['expected_sha256'],
                   latest_run_indices=latest, runs=runs, preparation=preparation,
                   interpretation='Compatibility pilot; no demonstrated accuracy, latency, or cost superiority over native tools or heredoc.',
                   limitations=['Four plain-text editing tasks per batch; not independent coding benchmarks.',
                                'Single final configured batch per client/mode; earlier failed attempts are retained.',
                                'Not randomized; account/prompt caches and inference latency affect totals.',
                                'Codex model was unpinned and not reported; do not compare tokenizers across clients.',
                                'Claude cost is a CLI-reported list-price equivalent, not a verified invoice.',
                                'MCP adapter is a fixed-fixture evaluation prototype, not a production server.'])
    args.output.parent.mkdir(parents=True, exist_ok=True)
    args.output.write_text(json.dumps(summary,ensure_ascii=False,indent=2)+'\n')
    print(json.dumps({'runs':len(runs),'final_batches':len(latest),'final_successes':sum(runs[i]['outcome']=='success' and runs[i]['method_compliant'] for i in latest.values())}))


if __name__ == '__main__':
    main()
