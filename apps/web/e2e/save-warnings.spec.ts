import { expect, type Page } from "@playwright/test";
import type { Snapshot } from "../src/contracts/ruleset.gen";
import type { GuestProfile } from "../src/guest";
import { christmas, expectItem, item, link, openBlocks, serve } from "./advice-pages";
import { expectAccessible, expectNoSidewaysScroll, test } from "./checks";
import { serveRuleSet } from "./engine-module";
import {
  advicePage,
  button,
  confirm,
  editDoseForm,
  expectArrival,
  history,
  rewrite,
  save,
  stored,
} from "./guest-pages";
import {
  addTo,
  dose,
  early,
  engineReady,
  type Entry,
  expectSaved,
  fillDose,
  goTo,
  numbersConflict,
  openSaving,
  record,
  warned,
} from "./save-pages";

// The acceptance criteria of issue #157 about the warnings after a save, through the
// real binary and the real engine. test/advice-saves.test.ts has more cases.

// The device is behind Vietnam.
test.use({ timezoneId: "America/Los_Angeles" });
test.beforeEach(({ page }) => page.clock.setFixedTime(christmas));

const tooEarly: Entry = { diseases: ["Ho gà"], date: "10/06/2025" };
const twoDiseases: Entry = { diseases: ["Ho gà", "Sởi"], date: "10/06/2025" };

/** Opens a stored dose from the list of doses, changes it with `change` and saves it. */
async function editDose(page: Page, shown: RegExp, change: (page: Page) => Promise<unknown>) {
  await page.getByRole("listitem").filter({ hasText: shown }).getByRole("link").click();
  await expectArrival(page, editDoseForm);
  await engineReady(page);
  await change(page);
  await save(page);
}

test("a dose that is too early is stored, and all lines are one announcement", async ({ page }) => {
  await openSaving(page);
  await fillDose(page, tooEarly);
  await page.getByRole("status").evaluate((region) => {
    new MutationObserver((changes) => {
      const added = changes.flatMap(({ addedNodes }) => [...addedNodes]);
      region.dataset.announced = `${region.dataset.announced ?? ""}${added.length}`;
    }).observe(region, { childList: true, subtree: true });
  });
  await save(page);
  await expectSaved(
    page,
    "Đã lưu mũi tiêm.",
    "Nên kiểm tra lại:",
    "Ho gà — Mũi tiêm ngày 10/06/2025: có thể sớm hơn khuyến cáo — hỏi bác sĩ có cần tiêm lại không",
    "Nếu nhập nhầm, hãy chọn “Sửa” ở mũi tiêm cần sửa trong danh sách dưới đây.",
  );
  await expect(page.getByRole("status")).toHaveAttribute("data-announced", "1");
  await expect(page.getByRole("listitem")).toHaveText(/^Ho gà10\/06\/2025/);
  expect(await stored(page)).toMatchObject([
    {
      historyStatus: "notFinished",
      doses: [{ diseases: ["pertussis"], date: { precision: "day", value: "2025-06-10" } }],
    },
  ]);
  // It is about this save only.
  await link(page, "Gợi ý tiêm").click();
  await expectArrival(page, advicePage);
  await link(page, "Lịch sử tiêm").click();
  await expectArrival(page, history);
});

