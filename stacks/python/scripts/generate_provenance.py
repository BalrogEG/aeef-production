#!/usr/bin/env python3
import argparse
import json
import os
import subprocess
from datetime import datetime, timezone
from pathlib import Path


def git(cmd: list[str]) -> str:
    try:
        return subprocess.check_output(cmd, text=True).strip()
    except Exception:
        return 'unknown'


def main() -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument('--output', default='artifacts/provenance')
    parser.add_argument('--attest', action='store_true')
    args = parser.parse_args()

    out_dir = Path(args.output)
    out_dir.mkdir(parents=True, exist_ok=True)
    payload = {
        'schemaVersion': '1.0.0',
        'generatedAt': datetime.now(timezone.utc).isoformat(),
        'tool': 'claude-code',
        'provider': 'anthropic',
        'stack': 'python',
        'git': {
            'commit': git(['git', 'rev-parse', 'HEAD']),
            'branch': git(['git', 'rev-parse', '--abbrev-ref', 'HEAD']),
            'author': git(['git', 'log', '-1', '--pretty=%an <%ae>']),
        },
        'ci': {
            'workflow': os.getenv('GITHUB_WORKFLOW'),
            'runId': os.getenv('GITHUB_RUN_ID'),
            'sha': os.getenv('GITHUB_SHA'),
        },
        'attestationRequested': args.attest,
    }
    out_file = out_dir / f'provenance-{int(datetime.now().timestamp())}.json'
    out_file.write_text(json.dumps(payload, indent=2), encoding='utf-8')
    print(out_file)

    if args.attest:
        try:
          subprocess.run(['cosign', 'attest', '--predicate', str(out_file), '--type', 'https://aeef.ai/attestation'], check=True)
        except Exception:
          print('cosign attest failed or unavailable', flush=True)
    return 0


if __name__ == '__main__':
    raise SystemExit(main())
