// Shows how a Node executor's default stdin affects a program that reads stdin.
const { spawn, execFile } = require('child_process');
const [stub, req] = process.argv.slice(2);

function run(name, file, args, opts, endStdin) {
  return new Promise((resolve) => {
    const t0 = Date.now();
    const c = spawn(file, args, opts);
    let out = '';
    if (c.stdout) c.stdout.on('data', (d) => (out += d));
    if (endStdin && c.stdin) c.stdin.end();
    const timer = setTimeout(() => { c.kill(); }, 3000);
    c.on('exit', (code, sig) => {
      clearTimeout(timer);
      const src = (out.match(/src=\S+ stdin=\S+/) || ['-'])[0];
      console.log(`${name}: exit=${code} signal=${sig} ms=${Date.now() - t0} ${src}`);
      resolve();
    });
  });
}

(async () => {
  await run('spawn-default-no-input', stub, ['write', 'a.py'], {}, false);
  await run('spawn-default-with-input', stub, ['write', 'a.py', '--input', req], {}, false);
  await run('spawn-stdin-ignore', stub, ['write', 'a.py'], { stdio: ['ignore', 'pipe', 'pipe'] }, false);
  await run('spawn-stdin-ended', stub, ['write', 'a.py'], {}, true);
  await new Promise((resolve) => {
    const t0 = Date.now();
    const c = execFile(stub, ['write', 'a.py'], { timeout: 3000 }, (err, stdout) => {
      const src = (stdout.match(/src=\S+ stdin=\S+/) || ['-'])[0];
      console.log(`execFile-default: killed=${err ? err.killed : false} ms=${Date.now() - t0} ${src}`);
      resolve();
    });
  });
})();
