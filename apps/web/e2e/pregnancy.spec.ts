import { expect, type Page } from "@playwright/test";
import type { GuestProfile } from "../src/guest";
import { expectAccessible, expectNoSidewaysScroll, open, test } from "./checks";
import {
  addFamily,
  box,
  breakStore,
  button,
  confirm,
  edit,
  editForm,
  expectArrival,
  fillDate,
  history,
  list,
  notSaved,
  openDoseForm,
  openHistory,
  openNewerLayout,
  pregnancyForm,
  pregnancyLink,
  radio,
  repairStore,
  rewrite,
  save,
  stored,
} from "./guest-pages";

// The acceptance criteria of issue #148 about the page, through the real binary.
// test/guest.test.ts has the rules of the store itself, and engine.spec.ts what
// the engine takes.

const none = "Không, hoặc không muốn ghi";
const pregnant = "Đang mang thai";
const planning = "Dự định mang thai";
const saved = "Đã lưu hồ sơ “Bé Na”.";

// The device is behind Vietnam, where it is already 1 March 2026.
test.use({ timezoneId: "America/Los_Angeles" });
const setToday = (page: Page) => page.clock.setFixedTime("2026-02-28T18:00:00Z");
const today = "2026-03-01";

const dueAhead: GuestProfile["pregnancy"] = {
  status: "pregnant",
  dueDate: "2026-09-05",
  setAt: "2025-12-01",
};

/** Opens the edit form of a new profile with these members. */
async function editWith(page: Page, members: Partial<GuestProfile> = {}) {
  await setToday(page);
  await addFamily(page, "Bé Na");
  await rewrite(page, members);
  await openEdit(page, members.nickname);
}
async function openEdit(page: Page, nickname = "Bé Na") {
  await open(page, "/ho-so", list);
  await edit(page, nickname).click();
  await expectArrival(page, editForm);
}
async function openForm(page: Page) {
  await pregnancyLink(page).click();
  await expectArrival(page, pregnancyForm);
}
async function openWith(page: Page, members: Partial<GuestProfile> = {}) {
  await editWith(page, members);
  await openForm(page);
}

/** The choice that is made, and the due date when it is shown. */
async function expectForm(page: Page, choice: string, dueDate: readonly string[] = []) {
  await expect(page.getByRole("radio", { checked: true })).toHaveCount(1);
  await expect(radio(page, choice)).toBeChecked();
  await expect(page.getByRole("textbox")).toHaveCount(dueDate.length);
  await expect(page.getByRole("group", { name: "Ngày dự sinh" })).toHaveCount(
    dueDate.length > 0 ? 1 : 0,
  );
  for (const [i, text] of dueDate.entries()) {
    // oxlint-disable-next-line no-await-in-loop
    await expect(box(page, ["Ngày", "Tháng", "Năm"][i] ?? "")).toHaveValue(text);
  }
}

test("each choice is stored as the contract has it, and survives a reload", async ({ page }) => {
  await openWith(page);
  const [bare] = await stored(page);
  await expect(page.getByText("Bé Na", { exact: true })).toBeVisible();
  const choices = page.getByRole("radiogroup", { name: "Mang thai" });
  await expect(choices.locator("label")).toHaveText([none, pregnant, planning]);
  await expectForm(page, none);

  await radio(page, pregnant).check();
  await expectForm(page, pregnant, ["", "", ""]);
  await fillDate(page, ["5", "9", "2026"]);
  await save(page);
  await expectArrival(page, list, saved);
  const dueDate = "2026-09-05";
  expect(await stored(page)).toStrictEqual([
    { ...bare, pregnancy: { status: "pregnant", dueDate, setAt: today } },
  ]);
  await openEdit(page);
  await openForm(page);
  await page.reload();
  await expectForm(page, pregnant, ["05", "09", "2026"]);

  await radio(page, planning).check();
  await save(page);
  await expectArrival(page, list, saved);
  expect(await stored(page)).toStrictEqual([
    { ...bare, pregnancy: { status: "planning", setAt: today } },
  ]);
  await openEdit(page);
  await openForm(page);
  await page.reload();
  await expectForm(page, planning);

  await radio(page, none).check();
  await save(page);
  await expectArrival(page, list, saved);
  expect(await stored(page)).toStrictEqual([bare]);
  await openEdit(page);
  await openForm(page);
  await page.reload();
  await expectForm(page, none);
});

