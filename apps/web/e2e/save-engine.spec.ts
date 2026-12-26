import { expect, type Page } from "@playwright/test";
import type { GuestProfile } from "../src/guest";
import { christmas, storeAcceptance, storeProfile } from "./advice-pages";
import { open, test } from "./checks";
import { currentRuleSet, engineFile, engineModule } from "./engine-module";
import {
  button,
  confirm,
  disclaimerPage,
  editDoseForm,
  expectArrival,
  kinds,
  list,
  newDoseForm,
  radio,
  recordForm,
  rewrite,
  save,
  stored,
} from "./guest-pages";
import {
  addTo,
  allButOne,
  child,
  early,
  engineDay,
  engineReady,
  type Entry,
  expectSaved,
  expectTold,
  fillDose,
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

// The acceptance criteria of issue #157 about a save without an engine: before the
// disclaimer is accepted, without a network, on another day and when a call of the
// engine breaks off. Through the real binary and the real engine.

// The device is behind Vietnam.
test.use({ timezoneId: "America/Los_Angeles" });
test.beforeEach(({ page }) => page.clock.setFixedTime(christmas));

const tooEarly: Entry = { diseases: ["Ho gà"], date: "10/06/2025" };

/** What the page has requested of the engine, which is not the rule set. */
function watchEngine(page: Page) {
  const requested: string[] = [];
  page.on("request", (request) => {
    const { pathname } = new URL(request.url());
    if (pathname.includes("engine")) requested.push(pathname);
  });
  return requested;
}

/** The last dose of a child and a dose that is too early are each stored, and nothing more is told. */
async function expectPlainSaves(page: Page, address: string, reach?: () => Promise<unknown>) {
  for (const [doses, entry] of [
    [allButOne, lastDose],
    [[], tooEarly],
  ] as const) {
    // oxlint-disable no-await-in-loop -- one after the other
    await rewrite(page, { ...child, doses: [...doses] });
    await goTo(page, `${address}/mui-tiem/moi`, newDoseForm);
    await reach?.();
    await fillDose(page, entry);
    await save(page);
    await expectSaved(page);
    expect(await status(page)).toEqual(stays);
    expect((await stored(page))[0]?.doses).toHaveLength(doses.length + 1);
    // oxlint-enable no-await-in-loop
  }
}

test("before the tick nothing of the engine is requested, and a save says what it says today", async ({
  page,
}) => {
  const requested = watchEngine(page);
  const address = await storeProfile(page, child);
  await expectPlainSaves(page, address);
  const doses = (await stored(page))[0]?.doses ?? [];
  await goTo(page, `${address}/mui-tiem/${doses[0]?.id}`, editDoseForm);
  await rewrite(page, { ...child, doses: pertussis });
  await goTo(page, `${address}/benh/measles`, recordForm);
  await radio(page, kinds.unknown).check();
  await save(page);
  await expectTold(page, disclaimerPage, ["Đã lưu ghi nhận về Sởi."]);
  expect(await status(page)).toEqual(stays);
  await page.waitForLoadState("networkidle");
  expect(requested).toEqual([]);
});

test("after “Xoá toàn bộ” a tab whose engine is loaded gives no warning and no exit", async ({
  page,
}) => {
  await openSaving(page, { doses: allButOne });
  await goTo(page, "/ho-so", list);
  await button(page, "Xoá toàn bộ dữ liệu trên thiết bị này").click();
  await confirm(page.getByRole("dialog"), "Xoá toàn bộ");
  await expectArrival(page, "VaxBook", "Đã xoá toàn bộ dữ liệu trên thiết bị này.");

  await goTo(page, "/ho-so/moi?cho=nguoi-than", "Thêm người thân");
  await page.getByLabel("Biệt danh").fill("Bé Na");
  await radio(page, "Không nhập").check();
  await radio(page, "Chưa tiêm mũi nào").check();
  await save(page);
  await expectArrival(page, list, "Đã lưu hồ sơ “Bé Na”.");
  const [profile] = await stored(page);
  await expectPlainSaves(page, `/ho-so/${profile?.id}`);
  // It is still there, and the tick is what was missing.
  expect(await engineDay(page)).toBe("2026-12-25");
  await storeAcceptance(page, "1");
  await addTo(page, `/ho-so/${profile?.id}`, { doses: allButOne }, lastDose);
  await expectSaved(page, saved, leftState);
});

test("after the tick the dose form and the page for one disease request the engine", async ({
  page,
}) => {
  const address = await storeProfile(page, { ...child, doses: pertussis });
  await storeAcceptance(page, "1");
  const requested = watchEngine(page);
  for (const [path, heading] of [
    ["mui-tiem/moi", newDoseForm],
    [`mui-tiem/${pertussis[0]?.id}`, editDoseForm],
    ["benh/measles", recordForm],
  ] as const) {
    // oxlint-disable no-await-in-loop -- one after the other
    requested.length = 0;
    await open(page, `${address}/${path}`, heading);
    await engineReady(page);
    expect([...new Set(requested)].toSorted()).toEqual([engineModule, engineFile].toSorted());
    // Not a word about it.
    await expect(page.getByRole("status")).toHaveText("");
    await expect(page.getByText(/gợi ý/)).toHaveCount(0);
    // oxlint-enable no-await-in-loop
  }
});

/** A profile on a device that has accepted, and a page that has the names of the diseases. */
async function openWithNames(page: Page) {
  const address = await storeProfile(page, child);
  await open(page, `${address}/mui-tiem/moi`, newDoseForm);
  await expect(page.getByRole("checkbox")).toHaveCount(3);
  await storeAcceptance(page, "1");
  return address;
}

test.describe("a save stores the same and does not wait", () => {
  test.use({ requestsFail: true });

  for (const [name, path] of [
    ["the code", engineModule],
    ["the engine", engineFile],
    ["the rule set", currentRuleSet],
  ] as const) {
    test(`without ${name}`, async ({ page }) => {
      const address = await openWithNames(page);
      await page.route(path, (route) => route.abort("internetdisconnected"));
      const failed = () =>
        page.waitForEvent("requestfailed", (request) => request.url().endsWith(path));
      const [, request] = await Promise.all([expectPlainSaves(page, address), failed()]);
      expect(request.url()).toContain(path);
      await expect(page.getByRole("alert")).toHaveCount(0);
      // An import that failed stays so until the page is loaded again.
      if (path === engineModule) return;
      await page.unroute(path);
      await addTo(page, address, { doses: [] }, tooEarly);
      await expectSaved(page, ...warned(`Ho gà — ${early("10/06/2025")}`));
    });
  }

  test("while the engine loads, which then changes nothing", async ({ page }) => {
    const address = await openWithNames(page);
    const { promise, resolve } = Promise.withResolvers<void>();
    await page.route(engineFile, async (route) => {
      await promise;
      await route.continue();
    });
    await expectPlainSaves(page, address);
    await rewrite(page, { ...child, doses: allButOne });
    await goTo(page, `${address}/mui-tiem/moi`, newDoseForm);
    await fillDose(page, lastDose);
    await save(page);
    await expectSaved(page);
    resolve();
    await engineReady(page);
    await page.waitForTimeout(300);
    await expectSaved(page);
    expect(await status(page)).toEqual(stays);
  });

  test("with the engine of the day before", async ({ page }) => {
    const address = await openSaving(page);
    await fillDose(page, tooEarly);
    // The form was open over midnight.
    await page.clock.setFixedTime("2026-12-25T17:00:00Z");
    await save(page);
    await expectSaved(page);
    await page.route(currentRuleSet, (route) => route.abort("internetdisconnected"));
    await expectPlainSaves(page, address);
    expect(await engineDay(page)).toBe("2026-12-25");
  });
});

test("a call of the engine that breaks off, in any evaluation, leaves the save alone", async ({
  page,
}) => {
  test.slow();
  await page.addInitScript(() => {
    // The page takes the function that each Go program sets.
    let evaluate: unknown;
    Object.defineProperty(globalThis, "vaxbookEvaluate", {
      get: () => evaluate,
      set: (real: (input: string) => string) => {
        evaluate = (input: string) => {
          const calls = Number(Reflect.get(globalThis, "callsLeft") ?? Infinity);
          Reflect.set(globalThis, "callsLeft", calls - 1);
          if (calls <= 0) throw new Error("the call broke off");
          return real(input);
        };
      },
    });
  });
  const address = await openSaving(page);
  /** Saves with an engine that breaks off after this many calls. */
  async function saveAfter(calls: number, doses: GuestProfile["doses"], entry: Entry) {
    await page.evaluate(() => Reflect.deleteProperty(globalThis, "callsLeft"));
    await rewrite(page, { ...child, doses });
    await goTo(page, `${address}/mui-tiem/moi`, newDoseForm);
    await engineReady(page);
    await fillDose(page, entry);
    await page.evaluate((count) => Reflect.set(globalThis, "callsLeft", count), calls);
    await save(page);
  }
  // Two for the warnings, one for the profile as it is, and two pairs.
  for (const [doses, entry, count, lines] of [
    [[], tooEarly, 2, warned(`Ho gà — ${early("10/06/2025")}`)],
    [allButOne, lastDose, 7, [saved, leftState]],
  ] as const) {
    for (let calls = 0; calls < count; calls++) {
      // oxlint-disable no-await-in-loop -- one after the other
      await saveAfter(calls, [...doses], entry);
      await expectSaved(page);
      expect(await status(page)).toEqual(stays);
      expect((await stored(page))[0]?.doses).toHaveLength(doses.length + 1);
      // oxlint-enable no-await-in-loop
    }
    // oxlint-disable-next-line no-await-in-loop
    await saveAfter(count, [...doses], entry);
    // oxlint-disable-next-line no-await-in-loop
    await expectSaved(page, ...lines);
  }
  expect(await status(page)).toEqual(left);
});
