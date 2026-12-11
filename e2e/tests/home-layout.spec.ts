import { test, expect } from '@playwright/test';

// SH-05 / FR5: a deterministic opening timetable, independent of the current time
// and of changes to the seed, so all three initial departure rows exercise the layout.
test.beforeEach(async ({ page }) => {
  await page.clock.setFixedTime(new Date('2026-12-11T21:20:00Z'));
  const date = '2026-12-11';
  const stops = [
    { id: 'coimbra', name: 'Coimbra-B' },
    { id: 'lousa', name: 'Lousã - Estação' },
    { id: 'serpins', name: 'Serpins' },
  ];
  const lines = [{ id: 'l1', code: 'L1', name: 'Linha Azul', is_active: true }];
  const schedules = ['21:30', '22:00', '22:30', '23:00'].map((time, i) => ({
    id: `origin-${i}`,
    trip_instance_id: `trip-${i}`,
    line_code: 'L1',
    scheduled_departure: `${date}T${time}:00Z`,
  }));

  await page.route('**/api/**', async (route) => {
    const { pathname } = new URL(route.request().url());
    if (pathname === '/api/auth/session') {
      return route.fulfill({ json: { user_id: 'staff-layout-test', role: 'STAFF' } });
    }
    if (pathname === '/api/stops') return route.fulfill({ json: stops });
    if (pathname === '/api/lines') return route.fulfill({ json: lines });
    if (pathname === '/api/lines/l1/stops') {
      return route.fulfill({ json: stops.map((stop, i) => ({ ...stop, sequence_order: i + 1 })) });
    }
    if (pathname === '/api/stops/coimbra/schedules') {
      return route.fulfill({ json: {
        stop_id: 'coimbra', service_date: date, available_dates: [date], is_demo: false, schedules,
      } });
    }
    const tripMatch = pathname.match(/^\/api\/trips\/trip-(\d+)\/stop-schedules$/);
    if (tripMatch) {
      const departure = schedules[Number(tripMatch[1])];
      const arrival = new Date(Date.parse(departure.scheduled_departure) + 68 * 60_000).toISOString();
      return route.fulfill({ json: {
        trip_instance_id: departure.trip_instance_id,
        status: 'ON_TIME',
        stops: [
          { id: departure.id, stop_id: 'coimbra', status: 'SERVED', scheduled_departure: departure.scheduled_departure },
          { id: 'arrival', stop_id: 'lousa', status: 'SERVED', scheduled_arrival: arrival },
          { id: 'terminal', stop_id: 'serpins', status: 'SERVED' },
        ],
      } });
    }
    if (pathname.includes('/api/occupancy/')) {
      return route.fulfill({ json: {
        trip_instance_id: pathname.split('/').pop(), current_occupancy: 8, max_capacity: 80, status: 'LOW',
      } });
    }
    if (pathname === '/api/trips' || pathname.endsWith('/ticket-types')) return route.fulfill({ json: [] });
    return route.continue();
  });
});

for (const viewport of [{ width: 1909, height: 953 }, { width: 1440, height: 900 }, { width: 1366, height: 768 }]) {
  test(`home shows the bus and three departures without scrolling at ${viewport.width} × ${viewport.height}`, async ({ page }) => {
    await page.setViewportSize(viewport);
    await page.emulateMedia({ reducedMotion: 'reduce' });
    await page.goto('/');
    const departures = page.getByRole('list', { name: 'Direct departures' });
    await expect(departures.getByText('Capacity: Low Occupancy')).toHaveCount(3);
    await expect(page.getByRole('button', { name: 'Account' })).toBeVisible();
    await page.evaluate(() => document.fonts.ready);
    await expect(departures).toBeInViewport({ ratio: 1 });
    await expect(page.locator('.hero .scene')).toBeInViewport({ ratio: 1 });
    await expect(page.locator('.hero .hero-bus')).toBeInViewport({ ratio: 1 });
    expect(await page.evaluate(() => window.scrollY)).toBe(0);
    // The line status ribbon begins after the first viewport, even with a taller staff header.
    const ribbon = await page.getByRole('region', { name: 'Line status today' }).boundingBox();
    expect(ribbon!.y).toBeGreaterThanOrEqual(viewport.height - 1);

    // Results can still expand naturally; no fixed card height or hidden departures.
    await page.getByRole('button', { name: 'Show more (1 left)' }).click();
    await expect(departures.getByRole('listitem')).toHaveCount(4);
    await expect(departures.getByText('Capacity: Low Occupancy')).toHaveCount(4);
  });
}

test('home starts the bus animation inside the scene and keeps the mobile stacking', async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 844 });
  await page.emulateMedia({ reducedMotion: 'no-preference' });
  await page.goto('/');
  await expect(page.getByRole('list', { name: 'Direct departures' }).getByRole('listitem')).toHaveCount(3);
  await expect(page.locator('.hero .hero-bus')).toHaveCSS('animation-delay', '-6s');
  const planner = await page.locator('.hero .plan').boundingBox();
  const scene = await page.locator('.hero .scene').boundingBox();
  expect(scene!.y).toBeGreaterThanOrEqual(planner!.y + planner!.height);
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(390);
});

test('the public home also keeps the status ribbon below the first screen', async ({ page }) => {
  const viewport = { width: 1909, height: 953 };
  await page.setViewportSize(viewport);
  await page.emulateMedia({ reducedMotion: 'reduce' });
  await page.route('**/api/auth/session', route => route.fulfill({ status: 401, json: {} }));
  await page.goto('/');
  await expect(page.getByRole('list', { name: 'Direct departures' }).getByRole('listitem')).toHaveCount(3);
  await expect(page.getByRole('button', { name: 'Sign in' }).first()).toBeVisible();
  await page.evaluate(() => document.fonts.ready);
  await expect(page.locator('.hero .hero-bus')).toBeInViewport({ ratio: 1 });
  const ribbon = await page.getByRole('region', { name: 'Line status today' }).boundingBox();
  expect(ribbon!.y).toBeGreaterThanOrEqual(viewport.height - 1);
});

test('the staff network text-only tabs have symmetric padding', async ({ page }) => {
  await page.route('**/api/staff/network/**', route => route.fulfill({ json: [] }));
  await page.goto('/#/staff/network');
  const tabs = page.getByRole('tablist', { name: 'Network administration' }).getByRole('tab');
  await expect(tabs).toHaveCount(5);
  for (const tab of await tabs.all()) {
    await expect(tab).toHaveCSS('justify-content', 'center');
    const [left, right] = await tab.evaluate(el => {
      const styles = getComputedStyle(el);
      return [styles.paddingLeft, styles.paddingRight];
    });
    expect(left).toBe(right);
  }
});