test("a new due date keeps the day of the status, and a new status takes today", async ({
  page,
}) => {
  await openWith(page, { pregnancy: dueAhead });
  for (const [now, choice, typed, setAt] of [
    // Still pregnant, on the due date too.
    ["2026-03-31T18:00:00Z", pregnant, ["1", "10", "2026"], "2025-12-01"],
    ["2026-09-30T18:00:00Z", pregnant, ["2", "10", "2026"], "2025-12-01"],
    // The due date has passed.
    ["2026-10-02T18:00:00Z", pregnant, ["1", "12", "2026"], "2026-10-03"],
    ["2026-10-03T18:00:00Z", planning, undefined, "2026-10-04"],
    ["2026-10-04T18:00:00Z", planning, undefined, "2026-10-05"],
    ["2026-10-05T18:00:00Z", pregnant, ["1", "12", "2026"], "2026-10-06"],
  ] as const) {
    // oxlint-disable no-await-in-loop -- one after the other
    await page.clock.setFixedTime(now);
    await radio(page, choice).check();
    if (typed) await fillDate(page, typed);
    await save(page);
    await expectArrival(page, list, saved);
    expect(await stored(page), now).toMatchObject([{ pregnancy: { setAt } }]);
    await openEdit(page);
    await openForm(page);
    // oxlint-enable no-await-in-loop
  }
});

test.describe("a refused due date", () => {
  const incomplete = "Hãy nhập đủ ngày, tháng, năm dự sinh.";
  const notReal = "Ngày này không có thật. Hãy kiểm tra lại.";
  const outside = "Ngày dự sinh phải sau hôm nay và không quá 10 tháng nữa.";
  const badYear = "Năm cần đủ 4 chữ số, từ 1900 trở đi.";
  const [day, month, year] = ["Ngày", "Tháng", "Năm"];

  for (const [typed, wrong, error] of [
    [["", "", ""], [day, month, year], incomplete],
    [["5", " ", "2026"], [month], incomplete],
    [["5", "", ""], [month, year], incomplete],
    [["31", "9", "2026"], [day, month, year], notReal],
    [["5", "13", "2026"], [month], notReal],
    [["5", "9", "26"], [year], badYear],
    [["5", "9", "1899"], [year], badYear],
    // Today, although it is still 28 February on the device.
    [["1", "3", "2026"], [day, month, year], outside],
    [["2", "1", "2027"], [day, month, year], outside],
    [["1", "1", "2200"], [day, month, year], outside],
  ] as const) {
    test(`with ${typed.join("/")}`, async ({ page }) => {
      await openWith(page, { pregnancy: { status: "planning", setAt: today } });
      const before = await stored(page);
      await radio(page, pregnant).check();
      await fillDate(page, typed);
      await save(page);
      await expect(page.getByRole("alert")).toHaveText(error);
      await expect(box(page, wrong[0])).toBeFocused();
      await expect(page.locator('[aria-invalid="true"]')).toHaveCount(wrong.length);
      for (const name of wrong) {
        // oxlint-disable-next-line no-await-in-loop
        await expect(box(page, name)).toHaveAccessibleDescription(`Năm gồm 4 chữ số. ${error}`);
      }
      await expectForm(page, pregnant, typed);
      await expect(page).toHaveTitle(`${pregnancyForm} – VaxBook`);
      await expect(page.getByRole("status")).toHaveText("");
      expect(await stored(page)).toEqual(before);
    });
  }

  for (const [typed, dueDate] of [
    [["2", "3", "2026"], "2026-03-02"],
    [[" 1 ", "1", "2027"], "2027-01-01"],
  ] as const) {
    test(`is not one with ${dueDate}, at an end of the window`, async ({ page }) => {
      await openWith(page);
      await radio(page, pregnant).check();
      await fillDate(page, typed);
      await save(page);
      await expectArrival(page, list, saved);
      expect(await stored(page)).toMatchObject([{ pregnancy: { status: "pregnant", dueDate } }]);
    });
  }
});