test("each case warns with the line of the item on the recommendations page", async ({ page }) => {
  test.slow();
  const address = await openSaving(page);
  const cases: [string, GuestProfile["doses"], Entry, string][] = [
    [
      "a dose before the stored one, which is named",
      [dose(1, "pertussis", "2025-08-10")],
      { diseases: ["Ho gà"], date: "01/08/2025" },
      early("10/08/2025"),
    ],
    [
      "two doses 10 days apart",
      [dose(1, "pertussis", "2025-08-01")],
      { diseases: ["Ho gà"], date: "11/08/2025" },
      early("11/08/2025"),
    ],
    [
      "only a month that may be too early",
      [],
      { diseases: ["Ho gà"], date: "07/2025" },
      "Mũi tiêm tháng 07/2025: chưa chắc đúng độ tuổi hoặc khoảng cách khuyến cáo — kiểm tra ngày của các mũi và ngày sinh, hoặc hỏi bác sĩ",
    ],
    [
      "swapped dose numbers",
      [dose(1, "pertussis", "2025-08-01", 2)],
      { diseases: ["Ho gà"], date: "01/09/2025", doseNumber: 1 },
      numbersConflict,
    ],
  ];
  for (const [name, doses, entry, line] of cases) {
    // oxlint-disable no-await-in-loop -- one after the other
    await test.step(name, async () => {
      await addTo(page, address, { doses }, entry);
      await expectSaved(page, ...warned(`Ho gà — ${line}`));
      await link(page, "Gợi ý tiêm").click();
      await expectArrival(page, advicePage);
      await expect(item(page, "Ho gà").getByText(line, { exact: true })).toBeVisible();
    });
    // oxlint-enable no-await-in-loop
  }
});

test("a first rota dose after the maximum age warns, a late second one does not", async ({
  page,
}) => {
  await serve(page, "illustrative-max-age");
  const address = await openSaving(page);
  const rota = "Tiêu chảy do rotavirus";
  await addTo(page, address, { doses: [] }, { diseases: [rota], date: "10/10/2025" });
  const line = "Mũi tiêm ngày 10/10/2025: tiêm sau độ tuổi khuyến cáo — hỏi bác sĩ";
  await expectSaved(page, ...warned(`${rota} — ${line}`));
  await goTo(page, address, advicePage);
  await expect(item(page, rota).getByText(line, { exact: true })).toBeVisible();

  const first = dose(1, "rota", "2025-08-01");
  await addTo(page, address, { doses: [first] }, { diseases: [rota], date: "20/02/2026" });
  await expectSaved(page);
  await goTo(page, address, advicePage);
  await openBlocks(page);
  await expect(item(page, rota)).toContainText("Kiểm tra tên vaccine trong sổ tiêm");
});

test("an edit warns about what it makes wrong, and says nothing again", async ({ page }) => {
  const address = await openSaving(page);
  await fillDose(page, tooEarly);
  await save(page);
  await expectSaved(page, ...warned(`Ho gà — ${early("10/06/2025")}`));

  await editDose(page, /10\/06\/2025/, () => page.getByLabel("Ghi chú").fill("Sốt nhẹ"));
  await expectSaved(page);
  await editDose(page, /10\/06\/2025/, () => page.getByLabel("Ngày", { exact: true }).fill("12"));
  await expectSaved(page, ...warned(`Ho gà — ${early("12/06/2025")}`));
  await editDose(page, /12\/06\/2025/, () => page.getByLabel("Tháng", { exact: true }).fill("8"));
  await expectSaved(page);

  // Nor does a deletion, although a wrong dose is left.
  const doses = [dose(1, "pertussis", "2025-06-10"), dose(2, "measles", "2025-06-20")];
  await rewrite(page, { doses });
  await goTo(page, `${address}/mui-tiem/${doses[0]?.id}`, editDoseForm);
  await engineReady(page);
  await button(page, "Xoá mũi tiêm").click();
  await confirm(page.getByRole("dialog"), "Xoá mũi tiêm");
  await expectArrival(page, history, "Đã xoá mũi tiêm.");
});

test("a dose for two diseases gives their line once, and one for another disease repeats none", async ({
  page,
}) => {
  const address = await openSaving(page);
  await fillDose(page, twoDiseases);
  await save(page);
  await expectSaved(page, ...warned(`Ho gà, Sởi — ${early("10/06/2025")}`));
  await addTo(
    page,
    address,
    { doses: [dose(1, "pertussis", "2025-06-10")] },
    { diseases: ["Sởi"], date: "05/03/2026" },
  );
  await expectSaved(page);
});

