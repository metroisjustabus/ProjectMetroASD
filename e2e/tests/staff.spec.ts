import { test, expect, request } from '@playwright/test';
import { BASE_URL, login, PASSENGER, STAFF } from './helpers';

test.describe('Staff Journey', () => {
  test('should validate a ticket and show the result', async ({ page }) => {
    // 1. Ir buscar o ID do bilhete à API
    const apiCtx = await request.newContext({ baseURL: BASE_URL, ignoreHTTPSErrors: true });
    const csrfRes = await apiCtx.get('/api/auth/csrf');
    const csrfData = await csrfRes.json();
    await apiCtx.post('/api/auth/login', {
      headers: { 'Origin': new URL(BASE_URL).origin, 'X-CSRF-Token': csrfData.csrf_token },
      data: { email: PASSENGER.email, password: PASSENGER.password }
    });
    const walletRes = await apiCtx.get('/api/ticketing/tickets/me');
    const tickets = await walletRes.json();
    
    // --- PRINT DO ID PARA DEBUG ---
    console.log("TICKET ID ENCONTRADO:", tickets[tickets.length - 1].id);
    console.log("TODOS OS BILHETES:", JSON.stringify(tickets, null, 2));
    
    const ticketId = tickets[tickets.length - 1].id;
    await apiCtx.dispose();

    // 2. Staff logs in (UI)
    await login(page, STAFF.email, STAFF.password);
    
    // 3. Esperar que a sessão carregue
    await expect(page.getByRole('button', { name: 'Account', exact: true })).toBeVisible();
    
    // 4. Fazer scroll até ao footer e clicar em "Validate tickets"
    await page.locator('footer').scrollIntoViewIfNeeded();
    await page.getByRole('link', { name: 'Validate tickets' }).click();
    
    // 5. Esperar pela página de validação
    await expect(page.getByRole('heading', { name: 'Validate tickets' })).toBeVisible({ timeout: 10000 });

    // 6. Preencher o formulário
    await expect(page.getByLabel('Line').locator('option')).not.toHaveCount(1);
    await page.getByLabel('Line').selectOption({ index: 1 });
    await expect(page.getByLabel('Trip')).toBeEnabled();
    await expect(page.getByLabel('Trip').locator('option')).not.toHaveCount(1);
    await page.getByLabel('Trip').selectOption({ index: 1 });
    await page.getByLabel('Trip instance ID').fill('T1');

    // 7. Submeter
    await page.getByRole('button', { name: 'Validate ticket' }).click();

    // 8. Verificar o resultado
    
    await expect.soft(page.getByRole('heading', { name: 'Trip occupancy' })).toBeVisible();
  });
});