test("a due date that is not shown is neither sent nor checked, and keeps its text", async ({
  page,
}) => {
  await openWith(page);
  await radio(page, pregnant).check();
  await fillDate(page, ["31", "2", "2027"]);
  await radio(page, planning).check();
  await expectForm(page, planning);
  await radio(page, pregnant).check();
  await expectForm(page, pregnant, ["31", "2", "2027"]);
  for (const [choice, pregnancy] of [
    [planning, { status: "planning", setAt: today }],
    [none, undefined],
  ] as const) {
    // oxlint-disable no-await-in-loop -- one after the other
    await radio(page, pregnant).check();
    await fillDate(page, ["31", "2", "2027"]);
    await radio(page, choice).check();
    const sent = await page
      .locator("form")
      .evaluate((form: HTMLFormElement) => [...new FormData(form).keys()]);
    expect(sent).toEqual(["status"]);
    await save(page);
    await expectArrival(page, list, saved);
    expect((await stored(page))[0]?.pregnancy).toStrictEqual(pregnancy);
    await openEdit(page);
    await pregnancyLink(page).click();
    // oxlint-enable no-await-in-loop
  }
});

test.describe("the link on the edit form", () => {
  for (const [name, members, shown] of [
    ["a blank sex and no birth date", {}, true],
    ["the female sex", { sex: "female" }, true],
    ["the male sex", { sex: "male" }, false],
    // 10 years old today in Vietnam, and tomorrow.
    ["a 10th birthday today", { birth: { precision: "day", value: "2016-03-01" } }, true],
    ["a 10th birthday tomorrow", { birth: { precision: "day", value: "2016-03-02" } }, false],
    [
      "a birth month that allows 10 years",
      { birth: { precision: "month", value: "2016-03" } },
      true,
    ],
    ["a birth month that does not", { birth: { precision: "month", value: "2016-04" } }, false],
    ["a birth year that allows 10 years", { birth: { precision: "year", value: "2016" } }, true],
    ["a birth year that does not", { birth: { precision: "year", value: "2017" } }, false],
    [
      "the female sex and a birth year that does not",
      { sex: "female", birth: { precision: "year", value: "2017" } },
      false,
    ],
    [
      "the male sex and an adult's birth year",
      { sex: "male", birth: { precision: "year", value: "1990" } },
      false,
    ],
  ] as const) {
    test(`is ${shown ? "there" : "not there"} for ${name}`, async ({ page }) => {
      await editWith(page, members);
      await expect(pregnancyLink(page)).toHaveCount(shown ? 1 : 0);
    });
  }

  for (const [name, members] of [
    ["a Male profile", { sex: "male" }],
    ["a child", { birth: { precision: "year", value: "2020" } }],
  ] as const) {
    for (const [choice, pregnancy] of [
      [pregnant, { status: "pregnant", dueDate: "2026-02-28", setAt: "2025-06-01" }],
      [planning, { status: "planning", setAt: "2020-01-01" }],
    ] as const) {
      test(`leads to a stored “${choice}” of ${name}, which can be cleared`, async ({ page }) => {
        await openWith(page, { ...members, pregnancy });
        await expectForm(page, choice, choice === pregnant ? ["28", "02", "2026"] : []);
        await radio(page, none).check();
        await save(page);
        await expectArrival(page, list, saved);
        const [profile] = await stored(page);
        expect(profile).toMatchObject(members);
        expect(profile).not.toHaveProperty("pregnancy");
        await openEdit(page);
        await expect(pregnancyLink(page)).toHaveCount(0);
      });
    }
  }
});

test("“Huỷ” saves nothing, and Back after a save does not lead to the form", async ({ page }) => {
  await openWith(page);
  await radio(page, planning).check();
  await page.getByRole("link", { name: "Huỷ" }).click();
  await expectArrival(page, editForm);
  expect((await stored(page))[0]).not.toHaveProperty("pregnancy");
  await openForm(page);
  await expectForm(page, none);
  await radio(page, planning).check();
  await save(page);
  await expectArrival(page, list, saved);
  await page.goBack();
  await expectArrival(page, editForm);
});

