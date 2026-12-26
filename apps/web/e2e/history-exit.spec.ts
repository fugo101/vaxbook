import { expect, type Page } from "@playwright/test";
import type { Snapshot } from "../src/contracts/ruleset.gen";
import type { GuestProfile } from "../src/guest";
import {
  christmas,
  comeBack,
  expectAdvice,
  expectItem,
  item,
  link,
  openBlocks,
  serve,
} from "./advice-pages";
import { expectAccessible, expectNoSidewaysScroll, open, test } from "./checks";
import { serveRuleSet } from "./engine-module";
import { readRuleSet } from "./goldens";
import {
  advicePage,
  button,
  confirm,
  deleteRecord,
  editDoseForm,
  editForm,
  expectArrival,
  fillDate,
  history,
  holdStore,
  kinds,
  list,
  newDoseForm,
  pregnancyForm,
  radio,
  recordForm,
  rewrite,
  save,
  stored,
} from "./guest-pages";
import {
  adult,
  asked,
  expectAnswered,
  forgot,
  given,
  pregnancy,
  quick,
  savedText,
} from "./quick-pages";
import {
  addTo,
  allButOne,
  child,
  dose,
  engineReady,
  type Entry,
  expectLeft,
  expectSaved,
  expectTold,
  finish,
  goTo,
  lastDose,
  left,
  leftState,
  notFinished,
  numbersConflict,
  openSaving,
  pertussis,
  record,
  saved,
  status,
  stays,
  warned,
} from "./save-pages";

// The acceptance criteria of issue #157 about the exit from "Chưa nhập xong" ("Not
// finished entering"), through the real binary and the real engine.
// test/advice-saves.test.ts has the conditions one by one.

// The device is behind Vietnam.
test.use({ timezoneId: "America/Los_Angeles" });
test.beforeEach(({ page }) => page.clock.setFixedTime(christmas));

const unclear = "Chưa rõ";
const overdue = "Quá hạn / cần tiêm bù";
const nextMissing = "Chưa nhập mũi tiếp theo — kiểm tra sổ tiêm";
const missing = "Chưa nhập — kiểm tra sổ tiêm";
const measles = [dose(4, "measles", "2026-03-05"), dose(5, "measles", "2026-12-05")];

const answered = (disease: string) => savedText(forgot, disease);
const recorded = (name: string) => `Đã lưu ghi nhận về ${name}.`;
const inGroup = " Bệnh này nằm trong nhóm “Đã ghi nhận” ở phần cuối trang gợi ý.";

/** Saves the stored dose with this ID again, after `change`. */
async function saveAgain(
  page: Page,
  address: string,
  id: string | undefined,
  change?: () => Promise<unknown>,
) {
  await goTo(page, `${address}/mui-tiem/${id}`, editDoseForm);
  await engineReady(page);
  await change?.();
  await save(page);
}

/** Records something about a disease on its page. */
async function recordAs(
  page: Page,
  address: string,
  disease: string,
  kind: string,
  until?: string,
) {
  await goTo(page, `${address}/benh/${disease}`, recordForm);
  await engineReady(page);
  await radio(page, kind).check();
  if (until) {
    const [day = "", month = "", year = ""] = until.split("/");
    await fillDate(page, [day, month, year]);
  }
  await save(page);
}

test("the last dose ends it, one dose earlier does not, and “Sửa hồ sơ” brings it back", async ({
  page,
}) => {
  const address = await openSaving(page);
  await addTo(page, address, { doses: pertussis }, { diseases: ["Sởi"], date: "05/03/2026" });
  await expectSaved(page);
  await expect(button(page, finish)).toBeVisible();
  expect(await status(page)).toEqual(stays);

  await addTo(page, address, { doses: allButOne }, lastDose);
  await expectSaved(page, saved, leftState);
  await expect(button(page, finish)).toHaveCount(0);
  expect(await status(page)).toEqual(left);
  expect((await stored(page))[0]?.doses).toHaveLength(5);

  // The message sends the user there.
  await link(page, editForm).click();
  await expectArrival(page, editForm);
  await expect(radio(page, finish)).toBeChecked();
  await radio(page, notFinished).check();
  await save(page);
  await expectArrival(page, list, "Đã lưu hồ sơ “Bé Na”.");
  expect(await status(page)).toEqual(["notFinished", "2026-12-25"]);
});

