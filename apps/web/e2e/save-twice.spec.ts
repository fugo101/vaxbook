import { expect, type Page } from "@playwright/test";
import { christmas, link } from "./advice-pages";
import { open, test } from "./checks";
import {
  advicePage,
  box,
  breakStore,
  button,
  editDoseForm,
  elsewhere,
  expectArrival,
  history,
  holdStore,
  kinds,
  middle,
  newDoseForm,
  notSaved,
  radio,
  recordForm,
  repairStore,
  rewrite,
  save,
  stored,
} from "./guest-pages";
import {
  addTo,
  allButOne,
  child,
  dose,
  early,
  engineReady,
  expectSaved,
  fillDose,
  finish,
  goTo,
  lastDose,
  left,
  leftState,
  openSaving,
  pertussis,
  saved,
  status,
  stays,
  warned,
} from "./save-pages";

// The acceptance criteria of issue #157 about two tabs, a save that fails and a
// second submit, through the real binary and the real engine.

// The device is behind Vietnam.
test.use({ timezoneId: "America/Los_Angeles" });
test.beforeEach(({ page }) => page.clock.setFixedTime(christmas));

const doses = async (page: Page) => (await stored(page))[0]?.doses;

test("two tabs that each save a dose keep both, and the last one decides with both", async ({
  page,
  context,
}) => {
  const address = await openSaving(page, { doses: pertussis });
  const other = await context.newPage();
  await open(other, `${address}/mui-tiem/moi`, newDoseForm);
  await engineReady(other);
  await fillDose(page, lastDose);
  await fillDose(other, { diseases: ["Sởi"], date: "05/03/2026" });
  await save(other);
  await expectSaved(other);
  expect(await status(page)).toEqual(stays);
  await save(page);
  await expectSaved(page, saved, leftState);
  expect(await status(page)).toEqual(left);
  expect(await doses(page)).toHaveLength(5);
});

test("the status that another tab has chosen meanwhile counts, with its day", async ({ page }) => {
  await openSaving(page, { doses: allButOne });
  await fillDose(page, lastDose);
  await elsewhere(page, { historyStatus: "forgotChildhood", historyStatusAt: "2026-12-24" });
  await save(page);
  await expectSaved(page);
  expect(await status(page)).toEqual(["forgotChildhood", "2026-12-24"]);
  expect(await doses(page)).toHaveLength(5);

  // The third dose against pertussis was due after the first day, so it is overdue
  // and not pending. Before the second day it is only not entered.
  const address = new URL(page.url()).pathname.replace("/mui-tiem", "");
  const some = [...pertussis.slice(0, 2), dose(4, "measles", "2026-03-05")];
  await addTo(page, address, { doses: some, historyStatusAt: "2025-07-15" }, lastDose);
  await expectSaved(page, saved, leftState);
  await rewrite(page, { ...child, doses: some, historyStatusAt: "2025-07-15" });
  await goTo(page, `${address}/mui-tiem/moi`, newDoseForm);
  await fillDose(page, lastDose);
  await elsewhere(page, { historyStatusAt: "2026-12-25" });
  await save(page);
  await expectSaved(page);
  expect(await status(page)).toEqual(["notFinished", "2026-12-25"]);
});

test("a save that fails changes nothing, and the form then saves", async ({ page }) => {
  await openSaving(page, { doses: allButOne });
  await fillDose(page, lastDose);
  const before = await stored(page);
  await breakStore(page, "put");
  await save(page);
  await expect(page.getByRole("alert")).toHaveText(notSaved);
  await expect(page.getByRole("status")).toHaveText("");
  expect(await stored(page)).toEqual(before);
  await repairStore(page);
  await save(page);
  await expectSaved(page, saved, leftState);
  expect(await status(page)).toEqual(left);
});