test("a double tap on the link or on save changes nothing beyond the one save", async ({
  page,
}) => {
  await openWith(page, { pregnancy: dueAhead });
  const before = await stored(page);
  const choice = await page.getByText(planning).boundingBox();
  if (!choice) throw new Error("the choice has no box");
  const [x, y] = [choice.x + 10, choice.y + choice.height / 2];
  await openEdit(page);
  // The link where the choice comes, so that the second tap would make it.
  await pregnancyLink(page).evaluate(
    (link: HTMLElement, [left, top]) => {
      Object.assign(link.style, {
        position: "fixed",
        left: `${left - 10}px`,
        top: `${top - 20}px`,
      });
    },
    [x, y] as const,
  );
  await page.mouse.click(x, y);
  await expect(page.getByRole("heading", { level: 1, name: pregnancyForm })).toBeVisible();
  await page.mouse.click(x, y);
  await expectForm(page, pregnant, ["05", "09", "2026"]);
  // Taps count by now, and this one is on the choice.
  await page.waitForTimeout(600);
  await page.mouse.click(x, y);
  await expectForm(page, planning);
  expect(await stored(page)).toEqual(before);

  await radio(page, pregnant).check();
  await fillDate(page, ["1", "10", "2026"]);
  await button(page, "Lưu").dblclick();
  await expect(page.getByRole("heading", { level: 1, name: pregnancyForm })).toHaveCount(0);
  await page.waitForTimeout(600);
  expect(await stored(page)).toStrictEqual([
    { ...before[0], pregnancy: { ...dueAhead, dueDate: "2026-10-01" } },
  ]);
});

test("a double tap on save does not open the dialog that deletes everything", async ({ page }) => {
  await openWith(page);
  // High enough to show the end of the list on every device.
  await page.setViewportSize({ width: page.viewportSize()?.width ?? 320, height: 1200 });
  // The list as it is after a save, with its status line.
  await save(page);
  await expectArrival(page, list, saved);
  const opener = await button(page, "Xoá toàn bộ dữ liệu trên thiết bị này").boundingBox();
  if (!opener) throw new Error("the button has no box");
  await openEdit(page);
  await openForm(page);
  await radio(page, planning).check();
  // "Lưu" where that button comes, as it does on a desktop screen with one profile.
  await button(page, "Lưu").evaluate((element: HTMLElement, { x, y }) => {
    Object.assign(element.style, { position: "fixed", left: `${x}px`, top: `${y}px` });
  }, opener);
  const [x, y] = [opener.x + 10, opener.y + 10];
  await button(page, "Lưu").click({ position: { x: 10, y: 10 } });
  await expect(page.getByRole("heading", { level: 1, name: list })).toBeVisible();
  await page.mouse.click(x, y);
  await expect(page.getByRole("dialog")).toHaveCount(0);
  // Taps count by now, and this one is on the button.
  await page.waitForTimeout(600);
  await page.mouse.click(x, y);
  await expect(page.getByRole("dialog")).toBeVisible();
});

test("the forms of the profile and of a dose keep a status that another tab saved", async ({
  page,
  context,
}) => {
  await editWith(page);
  await box(page, "Biệt danh").fill("Na");
  const dosing = await context.newPage();
  await openHistory(dosing, "Bé Na");
  await openDoseForm(dosing);

  const other = await context.newPage();
  await openEdit(other);
  await openForm(other);
  await radio(other, pregnant).check();
  await fillDate(other, ["5", "9", "2026"]);
  await save(other);
  await expectArrival(other, list, saved);
  const pregnancy = { status: "pregnant", dueDate: "2026-09-05", setAt: today };

  await dosing.bringToFront();
  await dosing.getByRole("checkbox", { name: "Ho gà" }).check();
  await radio(dosing, "Không nhớ ngày, nhưng chắc chắn đã tiêm").check();
  await save(dosing);
  await expectArrival(dosing, history, "Đã lưu mũi tiêm.");
  await page.bringToFront();
  await save(page);
  await expectArrival(page, list, "Đã lưu hồ sơ “Na”.");
  expect(await stored(page)).toMatchObject([
    { nickname: "Na", pregnancy, doses: [{ diseases: ["pertussis"] }] },
  ]);

  // And the status, from a form that was open before, keeps the dose.
  await other.bringToFront();
  await openEdit(other, "Na");
  await openForm(other);
  await openHistory(dosing, "Na");
  await openDoseForm(dosing);
  await dosing.getByRole("checkbox", { name: "Sởi" }).check();
  await radio(dosing, "Không nhớ ngày, nhưng chắc chắn đã tiêm").check();
  await save(dosing);
  await expectArrival(dosing, history, "Đã lưu mũi tiêm.");
  await radio(other, planning).check();
  await save(other);
  await expectArrival(other, list, "Đã lưu hồ sơ “Na”.");
  expect(await stored(page)).toMatchObject([
    {
      nickname: "Na",
      pregnancy: { status: "planning" },
      doses: [{ diseases: [expect.any(String)] }, { diseases: [expect.any(String)] }],
    },
  ]);
});

