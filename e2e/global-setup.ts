import { randomUUID } from 'node:crypto';
import { FullConfig, request } from '@playwright/test';
import { BASE_URL } from './tests/helpers';

// E2E-04: a new passenger for every run, so runs never share tickets. The variables set here
// reach the test workers. Staff comes from E2E_STAFF_* (no credentials in the repository).
async function globalSetup(_config: FullConfig) {
  const id = randomUUID().slice(0, 8);
  process.env.E2E_PASSENGER_EMAIL = `e2e-${id}@example.test`;
  process.env.E2E_PASSENGER_PASSWORD = `e2e-passenger-${randomUUID()}`;

  const ctx = await request.newContext({ baseURL: BASE_URL, ignoreHTTPSErrors: true });
  const csrfRes = await ctx.get('/api/auth/csrf');
  if (!csrfRes.ok()) throw new Error(`csrf failed: ${csrfRes.status()} ${await csrfRes.text()}`);
  const { csrf_token } = await csrfRes.json();

  const res = await ctx.post('/api/auth/signup', {
    headers: { Origin: new URL(BASE_URL).origin, 'X-CSRF-Token': csrf_token },
    data: { email: process.env.E2E_PASSENGER_EMAIL, password: process.env.E2E_PASSENGER_PASSWORD },
  });
  if (!res.ok()) throw new Error(`Passenger signup failed: ${res.status()}`);
  await ctx.dispose();
}

export default globalSetup;
