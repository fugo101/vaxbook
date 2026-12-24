import { AxeBuilder } from "@axe-core/playwright";
import { expect, test as base, type Page } from "@playwright/test";

// The acceptance criteria of issue #134, against the real binary and its CSP.

// Every test watches its page: no console error, no CSP violation, no request
// that leaves the app's origin.
const test = base.extend<{ cleanPage: void }>({
  cleanPage: [
    async ({ page, baseURL }, provide) => {
      const problems: string[] = [];
      page.on("console", (message) => {
        // A CSP violation is a console error in every browser.
        if (message.type() === "error") problems.push(`console: ${message.text()}`);
      });
      page.on("pageerror", (error) => problems.push(`page error: ${error.message}`));
      page.on("request", (request) => {
        if (new URL(request.url()).origin !== baseURL) problems.push(`request: ${request.url()}`);
      });
      await provide();
      expect(problems).toEqual([]);
    },
    { auto: true },
  ],
});

const tagline =
  "Lưu lịch sử tiêm chủng của bạn và người thân, và xem nên cân nhắc tiêm gì tiếp theo.";
const disclaimer = "Thông tin chỉ để tham khảo, không thay thế tư vấn của bác sĩ.";
const tooOld = "Trình duyệt này quá cũ. Hãy cập nhật hoặc dùng máy khác.";

const pages = [
  { name: "home", path: "/", heading: "VaxBook" },
  { name: "not-found", path: "/khong-co-trang-nay", heading: "Không tìm thấy trang" },
];

/** Opens path and waits for the app and its font, so checks see the final layout. */
async function open(page: Page, path: string, heading: string) {
  await page.goto(path);
  await expect(page.getByRole("heading", { level: 1, name: heading })).toBeVisible();
  await page.evaluate(() => document.fonts.ready);
}

test("the home page says what VaxBook is and that it is not medical advice", async ({ page }) => {
  await open(page, "/", "VaxBook");
  await expect(page.getByText(tagline)).toBeVisible();
  await expect(page.getByText(disclaimer)).toBeVisible();
  await expect(page).toHaveTitle("VaxBook");
  await expect(page.getByText(tooOld)).toBeHidden();
  // The app serves the font itself; other origins fail the test anyway.
  const loaded = await page.evaluate(() =>
    Array.from(document.fonts)
      .filter((face) => face.status === "loaded" && face.family.includes("Be Vietnam Pro"))
      .map((face) => face.weight),
  );
  expect(new Set(loaded)).toEqual(new Set(["400", "700"]));
});

test("an unknown path loaded directly gets the not-found page, which leads home", async ({
  page,
}) => {
  await open(page, "/khong-co-trang-nay", "Không tìm thấy trang");
  await expect(page).toHaveTitle("Không tìm thấy trang – VaxBook");
  await page.getByRole("link", { name: "Về trang chủ" }).click();
  await expect(page.getByText(tagline)).toBeVisible();
});

/** Fails on a WCAG 2.2 AA violation, and on a result axe leaves to a person (ACCESSIBILITY.md). */
async function expectAccessible(page: Page) {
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
async function expectNoSidewaysScroll(page: Page) {
  const overflow = await page.evaluate(
    () => document.documentElement.scrollWidth - document.documentElement.clientWidth,
  );
  expect(overflow).toBeLessThanOrEqual(0);
}

for (const { name, path, heading } of pages) {
  test(`axe finds no WCAG 2.2 AA violation on the ${name} page`, async ({ page }) => {
    await open(page, path, heading);
    const results = await expectAccessible(page);
    // The not-found page has a link, so the rule had something to check.
    if (name === "not-found") {
      expect(results.passes.map((rule) => rule.id)).toContain("target-size");
    }
  });

  test(`the ${name} page does not scroll sideways`, async ({ page }) => {
    await open(page, path, heading);
    await expectNoSidewaysScroll(page);
  });
}

// Each takes away what public/browser-check.js tests for, as an old browser
// would lack it.
const belowTheFloor = {
  "no @property (Safari below 16.4, Firefox below 128)": () => {
    Reflect.deleteProperty(window, "CSSPropertyRule");
  },
  "no color-mix() (Chrome below 111)": () => {
    const supports = CSS.supports.bind(CSS);
    CSS.supports = (property: string, value?: string) =>
      !value?.startsWith("color-mix(") && supports(property, value ?? "");
  },
};

for (const [name, removeFeature] of Object.entries(belowTheFloor)) {
  test(`a browser with ${name} gets the message, not the app`, async ({ page }) => {
    await page.addInitScript(removeFeature);
    await page.goto("/");
    await expect(page.getByText(tooOld)).toBeVisible();
    await page.waitForLoadState("load");
    await expect(page.getByText(tagline)).toHaveCount(0);
    await expectAccessible(page);
    await expectNoSidewaysScroll(page);
  });
}

test.describe("without JavaScript", () => {
  test.use({ javaScriptEnabled: false });

  test("the page says that it needs it", async ({ page }) => {
    await page.goto("/");
    // Not getByText: Playwright's text engine skips what is inside <noscript>.
    await expect(page.locator("noscript p")).toContainText("VaxBook cần JavaScript để chạy.");
    await expect(page.locator("noscript p")).toBeVisible();
    await expect(page.getByText(tooOld)).toBeHidden();
    // axe needs JavaScript. The old-browser message has the same markup.
    await expectNoSidewaysScroll(page);
  });
});
