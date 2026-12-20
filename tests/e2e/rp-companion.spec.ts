import { test, expect, type Page } from "@playwright/test";

test.describe("RP Companion — E2E smoke suite", () => {
  test("app launches and shows RP Translator in the titlebar", async ({ page }) => {
    await page.goto("/");
    await expect(page.locator(".wow-titlebar .font-display")).toHaveText("RP Translator");
    await expect(page.locator(".status-bar")).toBeVisible();
  });

  test("settings gear button is visible", async ({ page }) => {
    await page.goto("/");

    // Gear button should be visible
    const gearBtn = page.locator('button[aria-label="Open settings"]');
    await expect(gearBtn).toBeVisible();

    // In server mode, clicking it opens a separate OS window
    // which returns a graceful error — gear button stays visible.
    // We verify clicking doesn't crash the app.
    await gearBtn.click();
    await page.waitForTimeout(500);
    await expect(gearBtn).toBeVisible();
  });

  test("character select area renders", async ({ page }) => {
    await page.goto("/");

    // Character bar should be visible with the select component
    const charBar = page.locator(".character-bar");
    await expect(charBar).toBeVisible();
    await expect(charBar.locator(".character-select")).toBeVisible();
    await expect(charBar.locator(".character-bar-content")).toBeVisible();
  });

  test("translate panel renders with disabled button when no character selected", async ({
    page,
  }) => {
    await page.goto("/");

    const translatePanel = page.locator(".translate-panel");
    await expect(translatePanel).toBeVisible();

    // Section label
    await expect(translatePanel.locator(".section-label")).toContainText("Chat Intent");

    // Textarea should be present
    const textarea = translatePanel.locator("textarea");
    await expect(textarea).toBeVisible();

    // Translate button (gold button) should be disabled with no character and empty input
    const translateBtn = translatePanel.locator("button.btn-gold");
    await expect(translateBtn).toBeDisabled();

    // Type some text — button stays disabled (no character selected)
    await textarea.fill("Hello there");
    await expect(translateBtn).toBeDisabled();
  });

  test("history list renders and shows empty state", async ({ page }) => {
    await page.goto("/");

    // History is always visible now (not a toggle)
    const historyList = page.locator(".history-list");
    await expect(historyList).toBeVisible();

    // Section label
    await expect(historyList.locator(".section-label")).toContainText("Chat Log History");

    // Should show "No history yet" empty state
    await expect(historyList.locator(".empty-state")).toContainText("No history yet");

    // Clear button should be present but disabled (no entries)
    const clearBtn = historyList.locator("button.clear-history-btn");
    await expect(clearBtn).toBeVisible();
    await expect(clearBtn).toBeDisabled();
  });

  test("quick phrases hidden when no character selected", async ({ page }) => {
    await page.goto("/");

    // Quick phrases component returns null when no character is selected,
    // so the .quick-phrases element should not be in the DOM at all.
    await expect(page.locator(".quick-phrases")).toHaveCount(0);
  });
});

test.describe("Overlay mode setting", () => {
  // Click Save and wait until the backend has answered (the saved status
  // shows), so a following reload reads the persisted value.
  async function save(page: Page) {
    await page.getByRole("button", { name: "Save", exact: true }).click();
    await expect(page.getByText("Settings saved", { exact: true })).toBeVisible();
  }

  // Leave the server clean whether or not the test passed.
  test.afterEach(async ({ page }) => {
    await page.goto("/?window=settings");
    await page.getByLabel("Overlay mode").setChecked(false);
    await save(page);
    await page.reload();
    await expect(page.getByLabel("Overlay mode")).not.toBeChecked();
  });

  test("overlay mode toggle shows up and saves in server mode", async ({ page }) => {
    await page.goto("/?window=settings");

    const checkbox = page.getByLabel("Overlay mode");
    await expect(checkbox).toBeVisible();
    await expect(checkbox).not.toBeChecked();
    await expect(
      page.getByText("Only works when WoW runs windowed or borderless, not exclusive fullscreen."),
    ).toBeVisible();

    await checkbox.check();
    await save(page);
    await page.reload();
    await expect(page.getByLabel("Overlay mode")).toBeChecked();
  });
});
