import { expect, type Page } from "@playwright/test";
import type { Series, Snapshot } from "../src/contracts/ruleset.gen";
import type { GuestDeclaration, GuestDose, GuestProfile } from "../src/guest";
import {
  expectItem,
  headings,
  item,
  link,
  openAdvice,
  openBlocks,
  serve,
  standardLine,
} from "./advice-pages";
import { expectAccessible, expectNoSidewaysScroll, open, test } from "./checks";
import { serveRuleSet } from "./engine-module";
import {
  advicePage,
  breakStore,
  confirm,
  deleteRecord,
  editDoseForm,
  expectArrival,
  history,
  radio,
  recordForm,
  rewrite,
  save,
  stored,
} from "./guest-pages";
import {
  adult,
  answers,
  asked,
  expectAnswered,
  forgot,
  given,
  goneText,
  never,
  pregnancy,
  questions,
  quick,
  savedText,
} from "./quick-pages";
import { expectLeft } from "./save-pages";

// The acceptance criteria of issue #156 about which items ask, what an answer
// stores and what the page then shows, through the real binary and the real
// engine. quick-answers.spec.ts has double taps, other tabs and failures.

test.use({ timezoneId: "America/Los_Angeles" });
// 01:00 of 26 December in Vietnam, and still the 25th on the device.
test.beforeEach(({ page }) => page.clock.setFixedTime("2026-12-25T18:00:00Z"));

const today = "2026-12-26";
const overdue = "Quá hạn / cần tiêm bù";
const due = "Đến hạn";
const unclear = "Chưa rõ";
const ask = "Nên hỏi bác sĩ hoặc xét nghiệm";
const deferred = "Hoãn trong thai kỳ — hỏi bác sĩ";
const undated = "Mũi tiêm không nhớ ngày: cần kiểm tra sổ tiêm / hỏi bác sĩ";
const estimated = "⚠️ dựa trên thông tin ước lượng";
const forgotten =
  "Chưa rõ đã tiêm hay chưa — bác sĩ có thể chỉ định xét nghiệm kháng thể hoặc tiêm bù";
const notEntered = "Chưa nhập — kiểm tra sổ tiêm";
const saidNever = "Đã ghi ngày 26/12/2026: chưa tiêm mũi nào.";

const born = (value: string): Partial<GuestProfile> => ({ birth: { precision: "day", value } });
/** Opens the page again, with these changes stored on the device. */
async function openWith(page: Page, address: string, changes: Partial<GuestProfile>) {
  await rewrite(page, changes);
  await open(page, address, advicePage);
}

