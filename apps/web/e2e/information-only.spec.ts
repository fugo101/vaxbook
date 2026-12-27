import { expect, type Page } from "@playwright/test";
import type { Snapshot } from "../src/contracts/ruleset.gen";
import { christmas, storeProfile } from "./advice-pages";
import { expectAccessible, expectNoSidewaysScroll, open, test } from "./checks";
import { currentRuleSet, serveRuleSet } from "./engine-module";
import { box, editDoseForm, expectArrival, newDoseForm, radio, save, vaccine } from "./guest-pages";
import {
  dose,
  early,
  expectSaved,
  fillDose,
  goTo,
  left,
  leftState,
  openSaving,
  saved,
  status,
  warned,
} from "./save-pages";

const notice = "VaxBook không nhắc lịch cho bệnh này, hãy theo lịch hẹn của cơ sở y tế";
const rabiesLine = `Dại — ${notice}`;
const rsvLine = `RSV — ${notice}`;
const bothLine = `Dại, RSV — ${notice}`;
const required = "Hãy chọn ít nhất một bệnh.";
const unknownDate = "Không nhớ ngày, nhưng chắc chắn đã tiêm";
const combination = "Sao Hai Cánh";
const withRsv = "Sao Ba Cánh";
const none = "Không rõ tên vaccine";

const rules: Snapshot = {
  version: "information-only",
  illustrative: true,
  diseases: [
    { id: "rabies", name: "Dại", scheduling: "infoOnly" },
    { id: "rsv", name: "RSV", scheduling: "pregnancyInfoOnly" },
    { id: "pertussis", name: "Ho gà", scheduling: "scheduled" },
    { id: "measles", name: "Sởi" },
  ],
  products: [
    { id: "two-diseases", name: combination, diseases: ["rabies", "pertussis"], live: false },
    { id: "three-diseases", name: withRsv, diseases: ["rsv", "pertussis", "rabies"], live: false },
  ],
  series: ["pertussis", "measles"].map((disease) => ({
    id: `${disease}-primary`,
    disease,
    stage: "childhood",
    plans: [
      { id: "main", doses: [{ minAge: "P6W", recommended: { from: "birth", offset: "P2M" } }] },
    ],
  })),
};

test.beforeEach(({ page }) => page.clock.setFixedTime(christmas));

const serveCatalog = (page: Page) => serveRuleSet(page, rules.version, JSON.stringify(rules));
const disease = (page: Page, name: string) => page.getByRole("checkbox", { name, exact: true });
const notices = (page: Page) => page.getByText(notice, { exact: true });
const live = (page: Page) => page.locator('form .sr-only[aria-live="polite"]');
const choose = (page: Page, label: string) => vaccine(page).selectOption({ label });

async function watchAnnouncements(page: Page) {
  await expect(live(page)).toHaveText("");
  await live(page).evaluate((region) => {
    let count = 0;
    region.setAttribute("data-changes", "0");
    new MutationObserver((changes) => {
      count += changes.length;
      region.setAttribute("data-changes", String(count));
    }).observe(region, { childList: true, characterData: true, subtree: true });
  });
}

async function expectAnnouncement(page: Page, text: string, changes: number) {
  await expect(live(page)).toHaveText(text);
  await expect(live(page)).toHaveAttribute("data-changes", String(changes));
}

test("hand ticks show and announce only their own notice, with the error first when present", async ({
  page,
}) => {
  await serveCatalog(page);
  const address = await storeProfile(page);
  await open(page, `${address}/mui-tiem/moi`, newDoseForm);
  await watchAnnouncements(page);
  const rabies = disease(page, "Dại");
  const rsv = disease(page, "RSV");
  const pertussis = disease(page, "Ho gà");

  await rabies.check();
  await expect(notices(page)).toBeVisible();
  await expect(rabies).toHaveAccessibleName("Dại");
  await expect(rabies).toHaveAccessibleDescription(notice);
  await expectAnnouncement(page, rabiesLine, 1);

  await rsv.check();
  await expect(notices(page)).toHaveCount(2);
  await expect(rsv).toHaveAccessibleName("RSV");
  await expect(rsv).toHaveAccessibleDescription(notice);
  await expectAnnouncement(page, rsvLine, 2);

  await pertussis.check();
  await expect(notices(page)).toHaveCount(2);
  await expect(pertussis).toHaveAccessibleDescription("");
  await expectAnnouncement(page, rsvLine, 2);

  await rabies.uncheck();
  await expect(notices(page)).toHaveCount(1);
  await expect(rabies).toHaveAccessibleDescription("");
  await expectAnnouncement(page, "", 3);
  await rsv.uncheck();
  await expect(notices(page)).toHaveCount(0);
  await expectAnnouncement(page, "", 3);
  await pertussis.uncheck();
  await expectAnnouncement(page, "", 3);

  await radio(page, unknownDate).check();
  await save(page);
  await expect(rabies).toHaveAccessibleDescription(required);
  await expectAnnouncement(page, "", 3);
  await rabies.check();
  await expect(notices(page)).toBeVisible();
  await expect(rabies).toHaveAccessibleDescription(`${required} ${notice}`);
  await expectAnnouncement(page, rabiesLine, 4);
});

