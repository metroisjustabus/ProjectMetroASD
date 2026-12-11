import { test, expect, request } from '@playwright/test';
import { BASE_URL, login, passenger, staff } from './helpers';

// E2E-03 (FR13, FR15, FR16): Staff validates the ticket bought in passenger.spec.ts and the
// trip occupancy goes up by one. Run the whole suite: this test needs that ticket.
test.describe('Staff Journey', () => {
  test('should validate a ticket by ID and show the result', async ({ page }) => {
    // 1. The passenger's active ticket, read from the API
    const api = await request.newContext({ baseURL: BASE_URL, ignoreHTTPSErrors: true });
    const csrf = (await (await api.get('/api/auth/csrf')).json()).csrf_token;
    const loginRes = await api.post('/api/auth/login', {
      headers: { Origin: new URL(BASE_URL).origin, 'X-CSRF-Token': csrf },
      data: passenger(),
    });
    expect(loginRes.status(), 'passenger API login').toBe(200);

    const walletRes = await api.get('/api/ticketing/tickets/me');
    expect(walletRes.status(), 'wallet').toBe(200);
    const body = await walletRes.json();
<<<<<<< HEAD
    console.log('WALLET STATUS:', walletRes.status());
    const tickets = Array.isArray(body) ? body : body.tickets;
    tickets.sort((a: any, b: any) => b.purchase_timestamp.localeCompare(a.purchase_timestamp));
    const ticketId: string = tickets[0].id;
    await apiCtx.dispose();
=======
    const tickets: any[] = Array.isArray(body) ? body : body.tickets;
    const active = tickets
      .filter((t) => t.status === 'ACTIVE' && t.remaining_journeys !== 0)
      .sort((a, b) => b.purchase_timestamp.localeCompare(a.purchase_timestamp));
    expect(active.length, 'an active ticket from passenger.spec.ts').toBeGreaterThan(0);
    const ticketId: string = active[0].id;
>>>>>>> f352be5d0d982f4f912fde9d5701df78cb236a8f

    // 2. Staff logs in and opens the validation page
    const { email, password } = staff();
    await login(page, email, password);
    await page.getByLabel('Main').getByRole('link', { name: 'Validate tickets' }).click();
    await expect(page.getByRole('heading', { name: 'Validate tickets' })).toBeVisible();

    // 3. Pick line + trip, and read the trip's occupancy before validating
    await expect(page.getByLabel('Line').locator('option')).not.toHaveCount(1);
    await page.getByLabel('Line').selectOption({ index: 1 });
    await expect(page.getByLabel('Trip')).toBeEnabled();
    await expect(page.getByLabel('Trip').locator('option')).not.toHaveCount(1);
    await page.getByLabel('Trip').selectOption({ index: 1 });
    const tripId = await page.getByLabel('Trip').inputValue();
    const before = await api.get(`/ticketing/api/occupancy/${tripId}`);
    expect(before.status(), 'occupancy before').toBe(200);
    const occupancyBefore: number = (await before.json()).current_occupancy;
    await api.dispose();

    // 4. Ticket ID + validate
    await page.getByLabel('Ticket ID').fill(ticketId);
    await page.getByRole('button', { name: 'Validate ticket' }).click();

    // 5. Result card and occupancy + 1
    await expect(page.getByRole('heading', { name: 'Valid', exact: true })).toBeVisible();
    await expect(page.getByText(`Ticket ID: ${ticketId}`)).toBeVisible();
    await expect(page.getByRole('heading', { name: 'Trip occupancy' })).toBeVisible();
    const occupancy = page.getByText(/\d+\s*\/\s*\d+\s*passengers/).first();
    await expect(occupancy).toBeVisible();
    const current = Number((await occupancy.innerText()).match(/(\d+)\s*\//)![1]);
    expect(current).toBe(occupancyBefore + 1);
  });
});
