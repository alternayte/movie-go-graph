#!/usr/bin/env node
import http from 'node:http';
import { spawn } from 'node:child_process';
import { fileURLToPath } from 'node:url';
import path from 'node:path';

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..');

const server = http.createServer((req, res) => {
  req.resume();
  res.writeHead(200, { 'content-type': 'application/json' });
  res.end(JSON.stringify({ data: { launchLatest: { mission_name: 'Stub' } } }));
});

server.listen(0, '127.0.0.1', () => {
  const port = server.address().port;
  const child = spawn('./node_modules/.bin/next', ['build'], {
    cwd: path.join(root, 'ui'),
    stdio: 'inherit',
    env: {
      ...process.env,
      NEXT_PUBLIC_GRAPHQL_URL: `http://127.0.0.1:${port}/query`,
      NEXT_TELEMETRY_DISABLED: '1',
      BROWSERSLIST_IGNORE_OLD_DATA: '1',
    },
  });
  const finish = (code, signal) => {
    server.close();
    if (signal) process.kill(process.pid, signal);
    else process.exit(code ?? 1);
  };
  child.on('error', (err) => {
    console.error(err);
    finish(1);
  });
  child.on('exit', (code, signal) => finish(code, signal));
  process.on('SIGINT', () => child.kill('SIGINT'));
  process.on('SIGTERM', () => child.kill('SIGTERM'));
});
