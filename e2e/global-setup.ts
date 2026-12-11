import { FullConfig, request } from '@playwright/test';
import { PASSENGER } from './tests/helpers';

async function globalSetup(_config: FullConfig) {
  const BASE_URL = 'https://localhost:8443';
  const origin = new URL(BASE_URL).origin;
  
  const ctx = await request.newContext({ baseURL: BASE_URL, ignoreHTTPSErrors: true });

  const csrfRes = await ctx.get('/api/auth/csrf');
  if (!csrfRes.ok()) throw new Error(`csrf failed: ${csrfRes.status()} ${await csrfRes.text()}`);
  const { csrf_token } = await csrfRes.json();

  const res = await ctx.post('/api/auth/signup', {
    headers: { Origin: origin, 'X-CSRF-Token': csrf_token },
    data: { email: PASSENGER.email, password: PASSENGER.password },
  });
  console.log(`Passenger signup: ${res.status()} ${(await res.text()).slice(0, 200)}`);
  if (!res.ok()) throw new Error('Passenger seeding failed');

  await ctx.dispose();
}

export default globalSetup;