#!/usr/bin/env node
import fs from 'node:fs';
import path from 'node:path';
import process from 'node:process';
import { execSync } from 'node:child_process';

function arg(name, fallback) {
  const idx = process.argv.indexOf(name);
  if (idx >= 0) return process.argv[idx + 1];
  return fallback;
}

const outputDir = path.resolve(arg('--output', 'artifacts/provenance'));
const attest = process.argv.includes('--attest');
fs.mkdirSync(outputDir, { recursive: true });

const git = (cmd) => {
  try { return execSync(cmd, { encoding: 'utf8' }).trim(); } catch { return 'unknown'; }
};

const doc = {
  schemaVersion: '1.0.0',
  generatedAt: new Date().toISOString(),
  tool: 'claude-code',
  provider: 'anthropic',
  stack: 'typescript',
  git: {
    commit: git('git rev-parse HEAD'),
    branch: git('git rev-parse --abbrev-ref HEAD'),
    author: git('git log -1 --pretty=%an <%ae>')
  },
  ci: {
    workflow: process.env.GITHUB_WORKFLOW ?? null,
    runId: process.env.GITHUB_RUN_ID ?? null,
    sha: process.env.GITHUB_SHA ?? null
  },
  attestationRequested: attest
};

const file = path.join(outputDir, `provenance-${Date.now()}.json`);
fs.writeFileSync(file, JSON.stringify(doc, null, 2));
console.log(file);

if (attest) {
  try {
    execSync(`cosign attest --predicate ${file} --type https://aeef.ai/attestation`, { stdio: 'inherit' });
  } catch {
    console.warn('cosign attest failed or unavailable');
  }
}
