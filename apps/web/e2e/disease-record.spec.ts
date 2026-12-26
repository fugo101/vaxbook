import { expect, type Page } from "@playwright/test";
import type { Snapshot } from "../src/contracts/ruleset.gen";
import type { GuestDeclaration, GuestDose, GuestProfile } from "../src/guest";
import { item, link, openAdvice, openBlocks, serve, storeProfile } from "./advice-pages";
import { expectAccessible, expectNoSidewaysScroll, open, test } from "./checks";
import { currentRuleSet, serveRuleSet } from "./engine-module";
import {
  addDose,
  advicePage,
  box,
  breakStore,
  button,
  confirm,
  deleteRecord,
  disclaimerPage,
  edit,
  expectArrival,
  fillDate,
  kinds,
  list,
  newDoseForm,
  notSaved,
  openNewerLayout,
  pregnancyForm,
  radio,
  recordForm,
  repairStore,
  rewrite,
  save,
  stored,
} from "./guest-pages";

// The acceptance criteria of issue #155 about the page for one disease, through
// the real binary. test/guest.test.ts has the rules of the store itself, and
// advice-records.spec.ts what the recommendations say about a record.

// The device is behind Vietnam, where it is already 26 December 2026.
test.use({ timezoneId: "America/Los_Angeles" });
test.beforeEach(({ page }) => page.clock.setFixedTime("2026-12-25T18:00:00Z"));
const today = "2026-12-26";

const child: Partial<GuestProfile> = {
  birth: { precision: "day", value: "2025-06-01" },
  historyStatus: "finished",
};
const measlesDose: GuestDose = {
  id: "d1",
  diseases: ["measles"],
  date: { precision: "day", value: "2026-03-05" },
};
const pregnancy: GuestProfile["pregnancy"] = {
  status: "pregnant",
  dueDate: "2027-05-01",
  setAt: "2026-12-01",
};
const record = (
  kind: GuestDeclaration["kind"],
  members: Partial<GuestDeclaration> = {},
): GuestDeclaration => ({
  disease: "measles",
  kind,
  createdAt: "2026-11-02",
  ...(kind === "postponedUntil" ? { until: "2027-03-01" } : {}),
  ...members,
});

const inGroup = " Bệnh này nằm trong nhóm “Đã ghi nhận” ở phần cuối trang gợi ý.";
const saved = "Đã lưu ghi nhận về Sởi.";
const deleted = "Đã xoá ghi nhận về Sởi. Gợi ý cho bệnh này tính như khi chưa ghi nhận gì.";
const oneRecord =
  "Mỗi bệnh chỉ có một ghi nhận. Ghi nhận mới thay thế ghi nhận cũ. Khi ghi nhận mới hết hạn hoặc bị xoá, ghi nhận cũ không trở lại.";
const hasBooster = "Bệnh này có thể cần mũi nhắc lại, nên không ghi được “Đã có miễn dịch”.";
const hasDose =
  "Bệnh này đã có mũi tiêm trong “Lịch sử tiêm”, nên không ghi được “Chưa tiêm mũi nào” và “Không nhớ đã tiêm hay chưa”.";
const loading = "Đang tải danh sách bệnh…";
const unavailable = "Không tải được danh sách bệnh. Dữ liệu của bạn vẫn còn trên thiết bị này.";
const notFound = "Không tìm thấy trang";
const chooseOne = "Hãy chọn một mục.";

const lines = {
  [kinds.confirmedNotVaccinated]:
    "Gợi ý tính như chưa tiêm mũi nào phòng bệnh này, nên có thể hiện là quá hạn.",
  [kinds.unknown]:
    "Mũi đến hạn trước khi ghi nhận không còn hiện là quá hạn, và các mũi sau có thể không hiện. Hãy hỏi bác sĩ, hoặc thêm mũi tiêm khi tìm được sổ tiêm.",
  [kinds.immune]: "Bệnh này không còn hiện là đến hạn hay quá hạn, cho đến khi bạn xoá ghi nhận.",
  [kinds.doctorAdvisedAgainst]:
    "Bệnh này không còn hiện là đến hạn hay quá hạn, cho đến khi bạn xoá ghi nhận.",
  [kinds.postponedUntil]:
    "Bệnh này không còn hiện là đến hạn hay quá hạn cho đến ngày đó. Khi đó VaxBook tính lại nhưng không nhắc bạn, và có thể đã quá độ tuổi tiêm. Hãy hỏi bác sĩ trước khi hoãn.",
  [kinds.declined]:
    "Bệnh này không còn hiện là đến hạn hay quá hạn, cho đến khi bạn xoá ghi nhận. VaxBook không hỏi lại. Một số vaccine có giới hạn tuổi tiêm, nên hãy hỏi bác sĩ.",
  [deleteRecord]: "Gợi ý cho bệnh này tính như khi chưa ghi nhận gì, nên có thể hiện là quá hạn.",
};
const allKinds = Object.values(kinds);

