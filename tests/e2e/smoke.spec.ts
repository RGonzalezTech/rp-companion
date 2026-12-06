import { test, expect } from '@playwright/test';

test('renders health check button', async ({ page }) => {
  await page.goto('/');
  const btn = page.locator('[data-testid="check-btn"]');
  await expect(btn).toBeVisible();
  await expect(btn).toHaveText('Check Health');
});

test('unknown route returns 404', async ({ page }) => {
  const response = await page.goto('/nonexistent-route');
  // Wails v3 server mode returns 404 for unknown routes.
  // SPA fallback (serving index.html) is documented but not active
  // in the current server-mode asset handler.
  expect(response?.status()).toBe(404);
});

test('server returns proper content-type', async ({ request }) => {
  const response = await request.get('/');
  const contentType = response.headers()['content-type'] ?? '';
  expect(contentType).toContain('text/html');
});