test("after “Không nhớ” on the last question of an adult, and an answer that is undone", async ({
  page,
}) => {
  const doses = [dose(1, "pertussis")];
  const address = await openSaving(page, {
    ...adult,
    doses,
    declarations: [record("hpv", "unknown")],
  });
  await goTo(page, address, advicePage);
  await quick(page, forgot, "Sởi").click();
  await expectLeft(page, answered("Sởi"));
  await expect(page.getByText("Hồ sơ này ở trạng thái")).toHaveCount(0);
  expect(await status(page)).toEqual(left);

  await recordAs(page, address, "measles", deleteRecord);
  await expect(page.getByRole("heading", { level: 1 })).toHaveText(advicePage);
  await expectItem(page, "Sởi", overdue, ["Mũi 1", "Ngày đến hạn: 01/03/1996"], "Ghi nhận");
  await link(page, editForm).click();
  await expectArrival(page, editForm);
  await radio(page, notFinished).check();
  await save(page);
  await expectArrival(page, list, "Đã lưu hồ sơ “Bé Na”.");
  await goTo(page, address, advicePage);
  await expectItem(page, "Sởi", unclear, [asked], "Ghi nhận");
});

test("after a history record on the page for one disease, and never after an acknowledged one", async ({
  page,
}) => {
  test.slow();
  const address = await openSaving(page);
  for (const kind of ["unknown", "confirmedNotVaccinated"] as const) {
    // oxlint-disable no-await-in-loop -- one after the other
    await rewrite(page, { ...child, doses: pertussis, declarations: [] });
    await recordAs(page, address, "measles", kinds[kind]);
    await expectTold(page, advicePage, [recorded("Sởi"), leftState]);
    expect(await status(page)).toEqual(left);
    // oxlint-enable no-await-in-loop
  }
  await rewrite(page, { ...child, doses: pertussis, declarations: [] });
  for (const kind of ["immune", "doctorAdvisedAgainst", "declined"] as const) {
    // oxlint-disable no-await-in-loop -- one after the other
    await recordAs(page, address, "measles", kinds[kind]);
    await expectTold(page, advicePage, [recorded("Sởi") + inGroup]);
    expect(await status(page)).toEqual(stays);
    // oxlint-enable no-await-in-loop
  }
  await recordAs(page, address, "measles", kinds.postponedUntil, "15/01/2027");
  await expectTold(page, advicePage, [`Đã lưu ghi nhận về Sởi: hoãn đến 15/01/2027.${inGroup}`]);
  await saveAgain(page, address, pertussis[2]?.id);
  await expectSaved(page);
  expect(await status(page)).toEqual(stays);

  await page.clock.setFixedTime("2027-01-15T03:00:00Z");
  await goTo(page, address, advicePage);
  await expectAdvice(page, "15/01/2027");
  await expect(item(page, "Sởi")).toContainText(missing);
  await expect(page.getByRole("heading", { level: 2 }).first()).toHaveText(`⚪ ${unclear}`);
});

/** The first two doses against pertussis, given on days that fit. */
const [one, two] = [dose(1, "pertussis", "2025-08-01"), dose(2, "pertussis", "2025-09-01")];

test("not while an entry is likely to be corrected", async ({ page }) => {
  test.slow();
  const address = await openSaving(page);
  const yearOnly = [dose(1, "pertussis", "2025"), dose(2, "pertussis", "2025")];
  await addTo(
    page,
    address,
    { doses: [...measles, dose(1, "pertussis", "2025")] },
    {
      diseases: ["Ho gà"],
      date: "2025",
    },
  );
  await expectSaved(page);
  await rewrite(page, { doses: [...yearOnly, ...measles] });
  for (const [i, date] of [
    ["01", "08", "2025"],
    ["01", "09", "2025"],
  ].entries()) {
    // oxlint-disable no-await-in-loop -- one after the other
    await saveAgain(page, address, yearOnly[i]?.id, async () => {
      await radio(page, "Đủ ngày, tháng, năm").check();
      await fillDate(page, [date[0] ?? "", date[1] ?? "", date[2] ?? ""]);
    });
    await expectSaved(page);
    // oxlint-enable no-await-in-loop
  }
  expect(await status(page)).toEqual(stays);
  await goTo(page, address, advicePage);
  await expect(item(page, "Ho gà")).toContainText(nextMissing);

  const cases: [string, Partial<GuestProfile>, Entry][] = [
    [
      "a dose before a birth date that was changed later",
      {
        birth: { precision: "day", value: "2025-08-10" },
        doses: [one, dose(4, "measles", "2026-06-05")],
      },
      lastDose,
    ],
    [
      "a single dose numbered 3",
      { doses: measles },
      { diseases: ["Ho gà"], date: "01/10/2025", doseNumber: 3 },
    ],
    [
      "a measles dose beside an older “Không nhớ”",
      {
        doses: [one, two, dose(4, "measles", "2026-03-05")],
        declarations: [record("measles", "unknown")],
      },
      { diseases: ["Ho gà"], date: "01/10/2025" },
    ],
  ];
  for (const [name, members, entry] of cases) {
    // oxlint-disable-next-line no-await-in-loop -- one after the other
    await test.step(name, async () => {
      await addTo(page, address, members, entry);
      await expectSaved(page);
      expect(await status(page)).toEqual(stays);
    });
  }

  // One without a remembered date counts as entered.
  await addTo(page, address, { doses: measles }, { diseases: ["Ho gà"] });
  await expectSaved(page, saved, leftState);
  expect(await status(page)).toEqual(left);
});

