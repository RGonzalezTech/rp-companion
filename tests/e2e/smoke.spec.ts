import { test, expect } from '@playwright/test';

test('renders RP Companion title', async ({ page }) => {
  await page.goto('/');
  await expect(page.locator('.title')).toHaveText('RP Companion');
});

test('renders subtitle', async ({ page }) => {
  await page.goto('/');
  await expect(page.locator('.subtitle')).toHaveText('Your WoW roleplay companion');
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
