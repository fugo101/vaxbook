import { defineConfig, devices } from "@playwright/test";

// The tests run against the real binary with its web build and CSP, so `task
// e2e` builds it first. e2e/server.ts starts it.
export default defineConfig({
  testDir: "e2e",
  globalSetup: "./e2e/server.ts",
  forbidOnly: !!process.env.CI,
  reporter: process.env.CI ? "github" : "list",
  // e2e/server.ts sets the variable; each worker loads this file after it.
  use: { baseURL: process.env.E2E_BASE_URL },
  projects: [
    {
      name: "chromium-320",
      // The engine has no layout, so one Chromium run is enough.
      testIgnore: "engine.spec.ts",
      use: { ...devices["Desktop Chrome"], viewport: { width: 320, height: 640 } },
    },
    { name: "chromium-desktop", use: devices["Desktop Chrome"] },
    { name: "webkit-iphone", use: devices["iPhone 17"] },
  ],
});
