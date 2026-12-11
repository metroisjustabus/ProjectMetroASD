import { Page, expect } from '@playwright/test';

export const BASE_URL = 'https://localhost:8443';

export const PASSENGER = { email: 'passenger@e2e.test', password: 'E2e-Passenger-Pass-1' };
export const STAFF = {
  email: process.env.AUTH_STAFF_EMAIL || 'staff@local.test',
  password: process.env.AUTH_STAFF_PASSWORD || 'ChangeMe-Staff-1',
};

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