test("not with swapped dose numbers, nor by a dose for another disease before they are corrected", async ({
  page,
}) => {
  const address = await openSaving(page);
  const conflict = warned(`Ho gà — ${numbersConflict}`);
  const swapped = dose(1, "pertussis", "2025-08-01", 2);
  const second: Entry = { diseases: ["Ho gà"], date: "01/09/2025", doseNumber: 1 };
  await addTo(page, address, { doses: [swapped, ...measles] }, second);
  await expectSaved(page, ...conflict);

  const other = { ...two, doseNumbers: { pertussis: 1 } };
  await addTo(
    page,
    address,
    { doses: [swapped, other, dose(4, "measles", "2026-03-05")] },
    lastDose,
  );
  await expectSaved(page);
  expect(await status(page)).toEqual(stays);

  for (const [id, number] of [
    [swapped.id, "1"],
    [other.id, "2"],
  ] as const) {
    // oxlint-disable no-await-in-loop -- one after the other
    await saveAgain(page, address, id, () => page.getByLabel("Mũi thứ mấy, Ho gà").fill(number));
    await expect(page.getByRole("heading", { level: 1 })).toHaveText(history);
    await expect(page.getByRole("status")).toContainText(saved);
    // oxlint-enable no-await-in-loop
  }
  await expectSaved(page);
  expect(await status(page)).toEqual(stays);
  await goTo(page, address, advicePage);
  await expect(item(page, "Ho gà")).toContainText(nextMissing);
});

test("not for an adult whose booster rests on assumed doses, until that has an answer", async ({
  page,
}) => {
  test.slow();
  await serve(page, "illustrative-boosters");
  const members = { ...adult, historyStatusAt: "2026-12-20", declarations: [] };
  const address = await openSaving(page, members);
  for (const suspensions of [[{ kind: "disease", id: "tetanus" }], []]) {
    // oxlint-disable no-await-in-loop -- one after the other
    await page.unrouteAll();
    await serve(page, "illustrative-boosters", suspensions);
    await rewrite(page, members);
    await open(page, address, advicePage);
    await quick(page, forgot, "Cúm").click();
    await expectAnswered(page, "Cúm", answered("Cúm"));
    expect(await status(page)).toEqual(stays);
    // oxlint-enable no-await-in-loop
  }
  const due = async () => {
    await openBlocks(page);
    const section = page.locator("section").filter({ hasText: "Uốn ván" });
    await expect(section.getByRole("heading", { level: 2 })).toHaveText("🟠 Đến hạn");
  };
  await due();
  await recordAs(page, address, "tetanus", kinds.unknown);
  await expectTold(page, advicePage, [recorded("Uốn ván"), leftState]);
  await due();
});

