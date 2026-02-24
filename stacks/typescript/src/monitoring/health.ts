import type { Request, Response } from 'express';

export type HealthDeps = {
  checkDatabase?: () => Promise<boolean>;
  checkRedis?: () => Promise<boolean>;
  checkAEEF?: () => Promise<boolean>;
};

export function createHealthHandler(deps: HealthDeps = {}) {
  return async function healthHandler(_req: Request, res: Response) {
    const checks = {
      database: (await deps.checkDatabase?.()) ?? true,
      redis: (await deps.checkRedis?.()) ?? true,
      aeef: (await deps.checkAEEF?.()) ?? true,
    };

    const body = {
      status: Object.values(checks).every(Boolean) ? 'ok' : 'degraded',
      checks: Object.fromEntries(Object.entries(checks).map(([k, v]) => [k, v ? 'ok' : 'degraded'])),
      timestamp: new Date().toISOString(),
    };

    res.status(body.status === 'ok' ? 200 : 503).json(body);
  };
}