/** The form for a disease of a new profile with these members. Gives the address of the advice. */
async function openForm(page: Page, members: Partial<GuestProfile> = {}, disease = "measles") {
  const address = await openAdvice(page, { ...child, ...members });
  await open(page, `${address}/benh/${disease}`, recordForm);
  return address;
}

const blockList = (page: Page) => page.route(currentRuleSet, (route) => route.abort());

/** The choices in their order, each with its line, and the one that is made. */
async function expectChoices(page: Page, names: readonly string[], chosen?: string) {
  await expect(page.getByRole("radio")).toHaveCount(names.length);
  await expect(page.locator("label:has([type=radio])")).toHaveText([...names]);
  for (const name of names) {
    // oxlint-disable-next-line no-await-in-loop
    await expect(radio(page, name)).toBeChecked({ checked: name === chosen });
  }
}
async function expectDate(page: Page, date: readonly [string, string, string] | undefined) {
  await expect(page.getByRole("textbox")).toHaveCount(date ? 3 : 0);
  await expect(page.getByRole("group", { name: "Hoãn đến ngày" })).toHaveCount(date ? 1 : 0);
  if (!date) return;
  await expect(box(page, "Ngày")).toHaveValue(date[0]);
  await expect(box(page, "Tháng")).toHaveValue(date[1]);
  await expect(box(page, "Năm")).toHaveValue(date[2]);
}
const declarations = async (page: Page) => (await stored(page))[0]?.declarations;

test("each kind is stored as the contract has it, and survives a reload", async ({ page }) => {
  const address = await openForm(page);
  const [bare] = await stored(page);
  await expect(page.getByText("Bé Na", { exact: true })).toBeVisible();
  await expect(page.getByText("Sởi", { exact: true })).toBeVisible();
  await expectChoices(page, allKinds);
  await expect(page.getByText(oneRecord)).toHaveCount(0);
  await expectDate(page, undefined);

  const literals = [
    ["confirmedNotVaccinated", saved, {}],
    ["unknown", saved, {}],
    ["immune", saved + inGroup, {}],
    ["doctorAdvisedAgainst", saved + inGroup, {}],
    [
      "postponedUntil",
      `Đã lưu ghi nhận về Sởi: hoãn đến 01/03/2027.${inGroup}`,
      { until: "2027-03-01" },
    ],
    ["declined", saved + inGroup, {}],
  ] as const;
  for (const [kind, status, rest] of literals) {
    // oxlint-disable no-await-in-loop -- one after the other
    await radio(page, kinds[kind]).check();
    if (kind === "postponedUntil") await fillDate(page, ["1", "3", "2027"]);
    await save(page);
    await expectArrival(page, advicePage, status);
    expect(await stored(page)).toStrictEqual([
      { ...bare, declarations: [{ disease: "measles", kind, createdAt: today, ...rest }] },
    ]);
    await open(page, `${address}/benh/measles`, recordForm);
    await page.reload();
    await expectChoices(page, [...allKinds, deleteRecord], kinds[kind]);
    await expectDate(page, kind === "postponedUntil" ? ["01", "03", "2027"] : undefined);
    await expect(page.getByText(oneRecord, { exact: true })).toBeVisible();
    // oxlint-enable no-await-in-loop
  }

  await radio(page, deleteRecord).check();
  await save(page);
  await expectArrival(page, advicePage, deleted);
  expect(await stored(page)).toStrictEqual([bare]);
});

test("needs no tick of the disclaimer, and requests nothing of the engine", async ({ page }) => {
  const address = await storeProfile(page, child);
  const requested: string[] = [];
  page.on("request", (request) => requested.push(new URL(request.url()).pathname));
  await open(page, `${address}/benh/measles`, recordForm);
  await expectChoices(page, allKinds);
  await radio(page, kinds.declined).check();
  await save(page);
  await expectArrival(page, disclaimerPage, saved + inGroup);
  await page.waitForLoadState("networkidle");
  expect(requested).toContain(currentRuleSet);
  expect(requested.filter((path) => /engine/.test(path))).toEqual([]);
});

test("each choice has its line, which a screen reader tells with it", async ({ page }) => {
  await openForm(page, { declarations: [record("declined")] });
  await expectChoices(page, [...allKinds, deleteRecord], kinds.declined);
  for (const [name, line] of Object.entries(lines)) {
    // oxlint-disable-next-line no-await-in-loop
    await expect(radio(page, name)).toHaveAccessibleDescription(line);
  }
});

