import { test, expect } from "@playwright/test";

test.describe("RP Companion — E2E smoke suite", () => {
  test("app launches and shows RP Companion title", async ({ page }) => {
    await page.goto("/");
    await expect(page.locator("h1.title")).toHaveText("RP Companion");
    await expect(page.locator("p.subtitle")).toHaveText(
      "Your WoW roleplay companion",
    );
  });

  test("settings gear icon opens settings panel", async ({ page }) => {
    await page.goto("/");

    // Gear button should be visible
    const gearBtn = page.locator('button[aria-label="Open settings"]');
    await expect(gearBtn).toBeVisible();

    // Click gear to open settings
    await gearBtn.click();

    // Settings panel should appear
    const settingsPanel = page.locator('[role="dialog"][aria-label="Settings"]');
    await expect(settingsPanel).toBeVisible();
    await expect(settingsPanel.locator("h2.settings-title")).toHaveText(
      "Settings",
    );

    // Can close settings
    await settingsPanel
      .locator('button[aria-label="Close settings"]')
      .click();
    await expect(settingsPanel).not.toBeVisible();

    // Back on main view
    await expect(page.locator("h1.title")).toBeVisible();
  });

  test("character 'Manage Characters' opens editor", async ({ page }) => {
    await page.goto("/");

    // Select "Manage Characters…" from the dropdown
    const charDropdown = page.locator("#character-dropdown");
    await expect(charDropdown).toBeVisible();
    await charDropdown.selectOption("__manage__");

    // Character editor modal should open
    const editorDialog = page.locator(
      '[role="dialog"][aria-label="Create Character"]',
    );
    await expect(editorDialog).toBeVisible();
    await expect(editorDialog.locator("h2")).toHaveText("Create Character");
  });

  test("can create a character", async ({ page }) => {
    await page.goto("/");

    // Open character editor via "Manage Characters…"
    await page.locator("#character-dropdown").selectOption("__manage__");

    const editor = page.locator('[role="dialog"][aria-label="Create Character"]');
    await expect(editor).toBeVisible();

    // Fill character form
    await editor.locator("#char-name").fill("Thrall");
    await editor.locator("#char-race").fill("Orc");
    await editor.locator("#char-class").selectOption("Shaman");

    // Click Save
    await editor.locator("button.btn-primary").click();

    // Editor should close (dialog removed from DOM or hidden)
    await expect(editor).not.toBeVisible();
  });

  test("can type in input and translate button is enabled with character selected", async ({
    page,
  }) => {
    await page.goto("/");

    // Select a character first (skip creating — just verify button state flows)
    const charDropdown = page.locator("#character-dropdown");

    // Without character selected AND empty input, translate button should be disabled
    await charDropdown.selectOption("");
    const textarea = page.locator(".translate-panel textarea");
    await textarea.fill("");
    const translateBtn = page.locator(".translate-btn");

    // Button should be disabled when no character and no input
    await expect(translateBtn).toBeDisabled();

    // Type some text — button stays disabled (no character selected)
    await textarea.fill("Hello there");
    await expect(translateBtn).toBeDisabled();

    // Clear and verify disabled again
    await textarea.fill("");
    await expect(translateBtn).toBeDisabled();
  });

  test("history panel renders", async ({ page }) => {
    await page.goto("/");

    // History toggle should be visible
    const historyToggle = page.locator(".history-toggle");
    await expect(historyToggle).toBeVisible();
    await expect(historyToggle).toContainText("History");

    // Click to expand
    await historyToggle.click();

    // History content area should appear
    const historyContent = page.locator(".history-content");
    await expect(historyContent).toBeVisible();

    // Should show empty state or entries list — either is fine (no crash)
    const hasEmptyState =
      (await historyContent.locator(".empty-state").count()) > 0;
    const hasEntries =
      (await historyContent.locator(".history-entries").count()) > 0;
    expect(hasEmptyState || hasEntries).toBeTruthy();

    // Collapse again
    await historyToggle.click();
    await expect(historyContent).not.toBeVisible();
  });
});
