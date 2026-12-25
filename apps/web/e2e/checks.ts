import { AxeBuilder } from "@axe-core/playwright";
import { expect, type Page, test as base } from "@playwright/test";

/**
 * Every test watches its pages, also those in another tab: no console error, no
 * CSP violation, no request that leaves the app's origin. With `requestsFail`, a
 * request that fails is part of the test, and the browser reports it there too.
 */
export const test = base.extend<{ cleanPage: void; requestsFail: boolean }>({
  requestsFail: [false, { option: true }],
  cleanPage: [
    async ({ context, baseURL, requestsFail }, provide) => {
      const problems: string[] = [];
      context.on("console", (message) => {
        if (requestsFail && message.text().startsWith("Failed to load resource")) return;
        // A CSP violation is a console error in every browser.
        if (message.type() === "error") problems.push(`console: ${message.text()}`);
      });
      context.on("weberror", (error) => problems.push(`page error: ${error.error().message}`));
      context.on("request", (request) => {
        if (new URL(request.url()).origin !== baseURL) problems.push(`request: ${request.url()}`);
      });
      await provide();
      expect(problems).toEqual([]);
    },
    { auto: true },
  ],
});

/** Opens path and waits for the app and its font, so checks see the final layout. */
export async function open(page: Page, path: string, heading: string) {
  await page.goto(path);
  await expect(page.getByRole("heading", { level: 1, name: heading })).toBeVisible();
  await page.evaluate(() => document.fonts.ready);
}

/** Fails on a WCAG 2.2 AA violation, and on a result axe leaves to a person (ACCESSIBILITY.md). */
export async function expectAccessible(page: Page) {
  const results = await new AxeBuilder({ page })
    // One options() call: it replaces what withTags() would set. axe leaves
    // target-size off unless it is turned on.
    .options({
      runOnly: { type: "tag", values: ["wcag2a", "wcag2aa", "wcag21a", "wcag21aa", "wcag22aa"] },
      rules: { "target-size": { enabled: true } },
    })
    .analyze();
  expect(results.violations).toEqual([]);
  expect(results.incomplete).toEqual([]);
  return results;
}

/** The chromium-320 project makes this the 320 CSS pixel check (WCAG 1.4.10). */
export async function expectNoSidewaysScroll(page: Page) {
  // An open dialog scrolls by itself.
  const overflow = await page
    .locator("html, dialog[open]")
    .evaluateAll((boxes) => boxes.map((box) => box.scrollWidth - box.clientWidth));
  expect(Math.max(...overflow)).toBeLessThanOrEqual(0);
}
