import { defineConfig } from "@playwright/test";

export default defineConfig({
  testDir: "./tests/e2e",
  timeout: 30_000,
  retries: 0,
  use: {
    baseURL: process.env.E2E_BASE_URL ?? "http://localhost:8080",
    headless: true,
    viewport: { width: 520, height: 520 },
    actionTimeout: 10_000,
  },
  webServer: process.env.CI
    ? {
        command: "./bin/rp-companion-server",
        url: "http://localhost:8080",
        timeout: 30_000,
        reuseExistingServer: false,
      }
    : undefined,
});
