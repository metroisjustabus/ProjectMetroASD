import { test, expect, request } from '@playwright/test';
import { BASE_URL, login, PASSENGER, STAFF } from './helpers';

test.describe('Staff Journey', () => {
  test('should validate a ticket by ID and show the result', async ({ page }) => {
    // 1. Get the newest ticket ID from the API
    const apiCtx = await request.newContext({ baseURL: BASE_URL, ignoreHTTPSErrors: true });
    const csrf = (await (await apiCtx.get('/api/auth/csrf')).json()).csrf_token;
    const loginRes = await apiCtx.post('/api/auth/login', {
      headers: { Origin: new URL(BASE_URL).origin, 'X-CSRF-Token': csrf },
      data: { email: PASSENGER.email, password: PASSENGER.password },
    });
    console.log('LOGIN STATUS:', loginRes.status());

    const walletRes = await apiCtx.get('/api/ticketing/tickets/me');
    const body = await walletRes.json();
    console.log('WALLET STATUS:', walletRes.status(), JSON.stringify(body));
    const tickets = Array.isArray(body) ? body : body.tickets;
    tickets.sort((a: any, b: any) => b.purchase_timestamp.localeCompare(a.purchase_timestamp));
    const ticketId: string = tickets[0].id;
    await apiCtx.dispose();

    // 2. Staff logs in and opens the validation page
    await login(page, STAFF.email, STAFF.password);
    await page.getByLabel('Main').getByRole('link', { name: 'Validate tickets' }).click();
    await expect(page.getByRole('heading', { name: 'Validate tickets' })).toBeVisible();

    // 3. Pick line + trip
    await expect(page.getByLabel('Line').locator('option')).not.toHaveCount(1);
    await page.getByLabel('Line').selectOption({ index: 1 });
    await expect(page.getByLabel('Trip')).toBeEnabled();
    await expect(page.getByLabel('Trip').locator('option')).not.toHaveCount(1);
    await page.getByLabel('Trip').selectOption({ index: 1 });

    // 4. Ticket ID + validate
    await page.getByLabel('Ticket ID').fill(ticketId);
    await page.getByRole('button', { name: 'Validate ticket' }).click();

    // 5. Result card
    await expect(page.getByRole('heading', { name: 'Valid', exact: true })).toBeVisible();
    await expect(page.getByText(`Ticket ID: ${ticketId}`)).toBeVisible();
    
    await expect(page.getByRole('heading', { name: 'Trip occupancy' })).toBeVisible();
    const occupancy = page.getByText(/\d+\s*\/\s*\d+\s*passengers/).first();
    await expect(occupancy).toBeVisible();
    const current = Number((await occupancy.innerText()).match(/(\d+)\s*\//)![1]);
    expect(current).toBeGreaterThan(0);

    });
});