test("the same kind keeps its day, also with another date, and another kind takes today", async ({
  page,
}) => {
  const address = await openForm(page, { declarations: [record("postponedUntil")] });
  for (const [now, kind, until, createdAt] of [
    ["2026-12-26T18:00:00Z", "postponedUntil", ["2", "4", "2027"], "2026-11-02"],
    ["2026-12-27T18:00:00Z", "unknown", undefined, "2026-12-28"],
    ["2026-12-28T18:00:00Z", "unknown", undefined, "2026-12-28"],
    ["2026-12-29T18:00:00Z", "postponedUntil", ["2", "4", "2027"], "2026-12-30"],
  ] as const) {
    // oxlint-disable no-await-in-loop -- one after the other
    await page.clock.setFixedTime(now);
    await radio(page, kinds[kind]).check();
    if (until) await fillDate(page, until);
    await save(page);
    await expect(page.getByRole("status")).not.toHaveText("");
    expect(await declarations(page), now).toStrictEqual([
      { disease: "measles", kind, createdAt, ...(until ? { until: "2027-04-02" } : {}) },
    ]);
    await open(page, `${address}/benh/measles`, recordForm);
    // oxlint-enable no-await-in-loop
  }
});

test.describe("a refused postponement", () => {
  const incomplete = "Hãy nhập đủ ngày, tháng, năm.";
  const notReal = "Ngày này không có thật. Hãy kiểm tra lại.";
  const badYear = "Năm cần đủ 4 chữ số, từ 1900 trở đi.";
  const outside = "Ngày hoãn phải sau hôm nay và trước năm 2200.";
  const [day, month, year] = ["Ngày", "Tháng", "Năm"];

  test("says what to do, keeps what was typed and stores nothing", async ({ page }) => {
    await openForm(page, { declarations: [record("immune")] });
    const before = await stored(page);
    await radio(page, kinds.postponedUntil).check();
    for (const [typed, wrong, error] of [
      [["", "", ""], [day, month, year], incomplete],
      [["5", " ", "2027"], [month], incomplete],
      [["5", "", ""], [month, year], incomplete],
      [["31", "9", "2027"], [day, month, year], notReal],
      [["5", "13", "2027"], [month], notReal],
      [["5", "9", "27"], [year], badYear],
      // Today in Vietnam, and the day on the device.
      [["26", "12", "2026"], [day, month, year], outside],
      [["25", "12", "2026"], [day, month, year], outside],
      [["1", "1", "2200"], [day, month, year], outside],
    ] as const) {
      // oxlint-disable no-await-in-loop -- one after the other
      await fillDate(page, typed);
      await save(page);
      await expect(page.getByRole("alert")).toHaveText(error);
      await expect(box(page, wrong[0])).toBeFocused();
      await expect(page.locator('[aria-invalid="true"]')).toHaveCount(wrong.length);
      for (const name of wrong) {
        await expect(box(page, name)).toHaveAccessibleDescription(`Năm gồm 4 chữ số. ${error}`);
      }
      await expect(radio(page, kinds.postponedUntil)).toBeChecked();
      await expectDate(page, typed);
      await expect(page).toHaveTitle(`${recordForm} – VaxBook`);
      await expect(page.getByRole("status")).toHaveText("");
      expect(await stored(page)).toEqual(before);
      // oxlint-enable no-await-in-loop
    }
  });

  test("is also one whose date has passed and that is saved as it is", async ({ page }) => {
    await openForm(page, { declarations: [record("postponedUntil", { until: today })] });
    const before = await stored(page);
    await expectChoices(page, [...allKinds, deleteRecord], kinds.postponedUntil);
    await expectDate(page, ["26", "12", "2026"]);
    await save(page);
    await expect(page.getByRole("alert")).toHaveText(outside);
    expect(await stored(page)).toEqual(before);
  });

  for (const [typed, until, shown] of [
    [["27", "12", "2026"], "2026-12-27", "27/12/2026"],
    [[" 31 ", "12", "2199"], "2199-12-31", "31/12/2199"],
  ] as const) {
    test(`is not one until ${until}, and the engine takes it`, async ({ page }) => {
      await openForm(page);
      await radio(page, kinds.postponedUntil).check();
      await fillDate(page, typed);
      await save(page);
      await expectArrival(page, advicePage, `Đã lưu ghi nhận về Sởi: hoãn đến ${shown}.${inGroup}`);
      expect(await declarations(page)).toStrictEqual([
        { disease: "measles", kind: "postponedUntil", createdAt: today, until },
      ]);
      await openBlocks(page);
      await expect(item(page, "Sởi")).toContainText(`Hoãn đến ${shown}`);
    });
  }
});

test("a save with nothing chosen says so", async ({ page }) => {
  await openForm(page);
  await save(page);
  await expect(page.getByRole("alert")).toHaveText(chooseOne);
  await expect(radio(page, kinds.confirmedNotVaccinated)).toBeFocused();
  await expect(page.getByRole("radiogroup")).toHaveAttribute("aria-invalid", "true");
  await expect(page.getByRole("radiogroup")).toHaveAccessibleDescription(chooseOne);
  await expectChoices(page, allKinds);
  expect(await declarations(page)).toEqual([]);
});

