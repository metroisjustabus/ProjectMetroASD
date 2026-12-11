import { test, expect } from '@playwright/test';
import { login, PASSENGER } from './helpers';

test.describe('Passenger Journey', () => {
  test('should consult network, log in, buy a ticket, and see it in the wallet', async ({ page }) => {
    // 1. Consult the network
    await page.goto('/');
    await page.getByRole('button', { name: 'Network', exact: true }).click();
    await page.getByRole('searchbox', { name: 'Find a stop' }).fill('Aeminium');
    await page.getByRole('button', { name: 'Aeminium' }).click();
    await expect(page.getByRole('table', { name: 'Scheduled services' })).toBeVisible();

    // 2. Log in
    await login(page, PASSENGER.email, PASSENGER.password);

    // 3. Buy a ticket
    await page.locator('.acct').getByRole('button', { name: 'Buy ticket' }).click();
    await expect(page.getByRole('heading', { name: 'Tickets', exact: true })).toBeVisible();
    await page.locator('li.card').getByRole('button', { name: 'Buy ticket' }).first().click();
    await expect(page.getByText('Ticket purchased:')).toBeVisible();

    // 4. Wallet
    await page.getByRole('button', { name: 'View in wallet' }).click();
    await expect(page.getByRole('heading', { name: 'My wallet' })).toBeVisible();
    
    // Ensure there is at least one ticket visible
    await expect(page.locator('li.card').first()).toBeVisible();
  });
});