test("a line that the page does not show is no warning", async ({ page }) => {
  await serve(page, "illustrative-vn", [{ kind: "disease", id: "measles" }]);
  const address = await openSaving(page);
  // Of the two only the one that is not suspended.
  await addTo(page, address, { doses: [] }, twoDiseases);
  await expectSaved(page, ...warned(`Ho gà — ${early("10/06/2025")}`));
  await addTo(page, address, { declarations: [record("pertussis", "declined")] }, twoDiseases);
  await expectSaved(page);
  await goTo(page, address, advicePage);
  await openBlocks(page);
  await expect(page.getByText("có thể sớm hơn khuyến cáo")).toHaveCount(0);
});

test("a dose for a disease that is out of age gives no warning", async ({ page }) => {
  await serve(page, "illustrative-max-age");
  // With a known product the child is certainly out of age by now.
  const known = { ...dose(1, "rota", "2025-08-01"), product: "rotarix" };
  const address = await openSaving(page, { doses: [known], historyStatus: "finished" });
  await goTo(page, `${address}/mui-tiem/${known.id}`, editDoseForm);
  await fillDose(page, { diseases: [], date: "10/10/2025" });
  await save(page);
  await expectSaved(page);
  expect(await stored(page)).toMatchObject([{ doses: [{ product: "rotarix" }] }]);
  await goTo(page, address, advicePage);
  const outOfAge = "Không còn trong độ tuổi tiêm — hỏi bác sĩ";
  await expectItem(page, "Tiêu chảy do rotavirus", outOfAge, [], "Ghi nhận");
});

/** Diseases with long names, two of them of 90 letters without a space. */
const names = [
  `Bệnh ${"dài".repeat(30)}`,
  `Bệnh ${"xa".repeat(45)}`,
  "Bệnh do vi khuẩn Haemophilus influenzae týp b",
  "Viêm màng não do não mô cầu khuẩn nhóm A, C, Y và W-135",
];
const [first, ...others] = names.map((name, i) => ({ id: `d${i}`, name }));
if (!first) throw new Error("no disease");
const longNames: Snapshot = {
  version: "long-names",
  diseases: [first, ...others],
  series: [first, ...others].map(({ id }) => ({
    id: `${id}-series`,
    disease: id,
    stage: "childhood",
    plans: [
      {
        id: "main",
        doses: [
          { minAge: "P2M", recommended: { from: "birth", offset: "P2M" } },
          { minInterval: "P4W", recommended: { from: "previousDose", offset: "P2M" } },
        ],
      },
    ],
  })),
};
/** Two lines, each about two of the diseases. */
const longWarnings = warned(
  `${names.slice(0, 2).join(", ")} — ${early("10/08/2025")}`,
  `${names.slice(2).join(", ")} — ${early("11/08/2025")}`,
);

test.describe("axe finds nothing and nothing scrolls sideways", () => {
  for (const zoom of ["100%", "200%"]) {
    test(`with one warning and text at ${zoom}`, async ({ page }) => {
      await openSaving(page, { nickname: "x".repeat(200) });
      await fillDose(page, tooEarly);
      await save(page);
      await expectSaved(page, ...warned(`Ho gà — ${early("10/06/2025")}`));
      await page.evaluate((size) => {
        document.documentElement.style.setProperty("font-size", size);
      }, zoom);
      await page.waitForTimeout(600);
      await expectNoSidewaysScroll(page);
      await expectAccessible(page);
    });

    test(`with warnings for several diseases with long names and text at ${zoom}`, async ({
      page,
    }) => {
      await serveRuleSet(page, longNames.version, JSON.stringify(longNames));
      const address = await openSaving(page);
      const doses = [dose(1, ["d0", "d1"], "2025-08-10"), dose(2, ["d2", "d3"], "2025-08-11")];
      await addTo(page, address, { doses }, { diseases: names, date: "05/08/2025" });
      await expectSaved(page, ...longWarnings);
      await page.evaluate((size) => {
        document.documentElement.style.setProperty("font-size", size);
      }, zoom);
      await page.waitForTimeout(600);
      await expectNoSidewaysScroll(page);
      await expectAccessible(page);
    });
  }
});