test("a date that is not shown is neither sent nor checked, and keeps its text", async ({
  page,
}) => {
  await openForm(page);
  await radio(page, kinds.postponedUntil).check();
  await fillDate(page, ["31", "2", "2027"]);
  await radio(page, kinds.declined).check();
  await expectDate(page, undefined);
  await radio(page, kinds.postponedUntil).check();
  await expectDate(page, ["31", "2", "2027"]);
  await radio(page, kinds.declined).check();
  const sent = await page
    .locator("form")
    .evaluate((form: HTMLFormElement) => [...new FormData(form).keys()]);
  expect(sent).toEqual(["kind"]);
  await save(page);
  await expectArrival(page, advicePage, saved + inGroup);
  expect(await declarations(page)).toStrictEqual([
    { disease: "measles", kind: "declined", createdAt: today },
  ]);
});

test("the link on the item leads here, “Huỷ” saves nothing and Back does not lead to the form", async ({
  page,
}) => {
  await openAdvice(page, child);
  await link(page, "Ghi nhận, Sởi").click();
  await expectArrival(page, recordForm);
  await radio(page, kinds.declined).check();
  await link(page, "Huỷ").click();
  await expectArrival(page, advicePage);
  expect(await declarations(page)).toEqual([]);

  await link(page, "Ghi nhận, Sởi").click();
  await expectArrival(page, recordForm);
  await expectChoices(page, allKinds);
  await radio(page, kinds.unknown).check();
  await save(page);
  await expectArrival(page, advicePage, saved);
  await page.goBack();
  await expect(page.getByRole("heading", { level: 1 })).toHaveText(advicePage);

  await link(page, "Sửa ghi nhận, Sởi").click();
  await expectArrival(page, recordForm);
  await expect(
    page.getByText("Nếu có mũi đã tiêm mà chưa nhập, hãy thêm mũi tiêm.", { exact: true }),
  ).toBeVisible();
  // It takes no second tap of a double tap on the page before.
  await page.waitForTimeout(600);
  await link(page, "Thêm mũi tiêm").click();
  await expectArrival(page, newDoseForm);
});

test.describe("a double tap", () => {
  for (const target of ["a choice", "the link to the dose form"]) {
    test(`on the link does not press ${target}`, async ({ page }) => {
      // Tall enough to show the target without a scroll, which another page would undo.
      const { width = 0 } = page.viewportSize() ?? {};
      await page.setViewportSize({ width, height: 2000 });
      await openForm(page);
      await expectChoices(page, allKinds);
      const pressed =
        target === "a choice" ? page.getByText(kinds.declined) : link(page, "Thêm mũi tiêm");
      const bounds = await pressed.boundingBox();
      if (!bounds) throw new Error("nothing to press");
      const [x, y] = [bounds.x + 10, bounds.y + bounds.height / 2];
      // Back within the app, which keeps the list, so that the form has its choices at once.
      await link(page, "Huỷ").click();
      await expectArrival(page, advicePage);
      // The link where the target comes, so that the second tap would press it.
      await link(page, "Ghi nhận, Sởi").evaluate(
        (element: HTMLElement, [left, top]) => {
          Object.assign(element.style, {
            position: "fixed",
            left: `${left - 10}px`,
            top: `${top - 20}px`,
          });
        },
        [x, y] as const,
      );
      await page.waitForTimeout(600);
      await page.mouse.click(x, y);
      await expect(page.getByRole("heading", { level: 1 })).toHaveText(recordForm);
      await page.mouse.click(x, y);
      await page.waitForTimeout(600);
      await expect(page.getByRole("heading", { level: 1 })).toHaveText(recordForm);
      await expectChoices(page, allKinds);
      expect(await declarations(page)).toEqual([]);
      // Taps count by now, and this one is on the target.
      await page.mouse.click(x, y);
      if (target === "a choice") await expectChoices(page, allKinds, kinds.declined);
      else await expectArrival(page, newDoseForm);
    });
  }

  test("on “Lưu” with nothing chosen chooses nothing", async ({ page }) => {
    await openForm(page);
    await expectChoices(page, allKinds);
    await page.waitForTimeout(600);
    await button(page, "Lưu").click();
    // The refusal has scrolled the choices to where the finger still is.
    await expect(page.getByText(chooseOne)).toBeVisible();
    const label = page.getByText(kinds.confirmedNotVaccinated, { exact: true });
    const bounds = await label.boundingBox();
    if (!bounds) throw new Error("nothing to press");
    const [x, y] = [bounds.x + 10, bounds.y + bounds.height / 2];
    await page.mouse.click(x, y);
    await expectChoices(page, allKinds);
    await page.waitForTimeout(600);
    await page.mouse.click(x, y);
    await expectChoices(page, allKinds, kinds.confirmedNotVaccinated);
  });

  test("on “Lưu” makes the one save", async ({ page }) => {
    await openForm(page);
    await radio(page, kinds.unknown).check();
    await page.waitForTimeout(600);
    await button(page, "Lưu").dblclick();
    await expect(page.getByRole("heading", { level: 1 })).toHaveText(advicePage);
    await page.waitForTimeout(600);
    await expect(page.getByRole("heading", { level: 1 })).toHaveText(advicePage);
    await expect(page.getByRole("status")).toHaveText(saved);
    expect(await declarations(page)).toStrictEqual([
      { disease: "measles", kind: "unknown", createdAt: today },
    ]);
  });
});