const presses: Record<string, (page: Page) => Promise<void>> = {
  "double tap": async (page) => {
    await page.waitForTimeout(600);
    const [x, y] = await middle(button(page, "Lưu"));
    await page.mouse.dblclick(x, y);
  },
  "double Enter": async (page) => {
    await box(page, "Số lô").focus();
    await page.keyboard.press("Enter");
    await page.keyboard.press("Enter");
  },
  "second submit in the same moment": (page) =>
    page
      .locator("form[method=post]")
      .first()
      .evaluate((form: HTMLFormElement) => {
        form.requestSubmit();
        form.requestSubmit();
      }),
};
for (const [name, press] of Object.entries(presses)) {
  test(`a ${name} on “Lưu” saves once and leaves what it told`, async ({ page }) => {
    test.slow();
    const address = await openSaving(page);
    const wrong = dose(9, "pertussis", "2025-08-01");
    for (const slow of [false, true]) {
      for (const [before, path, date, lines] of [
        [allButOne, "moi", "05/12/2026", [saved, leftState]],
        [[], "moi", "10/06/2025", warned(`Sởi — ${early("10/06/2025")}`)],
        [[wrong], wrong.id, "10/06/2025", warned(`Ho gà — ${early("10/06/2025")}`)],
      ] as const) {
        // oxlint-disable no-await-in-loop -- one after the other
        await rewrite(page, { ...child, doses: [...before] });
        const isNew = path === "moi";
        await goTo(page, `${address}/mui-tiem/${path}`, isNew ? newDoseForm : editDoseForm);
        await engineReady(page);
        await fillDose(page, { diseases: isNew ? ["Sởi"] : [], date });
        const release = slow ? await holdStore(page) : undefined;
        await press(page);
        if (release) {
          await page.waitForTimeout(200);
          await expect(button(page, "Lưu")).toBeVisible();
          await release();
        }
        await expectSaved(page, ...lines);
        await page.waitForTimeout(300);
        await expectSaved(page, ...lines);
        expect(await doses(page)).toHaveLength(before.length + (isNew ? 1 : 0));
        expect(await status(page)).toEqual(lines[1] === leftState ? left : stays);
        // oxlint-enable no-await-in-loop
      }
    }
  });
}

test("a form that Back and Forward broke off saves again", async ({ page }) => {
  const stored3 = pertussis[2];
  const address = await openSaving(page, { doses: pertussis });
  await goTo(page, `${address}/mui-tiem`, history);
  await goTo(page, `${address}/mui-tiem/${stored3?.id}`, editDoseForm);
  await engineReady(page);
  const release = await holdStore(page);
  await save(page);
  // Forward before Back is done would only cancel it, and the save would go through.
  await page.evaluate(
    () =>
      new Promise<void>((resolve) => {
        const forward = () => {
          window.history.forward();
          resolve();
        };
        window.addEventListener("popstate", forward, { once: true });
        window.history.back();
      }),
  );
  await release();
  await page.waitForTimeout(600);
  await expect(page.getByRole("heading", { level: 1 })).toHaveText(editDoseForm);
  await box(page, "Số lô").fill("A1");
  await save(page);
  await expectSaved(page);
  expect((await doses(page))?.[2]?.lot).toBe("A1");
});

test("a form that is left while it saves tells nothing on a later page, and ends no state", async ({
  page,
}) => {
  const address = await openSaving(page);
  for (const [before, entry] of [
    [[], { diseases: ["Ho gà"], date: "10/06/2025" }],
    [allButOne, lastDose],
  ] as const) {
    // oxlint-disable no-await-in-loop -- one after the other
    await rewrite(page, { ...child, doses: [...before] });
    await goTo(page, `${address}/mui-tiem/moi`, newDoseForm);
    await fillDose(page, { ...entry, diseases: [...entry.diseases] });
    const release = await holdStore(page);
    await save(page);
    await link(page, "Huỷ").click();
    await release();
    await expectArrival(page, history);
    await expect.poll(async () => (await doses(page))?.length).toBe(before.length + 1);
    expect(await status(page)).toEqual(stays);
    await link(page, "Thêm mũi tiêm").click();
    await expectArrival(page, newDoseForm);
    // oxlint-enable no-await-in-loop
  }

  await rewrite(page, { ...child, doses: pertussis });
  await goTo(page, `${address}/benh/measles`, recordForm);
  await radio(page, kinds.unknown).check();
  const release = await holdStore(page);
  await save(page);
  await link(page, "Huỷ").click();
  await release();
  await expectArrival(page, advicePage);
  await expect.poll(async () => (await stored(page))[0]?.declarations).toHaveLength(1);
  expect(await status(page)).toEqual(stays);
  await link(page, "Lịch sử tiêm").click();
  await expectArrival(page, history);
});

test("a double tap on “Tôi đã nhập xong” stays on the page, which then takes taps again", async ({
  page,
}) => {
  await openSaving(page);
  await link(page, "Huỷ").click();
  await expectArrival(page, history);
  await page.waitForTimeout(600);
  const [x, y] = await middle(button(page, finish));
  await page.mouse.dblclick(x, y);
  await expectArrival(page, history, "Đã lưu hồ sơ “Bé Na”.");
  // As the second tap, when it comes after the change.
  const back = link(page, "Về danh sách hồ sơ");
  const place = await middle(back);
  await page.mouse.click(...place);
  await page.mouse.click(x, y);
  await page.waitForTimeout(600);
  await expect(page.getByRole("heading", { level: 1 })).toHaveText(history);
  await expect(page.getByRole("status")).toHaveText("Đã lưu hồ sơ “Bé Na”.");
  expect(await status(page)).toEqual(left);
  await page.mouse.click(...place);
  await expect(page.getByRole("heading", { level: 1 })).toHaveText("Hồ sơ tiêm chủng");
});