test("a profile that another tab deleted does not come back, and the page says so", async ({
  page,
  context,
}) => {
  await openWith(page);
  await radio(page, pregnant).check();
  await fillDate(page, ["5", "9", "2026"]);
  const other = await context.newPage();
  await openEdit(other);
  await button(other, "Xoá hồ sơ").click();
  await confirm(other.getByRole("dialog"), "Xoá hồ sơ");
  await expectArrival(other, list, "Đã xoá hồ sơ “Bé Na”.");

  await page.bringToFront();
  const gone = "Chưa lưu được vì hồ sơ này đã bị xoá.";
  await save(page);
  await expect(page.getByRole("alert")).toHaveText(gone);
  await expectForm(page, pregnant, ["5", "9", "2026"]);
  await radio(page, none).check();
  await save(page);
  await expect(page.getByRole("alert")).toHaveText(gone);
  await expect(page.getByRole("status")).toHaveText("");
  expect(await stored(page)).toEqual([]);
  await page.reload();
  await expect(page).toHaveTitle("Không tìm thấy trang – VaxBook");
});

test("a failed save keeps the form and says that it is not saved", async ({ page }) => {
  await openWith(page, { pregnancy: { status: "planning", setAt: today } });
  const before = await stored(page);
  await breakStore(page, "put");
  for (const [choice, typed] of [
    [none, []],
    [pregnant, ["5", "9", "2026"]],
  ] as const) {
    // oxlint-disable no-await-in-loop -- one after the other
    await radio(page, choice).check();
    if (choice === pregnant) await fillDate(page, typed);
    await save(page);
    await expect(page.getByRole("alert")).toHaveText(notSaved);
    await expect(page.getByRole("status")).toHaveText("");
    await expectForm(page, choice, typed);
    expect(await stored(page)).toEqual(before);
    // oxlint-enable no-await-in-loop
  }
  await repairStore(page);
  await save(page);
  await expectArrival(page, list, saved);
  expect(await stored(page)).toMatchObject([{ pregnancy: { dueDate: "2026-09-05" } }]);
});

test("a newer layout in another tab asks for a reload, and the form stays", async ({
  page,
  context,
}) => {
  await openWith(page);
  await radio(page, pregnant).check();
  await fillDate(page, ["5", "9", "2026"]);
  await openNewerLayout(context);
  await page.bringToFront();
  await save(page);
  await expect(page.getByRole("alert")).toHaveText(
    "Chưa lưu được. VaxBook đã có bản mới. Hãy tải lại trang để tiếp tục. Nội dung bạn nhập trên trang này sẽ mất khi tải lại.",
  );
  await expectForm(page, pregnant, ["5", "9", "2026"]);
});

test.describe("axe finds nothing and nothing scrolls sideways", () => {
  const nickname = "x".repeat(200);
  const states: Record<string, (page: Page) => Promise<void>> = {
    "with no status": (page) => openWith(page, { nickname }),
    "with the due date shown": (page) => openWith(page, { nickname, pregnancy: dueAhead }),
    "with errors": async (page) => {
      await openWith(page, { nickname });
      await radio(page, pregnant).check();
      await save(page);
      await expect(page.getByRole("alert")).toBeVisible();
    },
    "after a save that failed": async (page) => {
      await openWith(page, { nickname, pregnancy: dueAhead });
      await breakStore(page, "put");
      await save(page);
      await expect(page.getByRole("alert")).toBeVisible();
    },
  };
  for (const [name, reach] of Object.entries(states)) {
    test(name, async ({ page }) => {
      await reach(page);
      await page.evaluate(() => document.fonts.ready);
      await expectNoSidewaysScroll(page);
      await expectAccessible(page);
    });
  }
});