test.describe("another tab", () => {
  test("that records another disease keeps both, and the last save of one counts", async ({
    page,
    context,
  }) => {
    const address = await openForm(page, { doses: [measlesDose], pregnancy });
    const other = await context.newPage();
    await open(other, `${address}/benh/hpv`, recordForm);
    await radio(other, kinds.unknown).check();
    await save(other);
    await expect(other.getByRole("status")).toHaveText("Đã lưu ghi nhận về HPV.");
    await page.bringToFront();
    await radio(page, kinds.declined).check();
    await save(page);
    await expect(page.getByRole("status")).toHaveText(saved + inGroup);
    const hpv = { disease: "hpv", kind: "unknown", createdAt: today };
    const measles = { disease: "measles", kind: "declined", createdAt: today };
    expect(await stored(page)).toMatchObject([
      { doses: [measlesDose], pregnancy, declarations: [hpv, measles] },
    ]);

    // The forms of the pregnancy and of a dose keep the records.
    await open(page, `${address}/mang-thai`, pregnancyForm);
    await radio(page, "Dự định mang thai").check();
    await save(page);
    await expectArrival(page, advicePage, "Đã lưu hồ sơ “Bé Na”.");
    await addDose(page, "Bé Na");
    const [profile] = await stored(page);
    expect(profile?.doses).toHaveLength(2);
    expect(profile).toMatchObject({
      pregnancy: { status: "planning" },
      declarations: [hpv, measles],
    });
  });

  test("that adds a dose stops a new “Không nhớ”", async ({ page, context }) => {
    await openForm(page);
    await radio(page, kinds.unknown).check();
    const other = await context.newPage();
    await other.goto("/");
    await rewrite(other, { doses: [measlesDose] });
    await page.bringToFront();
    await save(page);
    await expect(page.getByRole("alert")).toHaveText(
      "Chưa lưu được vì bệnh này đã có mũi tiêm trong “Lịch sử tiêm”.",
    );
    await expect(radio(page, kinds.unknown)).toBeChecked();
    expect(await declarations(page)).toEqual([]);
  });

  test("that deletes the profile: it does not come back, and the page says so", async ({
    page,
    context,
  }) => {
    await openForm(page, { declarations: [record("immune")] });
    const other = await context.newPage();
    await open(other, "/ho-so", list);
    await edit(other, "Bé Na").click();
    await button(other, "Xoá hồ sơ").click();
    await confirm(other.getByRole("dialog"), "Xoá hồ sơ");
    await expectArrival(other, list, "Đã xoá hồ sơ “Bé Na”.");
    await page.bringToFront();
    for (const name of [kinds.declined, deleteRecord]) {
      // oxlint-disable no-await-in-loop -- one after the other
      await radio(page, name).check();
      await save(page);
      await expect(page.getByRole("alert")).toHaveText("Chưa lưu được vì hồ sơ này đã bị xoá.");
      await expect(radio(page, name)).toBeChecked();
      await expect(page.getByRole("status")).toHaveText("");
      // oxlint-enable no-await-in-loop
    }
    expect(await stored(page)).toEqual([]);
    await page.reload();
    await expect(page).toHaveTitle(`${notFound} – VaxBook`);
  });

  test("with a newer layout asks for a reload, and the form stays", async ({ page, context }) => {
    await openForm(page);
    await radio(page, kinds.postponedUntil).check();
    await fillDate(page, ["5", "9", "2027"]);
    await openNewerLayout(context);
    await page.bringToFront();
    await save(page);
    await expect(page.getByRole("alert")).toHaveText(
      "Chưa lưu được. VaxBook đã có bản mới. Hãy tải lại trang để tiếp tục. Nội dung bạn nhập trên trang này sẽ mất khi tải lại.",
    );
    await expectDate(page, ["5", "9", "2027"]);
  });
});

test("a failed save keeps the form and says that it is not saved", async ({ page }) => {
  await openForm(page, { declarations: [record("immune")] });
  const before = await stored(page);
  await breakStore(page, "put");
  for (const name of [deleteRecord, kinds.postponedUntil]) {
    // oxlint-disable no-await-in-loop -- one after the other
    await radio(page, name).check();
    if (name === kinds.postponedUntil) await fillDate(page, ["1", "3", "2027"]);
    await save(page);
    await expect(page.getByRole("alert")).toHaveText(notSaved);
    await expect(radio(page, name)).toBeChecked();
    expect(await stored(page)).toEqual(before);
    // oxlint-enable no-await-in-loop
  }
  await expectDate(page, ["1", "3", "2027"]);
  await repairStore(page);
  await save(page);
  await expectArrival(page, advicePage, `Đã lưu ghi nhận về Sởi: hoãn đến 01/03/2027.${inGroup}`);
  expect(await declarations(page)).toStrictEqual([record("postponedUntil", { createdAt: today })]);
});