test.describe("who is asked", () => {
  test("an adult of options 1 and 2 about every disease, and nobody else", async ({ page }) => {
    const address = await openAdvice(page, adult);
    for (const historyStatus of ["notFinished", "forgotChildhood"] as const) {
      // oxlint-disable no-await-in-loop -- one after the other
      await openWith(page, address, { historyStatus });
      await openBlocks(page);
      await expect(page.getByRole("listitem")).toHaveCount(3);
      await expect(questions(page)).toHaveCount(3);
      await expect(page.getByText(notEntered)).toHaveCount(0);
      const group = historyStatus === "notFinished" ? unclear : ask;
      await expect(page.getByRole("heading", { name: group, exact: true })).toBeVisible();
      await expect(item(page, "Sởi")).toHaveText(`Sởi${asked}${standardLine}Ghi nhận`);
      // oxlint-enable no-await-in-loop
    }
    for (const changes of [
      { historyStatus: "notVaccinated" },
      { historyStatus: "finished" },
      { historyStatus: "notFinished", ...born("2025-06-01") },
      { historyStatus: "forgotChildhood", ...born("2025-06-01") },
    ] as const) {
      // oxlint-disable no-await-in-loop -- one after the other
      await openWith(page, address, changes);
      await openBlocks(page);
      await expect(page.getByRole("listitem")).toHaveCount(3);
      await expect(questions(page)).toHaveCount(0);
      // oxlint-enable no-await-in-loop
    }
  });

  test("not about a suspended disease", async ({ page }) => {
    await serve(page, "illustrative-vn", [{ kind: "disease", id: "measles" }]);
    await openAdvice(page, adult);
    await expectItem(page, "Sởi", unclear, ["Tạm ngưng tính lịch — tham khảo bác sĩ"], "Ghi nhận");
    await expectItem(page, "Ho gà", unclear, [asked], "Ghi nhận");
  });

  test("while pregnant not about a disease in “Trong thai kỳ”", async ({ page }) => {
    await serve(page, "illustrative-pregnancy");
    await openAdvice(page, { ...adult, pregnancy });
    await expectItem(page, "Sởi", unclear, [asked], "Ghi nhận");
    await expectItem(page, "Ho gà", "Trong thai kỳ — hỏi bác sĩ về thời điểm", [], "Ghi nhận");
    await expect(quick(page, given, "Ho gà")).toHaveCount(0);
  });

  test("not about a booster on assumed basic doses", async ({ page }) => {
    await serve(page, "illustrative-boosters");
    await openAdvice(page, adult);
    await openBlocks(page);
    await expect(item(page, "Uốn ván")).toContainText("Mũi nhắc lại");
    await expect(page.getByRole("heading", { name: due, exact: true })).toBeVisible();
    await expect(quick(page, given, "Uốn ván")).toHaveCount(0);
  });

  test("“Me” with “Bạn” whatever the nickname, others by the nickname", async ({ page }) => {
    const address = await openAdvice(page, { ...adult, nickname: "Mẹ" });
    await expect(page.getByRole("group", { name: "“Mẹ” đã từng tiêm chưa?" })).toHaveCount(3);
    await openWith(page, address, { is_self: true });
    await expect(page.getByRole("group", { name: "Bạn đã từng tiêm chưa?" })).toHaveCount(3);
    await expect(questions(page)).toHaveCount(3);
  });
});