test("not without a birth date, for another status or after a deletion", async ({ page }) => {
  test.slow();
  const address = await openSaving(page);
  const cases: [Partial<GuestProfile>, string[]][] = [
    [{ birth: { precision: "none" } }, stays],
    [{ historyStatus: "forgotChildhood" }, ["forgotChildhood", "2026-12-20"]],
    [{ historyStatus: "notVaccinated" }, ["notVaccinated", "2026-12-20"]],
    [{ historyStatus: "finished" }, ["finished", "2026-12-20"]],
  ];
  for (const [members, kept] of cases) {
    // oxlint-disable no-await-in-loop -- one after the other
    await addTo(page, address, { doses: allButOne, ...members }, lastDose);
    await expectSaved(page);
    expect(await status(page)).toEqual(kept);
    // oxlint-enable no-await-in-loop
  }

  // What is left would end it after a save.
  const wrong = dose(6, "measles", "2026-12-06");
  await rewrite(page, { ...child, doses: [...pertussis, ...measles, wrong] });
  await goTo(page, `${address}/mui-tiem/${wrong.id}`, editDoseForm);
  await engineReady(page);
  await button(page, "Xoá mũi tiêm").click();
  await confirm(page.getByRole("dialog"), "Xoá mũi tiêm");
  await expectArrival(page, history, "Đã xoá mũi tiêm.");
  expect(await status(page)).toEqual(stays);
  await rewrite(page, { declarations: [record("hpv", "declined")] });
  await recordAs(page, address, "hpv", deleteRecord);
  await expect(page.getByRole("status")).toContainText("Đã xoá ghi nhận về HPV.");
  expect(await status(page)).toEqual(stays);
});

test("not on opening a page, on a new day or after a new rule set", async ({ page }) => {
  test.slow();
  await serve(page, "illustrative-vn");
  const address = await openSaving(page, { doses: [...pertussis, ...measles] });
  const visit = async () => {
    for (const [path, heading] of [
      ["/", "VaxBook"],
      ["/ho-so", list],
      [address, advicePage],
      [`${address}/sua`, editForm],
      [`${address}/mang-thai`, pregnancyForm],
      [`${address}/benh/measles`, recordForm],
      [`${address}/mui-tiem`, history],
      [`${address}/mui-tiem/moi`, newDoseForm],
      [`${address}/mui-tiem/${measles[0]?.id}`, editDoseForm],
    ] as const) {
      // oxlint-disable-next-line no-await-in-loop -- one after the other
      await goTo(page, path, heading);
    }
    expect(await status(page)).toEqual(stays);
  };
  await visit();
  // The same rules under another version, with which it could still end.
  await page.unrouteAll();
  const next: Snapshot = { ...JSON.parse(readRuleSet("illustrative-vn")), version: "next" };
  await serveRuleSet(page, next.version, JSON.stringify(next), []);
  await page.clock.setFixedTime("2026-12-26T03:00:00Z");
  await goTo(page, address, advicePage);
  await comeBack(page);
  await expectAdvice(page, "26/12/2026");
  await expect(page.getByText("theo bộ quy tắc next.")).toBeVisible();
  await visit();
  await open(page, address, advicePage);
  await expectAdvice(page, "26/12/2026");
  expect(await status(page)).toEqual(stays);
});

test("a suspension hides no missing dose and no wrong number", async ({ page }) => {
  await serve(page, "illustrative-vn", [{ kind: "disease", id: "pertussis" }]);
  const address = await openSaving(page);
  for (const doses of [
    [one, two],
    [
      { ...one, doseNumbers: { pertussis: 2 } },
      { ...two, doseNumbers: { pertussis: 1 } },
    ],
  ]) {
    // oxlint-disable no-await-in-loop -- one after the other
    await addTo(page, address, { doses: [...doses, dose(4, "measles", "2026-03-05")] }, lastDose);
    await expectSaved(page);
    expect(await status(page)).toEqual(stays);
    // oxlint-enable no-await-in-loop
  }
  // Without either it ends, although the disease is suspended.
  await addTo(page, address, { doses: allButOne }, lastDose);
  await expectSaved(page, saved, leftState);
});

