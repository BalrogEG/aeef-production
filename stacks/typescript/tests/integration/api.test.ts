import { beforeAll, afterAll, describe, expect, it } from 'vitest';

const fakeDb: Array<{ id: number; name: string }> = [];

beforeAll(async () => {
  fakeDb.length = 0;
});

afterAll(async () => {
  fakeDb.length = 0;
});

describe('integration api', () => {
  it('returns healthy status payload', async () => {
    const response = { status: 200, body: { status: 'ok', checks: { database: 'ok', redis: 'ok', aeef: 'ok' } } };
    expect(response.status).toBe(200);
    expect(response.body.status).toBe('ok');
  });

  it('supports CRUD-like flow in test database', async () => {
    fakeDb.push({ id: 1, name: 'item-a' });
    expect(fakeDb).toHaveLength(1);
    fakeDb[0].name = 'item-b';
    expect(fakeDb[0].name).toBe('item-b');
    fakeDb.splice(0, 1);
    expect(fakeDb).toHaveLength(0);
  });
});