test.describe("an answer", () => {
  for (const { answer, group, lines, action } of [
    { answer: given, group: unclear, lines: [undated, estimated], action: "Ghi nhận" },
    {
      answer: never,
      group: overdue,
      lines: ["Mũi 1", "Ngày đến hạn: 01/03/1996", saidNever],
      action: "Sửa ghi nhận",
    },
    { answer: forgot, group: unclear, lines: [forgotten], action: "Sửa ghi nhận" },
  ]) {
    test(`“${answer}” stores its record and shows the new result, and is undone`, async ({
      page,
    }) => {
      const address = await openAdvice(page, adult);
      const others = async () => [
        await item(page, "Ho gà").textContent(),
        await item(page, "HPV").textContent(),
      ];
      await expect(questions(page)).toHaveCount(3);
      const before = await others();
      const [profile] = await stored(page);

      await quick(page, answer, "Sởi").click();
      await expectAnswered(page, "Sởi", savedText(answer, "Sởi"));
      await expectItem(page, "Sởi", group, lines, action);
      expect(await others()).toEqual(before);
      const id = expect.stringMatching(/^[0-9a-f]{8}-[0-9a-f]{4}-7[0-9a-f]{3}-/);
      const doses = [{ id, diseases: ["measles"], date: { precision: "unknown" } }];
      const declarations = {
        [never]: [{ disease: "measles", kind: "confirmedNotVaccinated", createdAt: today }],
        [forgot]: [{ disease: "measles", kind: "unknown", createdAt: today }],
      }[answer];
      expect(await stored(page)).toStrictEqual([
        { ...profile, ...(declarations ? { declarations } : { doses }) },
      ]);

      if (answer === given) {
        await link(page, "Lịch sử tiêm").click();
        await expectArrival(page, history);
        await page.getByRole("listitem").getByRole("link", { name: /^Sửa/ }).click();
        await expectArrival(page, editDoseForm);
        await page.getByRole("button", { name: "Xoá mũi tiêm" }).click();
        await confirm(page.getByRole("dialog"), "Xoá");
      } else {
        await link(page, "Sửa ghi nhận, Sởi").click();
        await expectArrival(page, recordForm);
        await radio(page, deleteRecord).check();
        await save(page);
      }
      await expect.poll(() => answers(page)).toEqual({ doses: [], declarations: [] });
      await open(page, address, advicePage);
      await expectItem(page, "Sởi", unclear, [asked], "Ghi nhận");
    });
  }

  test("replaces an ended postponement", async ({ page }) => {
    const ended: GuestDeclaration = {
      disease: "measles",
      kind: "postponedUntil",
      until: "2026-12-20",
      createdAt: "2026-01-02",
    };
    await openAdvice(page, { ...adult, declarations: [ended] });
    await expectItem(page, "Sởi", unclear, [
      asked,
      "Ghi nhận “Hoãn đến 20/12/2026” đã hết hạn. Gợi ý cho bệnh này tính như khi chưa ghi nhận gì.",
    ]);
    await quick(page, forgot, "Sởi").click();
    await expectAnswered(page, "Sởi", savedText(forgot, "Sởi"));
    await expectItem(page, "Sởi", unclear, [forgotten]);
    expect(await answers(page)).toStrictEqual({
      doses: [],
      declarations: [{ disease: "measles", kind: "unknown", createdAt: today }],
    });
  });

  test("just after the due date is 🟠", async ({ page }) => {
    await serve(page, "illustrative-pregnancy");
    await openAdvice(page, { ...adult, ...born("2008-12-23") });
    await quick(page, never, "Sởi").click();
    await expectAnswered(page, "Sởi", savedText(never, "Sởi"));
    await expect(headings(page, 2).first()).toHaveText(`🟠 ${due}`);
    await expect(
      page
        .locator("section")
        .filter({ has: page.getByRole("heading", { name: due, exact: true }) })
        .getByText("Sởi", { exact: true }),
    ).toBeVisible();
  });

  test("two one after the other are stored, and the rest of the profile stays", async ({
    page,
  }) => {
    await serve(page, "illustrative-pregnancy");
    const dose: GuestDose = {
      id: "0198c5a0-0000-7000-8000-000000000002",
      diseases: ["pertussis"],
      date: { precision: "day", value: "2020-01-10" },
    };
    const record: GuestDeclaration = { disease: "rsv", kind: "declined", createdAt: "2026-02-03" };
    await openAdvice(page, { ...adult, pregnancy, doses: [dose], declarations: [record] });
    await quick(page, given, "Sởi").click();
    await expectAnswered(page, "Sởi", savedText(given, "Sởi"));
    await expect(item(page, "Sởi")).toContainText(
      "Có thể đã tiêm vaccine sống gần hoặc trong thai kỳ — hỏi bác sĩ",
    );
    await quick(page, forgot, "Viêm não Nhật Bản").click();
    // The last question, so nothing is left to enter.
    await expectLeft(page, savedText(forgot, "Viêm não Nhật Bản"));
    expect(await stored(page)).toMatchObject([
      {
        pregnancy,
        doses: [dose, { diseases: ["measles"], date: { precision: "unknown" } }],
        declarations: [{ disease: "je", kind: "unknown", createdAt: today }, record],
      },
    ]);
  });

  test("that leads to a closed block opens it", async ({ page }) => {
    await serve(page, "illustrative-pregnancy");
    await openAdvice(page, { ...adult, pregnancy });
    await quick(page, never, "Sởi").click();
    await expectAnswered(page, "Sởi", savedText(never, "Sởi"));
    await expect(page.getByRole("button", { expanded: true })).toHaveAccessibleName(
      `Xem 1 bệnh, ${deferred}`,
    );
    await expectItem(page, "Sởi", deferred, [saidNever]);
    // An answer keeps no block open against the user.
    await page.getByRole("button", { name: `Xem 1 bệnh, ${deferred}` }).click();
    await expect(item(page, "Sởi")).toHaveCount(0);
  });
});

