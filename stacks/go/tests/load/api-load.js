// AEEF Production Tier – k6 Load Test
//
// Validates production performance SLOs under sustained load.
// Targets: p95 < 200ms, error rate < 1%.
//
// Run:  k6 run tests/load/api-load.js
// With env: k6 run -e BASE_URL=http://localhost:8080 tests/load/api-load.js

import http from "k6/http";
import { check, sleep } from "k6";
import { Rate, Trend } from "k6/metrics";

// ── Custom metrics ───────────────────────────────────────────────────
const errorRate = new Rate("aeef_errors");
const healthLatency = new Trend("aeef_health_latency", true);
const apiLatency = new Trend("aeef_api_latency", true);

// ── Test configuration ───────────────────────────────────────────────
export const options = {
  stages: [
    { duration: "10s", target: 50 },   // Ramp up
    { duration: "40s", target: 100 },   // Sustained load at 100 VUs
    { duration: "10s", target: 0 },     // Ramp down
  ],
  thresholds: {
    http_req_duration: ["p(95)<200"],   // p95 < 200ms
    aeef_errors: ["rate<0.01"],         // Error rate < 1%
    aeef_health_latency: ["p(99)<100"], // Health check p99 < 100ms
    aeef_api_latency: ["p(95)<200"],    // API p95 < 200ms
  },
};

const BASE_URL = __ENV.BASE_URL || "http://localhost:8080";

// ── Test scenarios ───────────────────────────────────────────────────
export default function () {
  // Scenario 1: Health check endpoint
  const healthRes = http.get(`${BASE_URL}/healthz`);
  healthLatency.add(healthRes.timings.duration);

  check(healthRes, {
    "health: status is 200": (r) => r.status === 200,
    "health: response has database field": (r) => {
      try {
        const body = JSON.parse(r.body);
        return body.database !== undefined;
      } catch {
        return false;
      }
    },
    "health: all checks ok": (r) => {
      try {
        const body = JSON.parse(r.body);
        return body.database === "ok" && body.aeef === "ok";
      } catch {
        return false;
      }
    },
  }) || errorRate.add(1);

  sleep(0.1);

  // Scenario 2: API list endpoint
  const listRes = http.get(`${BASE_URL}/api/v1/items`, {
    headers: {
      "Content-Type": "application/json",
      "X-AEEF-Agent-ID": "k6-load-test",
    },
  });
  apiLatency.add(listRes.timings.duration);

  check(listRes, {
    "list: status is 200": (r) => r.status === 200,
    "list: response is JSON": (r) => {
      try {
        JSON.parse(r.body);
        return true;
      } catch {
        return false;
      }
    },
  }) || errorRate.add(1);

  sleep(0.1);

  // Scenario 3: API create endpoint
  const createPayload = JSON.stringify({
    name: `load-test-item-${__VU}-${__ITER}`,
    value: `generated-by-k6-vu-${__VU}`,
  });

  const createRes = http.post(`${BASE_URL}/api/v1/items`, createPayload, {
    headers: {
      "Content-Type": "application/json",
      "X-AEEF-Agent-ID": "k6-load-test",
    },
  });
  apiLatency.add(createRes.timings.duration);

  check(createRes, {
    "create: status is 201 or 200": (r) =>
      r.status === 201 || r.status === 200,
    "create: response is JSON": (r) => {
      try {
        JSON.parse(r.body);
        return true;
      } catch {
        return false;
      }
    },
  }) || errorRate.add(1);

  sleep(0.3);
}

// ── Summary report ───────────────────────────────────────────────────
export function handleSummary(data) {
  const passed = data.root_group.checks.reduce(
    (acc, c) => acc + c.passes,
    0
  );
  const failed = data.root_group.checks.reduce(
    (acc, c) => acc + c.fails,
    0
  );

  console.log("=== AEEF Load Test Summary ===");
  console.log(`Total checks: ${passed + failed}`);
  console.log(`Passed: ${passed}`);
  console.log(`Failed: ${failed}`);
  console.log("==============================");

  return {
    stdout: JSON.stringify(data, null, 2),
  };
}
