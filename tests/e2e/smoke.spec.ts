import { test, expect } from '@playwright/test';

test('renders RP Translator title in titlebar', async ({ page }) => {
  await page.goto('/');
  await expect(page.locator('.wow-titlebar .font-display')).toHaveText('RP Translator');
});

test('renders status bar', async ({ page }) => {
  await page.goto('/');
  await expect(page.locator('.status-bar')).toBeVisible();
  await expect(page.locator('.status-bar')).toContainText('OpenRouter');
});

test('unknown route returns 404', async ({ page }) => {
  const response = await page.goto('/nonexistent-route');
  expect(response?.status()).toBe(404);
});

test('server returns proper content-type', async ({ request }) => {
  const response = await request.get('/');
  const contentType = response.headers()['content-type'] ?? '';
  expect(contentType).toContain('text/html');
});
