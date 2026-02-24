import type { Request, Response, NextFunction } from 'express';
import client from 'prom-client';

export const aeefAiContributionsTotal = new client.Counter({
  name: 'aeef_ai_contributions_total',
  help: 'Total AI-assisted code contributions',
  labelNames: ['tool', 'agent_role'] as const,
});

export const aeefQualityGateSeconds = new client.Histogram({
  name: 'aeef_quality_gate_seconds',
  help: 'Time spent in quality gate checks',
  labelNames: ['gate_name'] as const,
  buckets: [0.1, 0.5, 1, 3, 5, 10, 30, 60, 120],
});

export const aeefDeploymentsTotal = new client.Counter({
  name: 'aeef_deployments_total',
  help: 'Total deployments by environment and status',
  labelNames: ['environment', 'status'] as const,
});

client.collectDefaultMetrics();

export async function metricsHandler(_req: Request, res: Response) {
  res.setHeader('Content-Type', client.register.contentType);
  res.send(await client.register.metrics());
}

export function metricsMiddleware(req: Request, _res: Response, next: NextFunction) {
  if (req.header('x-aeef-agent-id')) {
    aeefAiContributionsTotal.inc({ tool: 'claude-code', agent_role: req.header('x-aeef-agent-role') ?? 'unknown' });
  }
  next();
}