test("a pregnancy hides no wrong number, and what only it adds counts", async ({ page }) => {
  await serve(page, "illustrative-pregnancy");
  const answers = [record("je", "unknown"), record("rsv", "unknown")];
  const swapped = [dose(1, "pertussis", "2020-01-10", 2), dose(2, "pertussis", "2021-01-10", 1)];
  const members = { ...adult, historyStatusAt: "2026-12-20", pregnancy, declarations: answers };
  const address = await openSaving(page, { ...members, doses: swapped });
  await goTo(page, address, advicePage);
  await quick(page, forgot, "Sởi").click();
  await expectAnswered(page, "Sởi", answered("Sởi"));
  expect(await status(page)).toEqual(stays);
  // Nothing else has held it back.
  await rewrite(page, { doses: [dose(1, "pertussis", "2020-01-10")], declarations: answers });
  await goTo(page, "/ho-so", list);
  await goTo(page, address, advicePage);
  await quick(page, forgot, "Sởi").click();
  await expectLeft(page, answered("Sởi"));

  await page.unrouteAll();
  await serve(page, "illustrative-pregnancy-recompute");
  const birth = { precision: "day", value: "2000-02-16" } as const;
  await rewrite(page, { ...members, birth, doses: [], declarations: [] });
  await open(page, address, advicePage);
  await quick(page, forgot, "Zona").click();
  await expectAnswered(page, "Zona", answered("Zona"));
  await expect(item(page, "Viêm não Nhật Bản")).toContainText(asked);
  expect(await status(page)).toEqual(stays);
});

test("not when it would change a result in a pregnancy that is recorded later", async ({
  page,
}) => {
  await serve(page, "illustrative-pregnancy-recompute");
  const members = {
    ...adult,
    birth: { precision: "day", value: "2000-09-26" } as const,
    historyStatusAt: "2026-12-20",
  };
  const address = await openSaving(page, members);
  await goTo(page, address, advicePage);
  await quick(page, forgot, "Zona").click();
  await expectAnswered(page, "Zona", answered("Zona"));
  expect(await status(page)).toEqual(stays);
  // Without the live vaccines the other schedule counts, whose first dose was due long ago.
  await rewrite(page, { pregnancy });
  await comeBack(page);
  await expect(item(page, "Viêm não Nhật Bản")).toContainText(asked);
  // A man has no such change ahead of him.
  await rewrite(page, { ...members, sex: "male", pregnancy: undefined, declarations: [] });
  await comeBack(page);
  await quick(page, forgot, "Zona").click();
  await expectLeft(page, answered("Zona"));
});

test("an answer whose page the user leaves meanwhile is stored, tells nothing and ends no state", async ({
  page,
}) => {
  const members = {
    ...adult,
    historyStatusAt: "2026-12-20",
    doses: [dose(1, ["pertussis", "hpv"])],
  };
  const address = await openSaving(page, members);
  for (const [leave, heading] of [
    [() => link(page, "Lịch sử tiêm").click(), history],
    [() => page.evaluate(() => window.history.back()), list],
  ] as const) {
    // oxlint-disable no-await-in-loop -- one after the other
    await rewrite(page, { ...members, declarations: [] });
    await goTo(page, "/ho-so", list);
    await goTo(page, address, advicePage);
    await expect(quick(page, forgot, "Sởi")).toBeVisible();
    await page.waitForTimeout(600);
    const release = await holdStore(page);
    await quick(page, forgot, "Sởi").click();
    await leave();
    await release();
    await expectArrival(page, heading);
    await expect
      .poll(async () => (await stored(page))[0]?.declarations)
      .toMatchObject([{ disease: "measles", kind: "unknown" }]);
    expect(await status(page)).toEqual(stays);
    await goTo(page, address, advicePage);
    await expect(item(page, "Sởi")).toContainText("Chưa rõ đã tiêm hay chưa");
    await expect(page.getByRole("status")).toHaveText("");
    // oxlint-enable no-await-in-loop
  }
});

test.describe("axe finds nothing and nothing scrolls sideways", () => {
  const nickname = "x".repeat(200);
  for (const zoom of ["100%", "200%"]) {
    for (const where of ["the history", "the recommendations"]) {
      test(`with the message on ${where} and text at ${zoom}`, async ({ page }) => {
        const address = await openSaving(page, { nickname, doses: allButOne });
        if (where === "the history") {
          await addTo(page, address, { nickname, doses: allButOne }, lastDose);
          await expectSaved(page, saved, leftState);
        } else {
          await rewrite(page, { ...adult, doses: [dose(1, ["pertussis", "hpv"])] });
          await goTo(page, address, advicePage);
          await quick(page, given, "Sởi").click();
          await expectLeft(page, savedText(given, "Sởi"));
        }
        await page.evaluate((size) => {
          document.documentElement.style.setProperty("font-size", size);
        }, zoom);
        await page.waitForTimeout(600);
        await expectNoSidewaysScroll(page);
        await expectAccessible(page);
      });
    }
  }
});