test.describe("without the list of diseases", () => {
  test.use({ requestsFail: true });
  test("a stored record can be deleted and its date changed, and nothing else recorded", async ({
    page,
  }) => {
    const address = await openForm(page, { declarations: [record("postponedUntil")] });
    await blockList(page);
    await open(page, `${address}/benh/measles`, recordForm);
    await expect(page.getByRole("alert")).toHaveText(unavailable);
    await expect(page.getByText("Sởi", { exact: true })).toHaveCount(0);
    await expectChoices(page, [kinds.postponedUntil, deleteRecord], kinds.postponedUntil);
    await expect(page.getByText(oneRecord, { exact: true })).toBeVisible();
    // What a new date and a deletion can do is said without the disease too.
    await expect(radio(page, kinds.postponedUntil)).toHaveAccessibleDescription(
      lines[kinds.postponedUntil],
    );
    await expect(radio(page, deleteRecord)).toHaveAccessibleDescription(lines[deleteRecord]);
    await fillDate(page, ["1", "4", "2027"]);
    await save(page);
    await expect(page.getByRole("status")).toHaveText("Đã lưu ghi nhận.");
    await expect(page).toHaveTitle(`${advicePage} – VaxBook`);
    expect(await declarations(page)).toStrictEqual([
      record("postponedUntil", { until: "2027-04-01" }),
    ]);

    await open(page, `${address}/benh/measles`, recordForm);
    await radio(page, deleteRecord).check();
    await save(page);
    await expect(page.getByRole("status")).toHaveText("Đã xoá ghi nhận.");
    expect(await declarations(page)).toEqual([]);
  });

  test("a new record cannot be made until “Thử lại” brings the choices", async ({ page }) => {
    const address = await openForm(page);
    await blockList(page);
    await open(page, `${address}/benh/measles`, recordForm);
    await expect(page.getByRole("alert")).toHaveText(unavailable);
    await expect(page.getByRole("radio")).toHaveCount(0);
    await expect(button(page, "Lưu")).toHaveCount(0);
    await expect(link(page, "Huỷ")).toBeVisible();
    await page.unroute(currentRuleSet);
    await page.waitForTimeout(600);
    await button(page, "Thử lại").click();
    await expectChoices(page, allKinds);
    await expect(page.getByText("Sởi", { exact: true })).toBeVisible();
    await expect(page.getByRole("alert")).toHaveCount(0);
    await expect(page.getByRole("heading", { level: 1 })).toHaveText(recordForm);
    await radio(page, kinds.unknown).check();
    await save(page);
    await expectArrival(page, advicePage, saved);
  });

  test("a double tap on “Thử lại” does not leave the form or choose", async ({ page }) => {
    const address = await openForm(page);
    await blockList(page);
    await open(page, `${address}/benh/measles`, recordForm);
    await expect(page.getByRole("alert")).toHaveText(unavailable);
    await page.unroute(currentRuleSet);
    const held = Promise.withResolvers<void>();
    await page.route(currentRuleSet, async (route) => {
      await held.promise;
      await route.continue();
    });
    await page.waitForTimeout(600);
    await button(page, "Thử lại").click();
    await expect(page.getByText(loading)).toBeVisible();
    const cancel = await link(page, "Huỷ").boundingBox();
    if (!cancel) throw new Error("nothing to press");
    await page.mouse.click(cancel.x + 10, cancel.y + cancel.height / 2);
    await page.waitForTimeout(600);
    await expect(page.getByRole("heading", { level: 1 })).toHaveText(recordForm);

    held.resolve();
    await expectChoices(page, allKinds);
    const choice = await page
      .getByText(kinds.confirmedNotVaccinated, { exact: true })
      .boundingBox();
    if (!choice) throw new Error("nothing to press");
    const [x, y] = [choice.x + 10, choice.y + choice.height / 2];
    await page.mouse.click(x, y);
    await expectChoices(page, allKinds);
    await page.waitForTimeout(600);
    await page.mouse.click(x, y);
    await expectChoices(page, allKinds, kinds.confirmedNotVaccinated);
  });

  test("“Thử lại” keeps what was typed and chosen", async ({ page }) => {
    const address = await openForm(page, { declarations: [record("postponedUntil")] });
    await blockList(page);
    await open(page, `${address}/benh/measles`, recordForm);
    await fillDate(page, ["7", "8", "2027"]);
    await page.unroute(currentRuleSet);
    await button(page, "Thử lại").click();
    await expectChoices(page, [...allKinds, deleteRecord], kinds.postponedUntil);
    await expectDate(page, ["7", "8", "2027"]);
  });
});

