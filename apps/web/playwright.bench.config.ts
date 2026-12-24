import { defineConfig, devices } from "@playwright/test";
import e2e from "./playwright.config";

// pnpm bench: the browser part of task bench. It starts the server as the tests do.
export default defineConfig({
  ...e2e,
  testMatch: "*.bench.ts",
  workers: 1,
  projects: [{ name: "chromium", use: devices["Desktop Chrome"] }],
});
