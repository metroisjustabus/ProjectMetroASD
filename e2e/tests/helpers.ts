import { Page, expect } from '@playwright/test';

// One origin for the browser, the API calls and global setup. The Core only accepts requests
// whose Origin matches AUTH_WEB_ORIGIN (spec 017), so this must be the HTTPS entry point.
export const BASE_URL = process.env.E2E_BASE_URL ?? 'https://localhost:8443';

function required(name: string): string {
  const value = process.env[name];
  if (!value) {
    throw new Error(`Missing environment variable ${name}. See e2e/README.md.`);
  }
  return value;
}

// Read lazily: global-setup creates the passenger and sets these variables (E2E-04).
export const staff = () => ({
  email: required('E2E_STAFF_EMAIL'),
  password: required('E2E_STAFF_PASSWORD'),
});

export const passenger = () => ({
  email: required('E2E_PASSENGER_EMAIL'),
  password: required('E2E_PASSENGER_PASSWORD'),
});

export async function login(page: Page, email: string, password: string) {
  await page.goto('/');
  await page.getByRole('button', { name: 'Sign in' }).first().click();
  await page.getByLabel('Email address').fill(email);
  await page.getByLabel('Password', { exact: true }).fill(password);
  const form = page.locator('form').filter({ has: page.getByLabel('Email address') });
  await form.getByRole('button', { name: 'Sign in' }).click();

  try {
    await expect(page.getByRole('button', { name: 'Account', exact: true })).toBeVisible({ timeout: 8000 });
  } catch {
    const alert = await page.getByRole('alert').allInnerTexts().catch(() => []);
    throw new Error(`Login failed for ${email}. URL: ${page.url()}. Alerts: ${JSON.stringify(alert)}`);
  }
}