const series = (disease: string): Series => ({
  id: `${disease}-series`,
  disease,
  stage: "childhood",
  plans: [
    {
      id: "main",
      doses: [
        { minAge: "P2M", recommended: { from: "birth", offset: "P2M" } },
        { minInterval: "P4W", recommended: { from: "previousDose", offset: "P3M" } },
      ],
    },
  ],
});
const diseases = Array.from({ length: 20 }, (_, i) => ({ id: `d${i}`, name: `Bệnh số ${i}` }));
const [first, ...others] = diseases;
if (!first) throw new Error("no disease");
const twenty: Snapshot = {
  version: "twenty",
  diseases: [first, ...others],
  series: diseases.map(({ id }) => series(id)),
};

test("a page with twenty questions stays where it is, and only the new place is shown", async ({
  page,
}) => {
  await serveRuleSet(page, twenty.version, JSON.stringify(twenty));
  await openAdvice(page, adult);
  await expect(questions(page)).toHaveCount(20);
  const last = quick(page, given, "Bệnh số 19");
  await last.click();
  await expectAnswered(page, "Bệnh số 19", savedText(given, "Bệnh số 19"));
  // It stays in its group, near the end of a long page.
  expect(await page.evaluate(() => window.scrollY)).toBeGreaterThan(1000);
  await expect(headings(page, 1)).not.toBeInViewport();
  await quick(page, never, "Bệnh số 18").click();
  await expectAnswered(page, "Bệnh số 18", savedText(never, "Bệnh số 18"));
  await expect(headings(page, 2).first()).toHaveText(`🔴 ${overdue}`);
});

test.describe("axe finds nothing and nothing scrolls sideways", () => {
  const nickname = "x".repeat(200);
  const states: Record<string, (page: Page) => Promise<void>> = {
    "with the questions of option 1 and an error at an item": async (page) => {
      await openAdvice(page, { ...adult, nickname });
      await breakStore(page, "put");
      await quick(page, given, "Sởi").click();
      await expect(item(page, "Sởi").getByRole("alert")).toBeVisible();
    },
    "with the questions of option 2, and text at 200%": async (page) => {
      await openAdvice(page, { ...adult, nickname, historyStatus: "forgotChildhood" });
      await expect(questions(page)).toHaveCount(3);
      await page.evaluate(() => document.documentElement.style.setProperty("font-size", "200%"));
    },
    "with a block opened by an answer": async (page) => {
      await serve(page, "illustrative-pregnancy");
      await openAdvice(page, { ...adult, nickname, pregnancy });
      await quick(page, never, "Sởi").click();
      await expectAnswered(page, "Sởi", savedText(never, "Sởi"));
    },
    "with a question that no longer stood": async (page) => {
      await openAdvice(page, { ...adult, nickname });
      await rewrite(page, {
        declarations: [{ disease: "measles", kind: "declined", createdAt: today }],
      });
      await quick(page, never, "Sởi").click();
      await expect(page.getByRole("alert")).toHaveText(goneText("Sởi"));
    },
  };
  for (const [name, reach] of Object.entries(states)) {
    test(name, async ({ page }) => {
      await reach(page);
      // Past the half second without taps, which axe would not see through.
      await page.waitForTimeout(600);
      const names = await page
        .getByRole("group")
        .getByRole("button")
        .evaluateAll((buttons) =>
          buttons.map((button) => [button.ariaLabel, button.getBoundingClientRect()] as const),
        );
      expect(names.length).toBeGreaterThan(0);
      expect(new Set(names.map(([label]) => label)).size).toBe(names.length);
      for (const [, { width, height }] of names) {
        expect(Math.min(width, height)).toBeGreaterThanOrEqual(24);
      }
      await expectNoSidewaysScroll(page);
      await expectAccessible(page);
    });
  }
});