test("a vaccine can bring both notices in one announcement", async ({ page }) => {
  await serveCatalog(page);
  const address = await storeProfile(page);
  await open(page, `${address}/mui-tiem/moi`, newDoseForm);
  await watchAnnouncements(page);

  await choose(page, combination);
  await expect(disease(page, "Dại")).toBeChecked();
  await expect(disease(page, "Ho gà")).toBeChecked();
  await expect(notices(page)).toBeVisible();
  await expect(disease(page, "Dại")).toHaveAccessibleDescription(notice);
  await expect(disease(page, "Ho gà")).toHaveAccessibleDescription("");
  await expectAnnouncement(page, rabiesLine, 1);
  await choose(page, withRsv);
  await expect(notices(page)).toHaveCount(2);
  await expect(disease(page, "RSV")).toHaveAccessibleDescription(notice);
  await expectAnnouncement(page, rsvLine, 2);
  await choose(page, none);
  await expect(notices(page)).toHaveCount(0);
  await expectAnnouncement(page, "", 3);
  await choose(page, withRsv);
  await expect(notices(page)).toHaveCount(2);
  await expectAnnouncement(page, bothLine, 4);

  await expectAccessible(page);
  await expectNoSidewaysScroll(page);
  await page.evaluate(() => document.documentElement.style.setProperty("font-size", "200%"));
  await expectAccessible(page);
  await expectNoSidewaysScroll(page);
  await expectAnnouncement(page, bothLine, 4);
});

test("a stored dose shows both notices when the disease list arrives without announcing them", async ({
  page,
}) => {
  await serveCatalog(page);
  const release = Promise.withResolvers<void>();
  await page.route(`/rules/${rules.version}.json`, async (route) => {
    await release.promise;
    await route.fallback();
  });
  const original = dose(1, ["rsv", "rabies", "pertussis"]);
  const address = await storeProfile(page, { doses: [original] });
  try {
    await goTo(page, `${address}/mui-tiem/${original.id}`, editDoseForm);
    await expect(page.getByText("Đang tải danh sách bệnh…")).toBeVisible();
    await expect(notices(page)).toHaveCount(0);
    await expect(live(page)).toHaveCount(0);
  } finally {
    release.resolve();
  }
  await expect(notices(page)).toHaveCount(2);
  await expect(disease(page, "Dại")).toHaveAccessibleDescription(notice);
  await expect(disease(page, "RSV")).toHaveAccessibleDescription(notice);
  await expect(disease(page, "Ho gà")).toHaveAccessibleDescription("");
  await expect(live(page)).toHaveText("");
});

test("before accepting the disclaimer, a new dose and a note-only edit both tell the notice", async ({
  page,
}) => {
  await serveCatalog(page);
  const address = await storeProfile(page);
  await open(page, `${address}/mui-tiem/moi`, newDoseForm);
  await fillDose(page, { diseases: ["RSV", "Dại"] });
  await save(page);
  await expectSaved(page, saved, bothLine);

  await page.getByRole("listitem").getByRole("link", { name: /^Sửa/ }).click();
  await expectArrival(page, editDoseForm);
  await expect(notices(page)).toHaveCount(2);
  await expect(live(page)).toHaveText("");
  await box(page, "Ghi chú").fill("Tay trái");
  await save(page);
  await expectSaved(page, saved, bothLine);
});

test("a dose for a scheduled disease alone gives the usual confirmation", async ({ page }) => {
  await serveCatalog(page);
  const address = await storeProfile(page);
  await open(page, `${address}/mui-tiem/moi`, newDoseForm);
  await fillDose(page, { diseases: ["Ho gà"] });
  await expect(notices(page)).toHaveCount(0);
  await expect(live(page)).toHaveText("");
  await save(page);
  await expectSaved(page);
});

test("the notice precedes a warning from the engine", async ({ page }) => {
  await serveCatalog(page);
  await openSaving(page);
  await fillDose(page, { diseases: ["Dại", "Ho gà"], date: "10/06/2025" });
  await save(page);
  const [, ...warnings] = warned(`Ho gà — ${early("10/06/2025")}`);
  await expectSaved(page, saved, rabiesLine, ...warnings);
});

test("the notice precedes the text when the profile finishes entering doses", async ({ page }) => {
  await serveCatalog(page);
  await openSaving(page, { doses: [dose(1, "pertussis", "2025-08-01")] });
  await fillDose(page, { diseases: ["RSV", "Sởi"], date: "01/08/2025" });
  await save(page);
  await expectSaved(page, saved, rsvLine, leftState);
  expect(await status(page)).toEqual(left);
});

test.describe("when the rule set cannot be loaded", () => {
  test.use({ requestsFail: true });

  test("editing a stored dose gives only the usual confirmation", async ({ page }) => {
    await page.route(currentRuleSet, (route) => route.fulfill({ status: 503 }));
    const original = dose(1, ["rabies", "rsv"]);
    const address = await storeProfile(page, { doses: [original] });
    await open(page, `${address}/mui-tiem/${original.id}`, editDoseForm);
    await expect(page.getByRole("alert")).toHaveText(
      "Không tải được danh sách bệnh. Dữ liệu của bạn vẫn còn trên thiết bị này.",
    );
    await expect(notices(page)).toHaveCount(0);
    await box(page, "Ghi chú").fill("Tay trái");
    await save(page);
    await expectSaved(page);
  });
});
