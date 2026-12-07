#!/usr/bin/env node
'use strict';

const { spawnSync } = require('node:child_process');
const { constants } = require('node:os');
const { join } = require('node:path');

const { platform, arch } = process;
const name = platform === 'win32' ? 'heredoc-replace.exe' : 'heredoc-replace';
const executable = join(__dirname, '..', 'vendor', `${platform}-${arch}`, name);
const result = spawnSync(executable, process.argv.slice(2), { stdio: 'inherit' });

if (result.error) {
  console.error(`heredoc-replace: ${result.error.message}`);
  process.exitCode = 22;
} else if (result.signal) {
  process.exitCode = 128 + constants.signals[result.signal];
  if (platform !== 'win32') {
    process.kill(process.pid, result.signal);
  }
} else {
  process.exitCode = result.status;
}
