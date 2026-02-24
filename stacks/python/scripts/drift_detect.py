#!/usr/bin/env python3
import argparse
import json
import os
import sys
from datetime import datetime, timezone
from urllib import request

try:
    import yaml  # type: ignore
except Exception:  # pragma: no cover
    yaml = None


def load_file(path: str):
    text = open(path, 'r', encoding='utf-8').read()
    if path.endswith('.json'):
        return json.loads(text)
    if yaml:
        return yaml.safe_load(text)
    return [line.strip() for line in text.splitlines() if line.strip()]


def push_metric(category: str, drift: bool) -> None:
    url = os.getenv('PUSHGATEWAY_URL')
    if not url:
        return
    data = f'# TYPE aeef_drift_detected gauge\naeef_drift_detected{{category="{category}"}} {1 if drift else 0}\n'.encode()
    try:
        req = request.Request(url.rstrip('/') + '/metrics/job/aeef_drift', data=data, method='POST')
        request.urlopen(req, timeout=3).read()
    except Exception:
        pass


def main() -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument('--category', required=True)
    parser.add_argument('--baseline', required=True)
    parser.add_argument('--current', required=True)
    args = parser.parse_args()

    baseline = load_file(args.baseline)
    current = load_file(args.current)
    drift = baseline != current
    report = {
        'category': args.category,
        'baseline': args.baseline,
        'current': args.current,
        'drift': drift,
        'checkedAt': datetime.now(timezone.utc).isoformat(),
    }
    print(json.dumps(report, indent=2))
    push_metric(args.category, drift)
    return 1 if drift else 0


if __name__ == '__main__':
    raise SystemExit(main())