test("the stored record does not wait for the list", async ({ page }) => {
  const address = await openForm(page, { declarations: [record("declined")] });
  const held = Promise.withResolvers<void>();
  await page.route(currentRuleSet, async (route) => {
    await held.promise;
    await route.continue();
  });
  await open(page, `${address}/benh/measles`, recordForm);
  await expect(page.getByText(loading)).toBeVisible();
  await expectChoices(page, [kinds.declined, deleteRecord], kinds.declined);
  // What it does depends on the disease.
  await expect(radio(page, kinds.declined)).toHaveAccessibleDescription("");
  held.resolve();
  await expectChoices(page, [...allKinds, deleteRecord], kinds.declined);
  await expect(page.getByText(loading)).toHaveCount(0);
});

test.describe("which choices there are", () => {
  test("with a dose, no history record, and the page says why", async ({ page }) => {
    const address = await openForm(page, { doses: [measlesDose] });
    const { immune, doctorAdvisedAgainst, postponedUntil, declined, unknown } = kinds;
    const offered = [immune, doctorAdvisedAgainst, postponedUntil, declined];
    await expectChoices(page, offered);
    await expect(page.getByText(hasDose, { exact: true })).toBeVisible();
    await expect(page.getByText(hasBooster)).toHaveCount(0);

    // A stored one is shown without its line, can be saved again and deleted.
    await rewrite(page, { declarations: [record("unknown")] });
    await open(page, `${address}/benh/measles`, recordForm);
    await expectChoices(page, [unknown, ...offered, deleteRecord], unknown);
    await expect(radio(page, unknown)).toHaveAccessibleDescription("");
    await expect(page.getByText(hasDose, { exact: true })).toBeVisible();
    await save(page);
    await expectArrival(page, advicePage, saved);
    expect(await declarations(page)).toStrictEqual([record("unknown")]);
    await open(page, `${address}/benh/measles`, recordForm);
    await radio(page, deleteRecord).check();
    await save(page);
    await expectArrival(page, advicePage, deleted);
    expect(await declarations(page)).toEqual([]);
  });

  test("with a booster rule, no immune record, and a stored one names no group", async ({
    page,
  }) => {
    await serve(page, "illustrative-boosters");
    const address = await openForm(page, { doses: [], declarations: [] }, "tetanus");
    const without = allKinds.filter((name) => name !== kinds.immune);
    await expectChoices(page, without);
    await expect(page.getByText(hasBooster, { exact: true })).toBeVisible();

    await rewrite(page, {
      declarations: [record("immune", { disease: "tetanus" })],
      doses: [{ ...measlesDose, diseases: ["tetanus"] }],
    });
    await open(page, `${address}/benh/tetanus`, recordForm);
    await expectChoices(page, [kinds.immune, ...without.slice(2), deleteRecord], kinds.immune);
    await expect(page.getByText(hasBooster, { exact: true })).toBeVisible();
    await expect(page.getByText(hasDose, { exact: true })).toBeVisible();
    await save(page);
    await expectArrival(page, advicePage, "Đã lưu ghi nhận về Uốn ván.");
  });

  test("an information-only disease has only its stored record", async ({ page }) => {
    await serve(page, "illustrative-history");
    const infoOnly = "VaxBook không tính lịch cho bệnh này, nên không ghi thêm được gì.";
    const address = await openForm(
      page,
      { declarations: [record("declined", { disease: "rabies" })] },
      "rabies",
    );
    await expect(page.getByText("Dại", { exact: true })).toBeVisible();
    await expectChoices(page, [kinds.declined, deleteRecord], kinds.declined);
    await expect(page.getByText(infoOnly, { exact: true })).toBeVisible();
    await expect(radio(page, deleteRecord)).toHaveAccessibleDescription("");
    await save(page);
    await expectArrival(page, advicePage, "Đã lưu ghi nhận về Dại.");
    await openBlocks(page);
    await link(page, "Sửa ghi nhận, Dại").click();
    await expectArrival(page, recordForm);
    await radio(page, deleteRecord).check();
    await save(page);
    await expectArrival(page, advicePage, "Đã xoá ghi nhận về Dại.");
    expect(await declarations(page)).toEqual([]);
    await openBlocks(page);
    await expect(item(page, "Dại")).toBeVisible();
    await expect(item(page, "Dại").getByRole("link")).toHaveCount(0);

    await page.goto(`${address}/benh/rabies`);
    await expect(page).toHaveTitle(`${notFound} – VaxBook`);
  });

  test("a disease that the rule set lacks has a page only with a stored record", async ({
    page,
  }) => {
    const gone = record("doctorAdvisedAgainst", { disease: "gone" });
    const address = await openForm(page, { declarations: [gone] }, "gone");
    await expect(page.getByText("Không còn trong danh mục", { exact: true })).toBeVisible();
    await expect(
      page.getByText("Ghi nhận này không được dùng cho gợi ý nào.", { exact: true }),
    ).toBeVisible();
    await expectChoices(
      page,
      [kinds.doctorAdvisedAgainst, deleteRecord],
      kinds.doctorAdvisedAgainst,
    );
    await expect(radio(page, deleteRecord)).toHaveAccessibleDescription("");
    await save(page);
    await expectArrival(page, advicePage, "Đã lưu ghi nhận.");
    expect(await declarations(page)).toStrictEqual([gone]);
    await open(page, `${address}/benh/gone`, recordForm);
    await radio(page, deleteRecord).check();
    await save(page);
    await expectArrival(page, advicePage, "Đã xoá ghi nhận.");
    expect(await declarations(page)).toEqual([]);

    // The address is text from anywhere. `constructor` is a member of every object.
    for (const disease of ["gone", "constructor", "%3Cimg%20src=x%3E", "a%2Fb", "MEASLES"]) {
      // oxlint-disable no-await-in-loop -- one after the other
      await page.goto(`${address}/benh/${disease}`);
      await expect(page.getByRole("heading", { level: 1, name: notFound })).toBeVisible();
      await expect(page).toHaveTitle(`${notFound} – VaxBook`);
      // oxlint-enable no-await-in-loop
    }
    expect(await declarations(page)).toEqual([]);
  });
});

