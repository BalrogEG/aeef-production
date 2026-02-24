#!/usr/bin/env node
import fs from 'node:fs';
import path from 'node:path';
import process from 'node:process';

function parseArgs(argv) {
  const args = {};
  for (let i = 2; i < argv.length; i += 1) {
    const key = argv[i];
    const val = argv[i + 1];
    if (key.startsWith('--')) {
      args[key.slice(2)] = val;
      i += 1;
    }
  }
  return args;
}

function readStructured(file) {
  const text = fs.readFileSync(file, 'utf8');
  if (file.endsWith('.json')) return JSON.parse(text);
  return text.trim().split(/\r?\n/).map((line) => line.trim()).filter(Boolean);
}

function stable(obj) {
  return JSON.stringify(obj, Object.keys(obj).sort(), 2);
}

function emitPushgateway(category, drift) {
  const url = process.env.PUSHGATEWAY_URL;
  if (!url) return;
  const body = `# TYPE aeef_drift_detected gauge\naeef_drift_detected{category="${category}"} ${drift ? 1 : 0}\n`;
  fetch(`${url.replace(/\/$/, '')}/metrics/job/aeef_drift`, {
    method: 'POST',
    body,
    headers: { 'Content-Type': 'text/plain' }
  }).catch(() => {});
}

const args = parseArgs(process.argv);
const category = args.category ?? 'unknown';
const baselineFile = args.baseline;
const currentFile = args.current;
if (!baselineFile || !currentFile) {
  console.error('usage: drift-detect.mjs --category <name> --baseline <file> --current <file>');
  process.exit(2);
}

const baseline = readStructured(path.resolve(baselineFile));
const current = readStructured(path.resolve(currentFile));
const drift = stable(baseline) !== stable(current);
const report = {
  category,
  baseline: baselineFile,
  current: currentFile,
  drift,
  checkedAt: new Date().toISOString()
};
console.log(JSON.stringify(report, null, 2));
emitPushgateway(category, drift);
setTimeout(() => process.exit(drift ? 1 : 0), 10);