test.describe("axe finds nothing and nothing scrolls sideways", () => {
  const nickname = "x".repeat(200);
  // 90 letters without a space.
  const name = `B${"dài".repeat(30)}`.slice(0, 90);
  const longName: Snapshot = {
    version: "long-name",
    diseases: [{ id: "measles", name }],
    series: [
      {
        id: "s",
        disease: "measles",
        stage: "childhood",
        plans: [{ id: "main", doses: [{ recommended: { from: "birth", offset: "P9M" } }] }],
      },
    ],
    rules: [
      {
        id: "b",
        kind: "booster",
        disease: "measles",
        afterSeries: "s",
        every: "P10Y",
        minInterval: "P5Y",
      },
    ],
  };
  const states: Record<string, (page: Page) => Promise<unknown>> = {
    "with nothing stored": async (page) => {
      await openForm(page, { nickname });
      await expectChoices(page, allKinds);
    },
    "with a stored record and every reason": async (page) => {
      await serveRuleSet(page, longName.version, JSON.stringify(longName));
      await openForm(page, {
        nickname,
        doses: [measlesDose],
        declarations: [record("immune")],
      });
      await expect(page.getByText(name, { exact: true })).toBeVisible();
      await expect(page.getByText(hasBooster, { exact: true })).toBeVisible();
      await expect(page.getByText(hasDose, { exact: true })).toBeVisible();
    },
    "with the date shown": async (page) => {
      await openForm(page, { nickname, declarations: [record("postponedUntil")] });
      await expectChoices(page, [...allKinds, deleteRecord], kinds.postponedUntil);
      await expectDate(page, ["01", "03", "2027"]);
    },
    "with the date shown and text at 200%": async (page) => {
      await openForm(page, { nickname, declarations: [record("postponedUntil")] });
      await expectChoices(page, [...allKinds, deleteRecord], kinds.postponedUntil);
      await page.evaluate(() => document.documentElement.style.setProperty("font-size", "200%"));
    },
    "with nothing chosen": async (page) => {
      await openForm(page, { nickname });
      await save(page);
      await expect(page.getByRole("alert")).toHaveText(chooseOne);
    },
    "with a wrong date": async (page) => {
      await openForm(page, { nickname });
      await radio(page, kinds.postponedUntil).check();
      await save(page);
      await expect(page.getByRole("alert")).toHaveText("Hãy nhập đủ ngày, tháng, năm.");
    },
    "after a save that failed": async (page) => {
      await openForm(page, { nickname, declarations: [record("declined")] });
      await breakStore(page, "put");
      await save(page);
      await expect(page.getByRole("alert")).toHaveText(notSaved);
    },
  };
  for (const [state, reach] of Object.entries(states)) {
    test(state, async ({ page }) => {
      await reach(page);
      await expectNoSidewaysScroll(page);
      await expectAccessible(page);
    });
  }

  test.describe("without the list", () => {
    test.use({ requestsFail: true });
    for (const [state, own] of [
      ["and with a stored record", [record("postponedUntil")]],
      ["and with nothing stored", []],
    ] as const) {
      test(state, async ({ page }) => {
        const address = await openForm(page, { nickname, declarations: [...own] });
        await blockList(page);
        await open(page, `${address}/benh/measles`, recordForm);
        await expect(page.getByRole("alert")).toHaveText(unavailable);
        await expectNoSidewaysScroll(page);
        await expectAccessible(page);
      });
    }
  });
});
