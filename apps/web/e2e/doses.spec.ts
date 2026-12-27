import { expect, type Locator, type Page, type Route } from "@playwright/test";
import type { Snapshot } from "../src/contracts/ruleset.gen";
import type { GuestDose, GuestProfile } from "../src/guest";
import { expectAccessible, expectNoSidewaysScroll, open, test } from "./checks";
import {
  addDose,
  addFamily,
  box,
  breakStore,
  button,
  confirm,
  edit,
  editDoseForm,
  editForm,
  expectArrival,
  expectCancellable,
  fillDate,
  history,
  list,
  newDoseForm,
  nextControl,
  notSaved,
  openDoseForm,
  openHistory,
  openNewerLayout,
  radio,
  repairStore,
  rewrite,
  save,
  stored,
  typedVaccine,
  typeVaccine,
  vaccine,
} from "./guest-pages";

// The acceptance criteria of issue #145, through the pages of the real binary and
// its rule set. test/guest.test.ts has the rules of the store itself.

const saved = "Đã lưu mũi tiêm.";
const finished = "Tôi đã nhập xong";
const unknownDate = "Không nhớ ngày, nhưng chắc chắn đã tiêm";
const loading = "Đang tải danh sách bệnh…";
const unavailable = "Không tải được danh sách bệnh. Dữ liệu của bạn vẫn còn trên thiết bị này.";
const noDisease = "Hãy chọn ít nhất một bệnh.";
const badNumber = "Số thứ tự mũi là số từ 1 đến 999.";
const beforeBirth =
  "Ngày tiêm sớm hơn ngày sinh. Hãy kiểm tra lại ngày tiêm hoặc ngày sinh trong hồ sơ.";
const noLonger = "Không còn trong danh mục";

const disease = (page: Page, name: string) => page.getByRole("checkbox", { name, exact: true });
const place = (page: Page) => page.getByRole("combobox", { name: "Nơi tiêm" });
const doses = (page: Page) => page.getByRole("listitem");
const editDose = (page: Page) => doses(page).getByRole("link", { name: /^Sửa/ });

/** An ID in the order of n. */
const id = (n: number) => `019b0000-0000-7000-8000-${String(n).padStart(12, "0")}`;
const dose = (n: number, members: Partial<GuestDose> = {}): GuestDose => ({
  id: id(n),
  diseases: ["pertussis"],
  date: { precision: "unknown" },
  ...members,
});

/** Opens the history of a new profile with these members. */
async function openWith(page: Page, members: Partial<GuestProfile>) {
  await addFamily(page, "Bé Na");
  await rewrite(page, members);
  await openHistory(page, members.nickname ?? "Bé Na");
}
const storedDoses = async (page: Page) => (await stored(page)).flatMap((profile) => profile.doses);

async function expectEmptyForm(page: Page) {
  await expect(disease(page, "Ho gà")).toBeVisible();
  await expect(page.getByRole("checkbox", { checked: true })).toHaveCount(0);
  await expect(radio(page, "Đủ ngày, tháng, năm")).toBeChecked();
  for (const name of ["Ngày", "Tháng", "Năm", "Số lô", "Ghi chú"]) {
    // oxlint-disable-next-line no-await-in-loop
    await expect(box(page, name)).toHaveValue("");
  }
  await expect(vaccine(page).locator("option:checked")).toHaveText("Không rõ tên vaccine");
  await expect(typedVaccine(page)).toBeHidden();
  await expect(place(page)).toHaveValue("");
  await expect(page.getByRole("textbox", { name: /^Mũi thứ mấy/ })).toHaveCount(0);
}

test.describe("adding a dose", () => {
  // What is typed, what the edit form shows after a reload, and the date in the list.
  const levels = {
    "Đủ ngày, tháng, năm": [{ Ngày: "05", Tháng: "03", Năm: "2020" }, "05/03/2020"],
    "Chỉ tháng và năm": [{ Tháng: "03", Năm: "2020" }, "03/2020"],
    "Chỉ năm": [{ Năm: "2020" }, "2020"],
    [unknownDate]: [{}, "Không nhớ ngày"],
  } as const;
  for (const [level, [typed, text]] of Object.entries(levels)) {
    test(`with its date as “${level}” survives a reload, an edit and a deletion`, async ({
      page,
    }) => {
      await addFamily(page, "Bé Na");
      await expect(page.getByRole("listitem")).toContainText("0 mũi tiêm");
      await openHistory(page, "Bé Na");
      await expect(page.getByText("Bé Na", { exact: true })).toBeVisible();
      await expect(page.getByText("Chưa có mũi tiêm nào.")).toBeVisible();
      await openDoseForm(page);
      await expect(page.getByText("Bé Na", { exact: true })).toBeVisible();
      await expectEmptyForm(page);
      await disease(page, "Ho gà").check();
      await radio(page, level).check();
      await expect(page.getByText("Năm gồm 4 chữ số.")).toBeVisible({
        visible: level !== unknownDate,
      });
      for (const [part, digits] of Object.entries(typed)) {
        // oxlint-disable-next-line no-await-in-loop
        await box(page, part).fill(digits);
      }
      await typeVaccine(page, "Mây Lam");
      await save(page);
      await expectArrival(page, history, saved);
      await page.reload();
      await expect(doses(page)).toHaveCount(1);
      for (const part of ["Ho gà", text, "Mây Lam"]) {
        // oxlint-disable-next-line no-await-in-loop
        await expect(doses(page).getByText(part, { exact: true })).toBeVisible();
      }

      await page.getByRole("link", { name: `Sửa Ho gà ${text}`, exact: true }).click();
      await expectArrival(page, editDoseForm);
      await expect(page.getByText("Bé Na", { exact: true })).toBeVisible();
      await expect(disease(page, "Ho gà")).toBeChecked();
      await expect(page.getByRole("checkbox", { checked: true })).toHaveCount(1);
      await expect(radio(page, level)).toBeChecked();
      for (const part of ["Ngày", "Tháng", "Năm"]) {
        const digits = Object.entries(typed).find(([name]) => name === part)?.[1];
        // oxlint-disable no-await-in-loop
        if (digits) await expect(box(page, part)).toHaveValue(digits);
        else await expect(box(page, part)).toHaveCount(0);
        // oxlint-enable no-await-in-loop
      }
      await typeVaccine(page, "Cánh Bạc");
      await save(page);
      await expectArrival(page, history, saved);
      await expect(doses(page).getByText("Cánh Bạc")).toBeVisible();

      await editDose(page).click();
      await button(page, "Xoá mũi tiêm").click();
      await confirm(page.getByRole("dialog"), "Xoá mũi tiêm");
      await expectArrival(page, history, "Đã xoá mũi tiêm.");
      await expect(page.getByText("Chưa có mũi tiêm nào.")).toBeVisible();
      expect(await storedDoses(page)).toEqual([]);
    });
  }

  test("can be cancelled, and the list of profiles counts the doses", async ({ page }) => {
    await addFamily(page, "Bé Na");
    await addDose(page, "Bé Na");
    await openDoseForm(page);
    await disease(page, "Sởi").check();
    await page.getByRole("link", { name: "Huỷ" }).click();
    await expectArrival(page, history);
    await expect(doses(page)).toHaveCount(1);
    await addDose(page, "Bé Na");
    await page.getByRole("link", { name: "Về danh sách hồ sơ" }).click();
    await expectArrival(page, list);
    await expect(page.getByRole("listitem")).toContainText("2 mũi tiêm");
  });

  test("offers the diseases in the order of the rule set, and places", async ({ page }) => {
    await openWith(page, {});
    await openDoseForm(page);
    const group = page.getByRole("group", { name: "Bệnh" });
    await expect(group).toHaveAccessibleDescription(
      "Chọn mọi bệnh mà mũi này phòng. Nếu một buổi tiêm hai vaccine, hãy nhập thành hai mũi.",
    );
    await expect(vaccine(page).locator("option")).toHaveText([
      "Không rõ tên vaccine",
      "Vaccine khác (tự nhập)",
    ]);
    await expect(vaccine(page)).toHaveAccessibleDescription("");
    await typeVaccine(page, "Mây Lam");
    await expect(typedVaccine(page)).toHaveAccessibleDescription("");
    await expect(group.getByRole("checkbox")).toHaveCount(3);
    await expect(group.locator("label")).toHaveText(["Ho gà", "Sởi", "HPV"]);
    const suggested = await place(page).evaluate((input) =>
      input instanceof HTMLInputElement
        ? Array.from(input.list?.options ?? [], (option) => option.value)
        : [],
    );
    expect(suggested).toEqual(["TCMR", "VNVC", "Long Châu", "Nước ngoài"]);
  });

  test("a double tap on save stores one dose, and the next form is empty", async ({ page }) => {
    await openWith(page, { historyStatus: "notFinished" });
    await openDoseForm(page);
    await disease(page, "Ho gà").check();
    await fillDate(page, ["5", "3", "2020"]);
    await typeVaccine(page, "Mây Lam");
    await box(page, "Mũi thứ mấy, Ho gà").fill("1");
    await button(page, "Lưu").dblclick();
    await expect(page.getByRole("heading", { name: history })).toBeVisible();
    await expect(doses(page)).toHaveCount(1);
    expect(await stored(page)).toMatchObject([
      { historyStatus: "notFinished", doses: [{ freeProduct: "Mây Lam" }] },
    ]);
    await openHistory(page, "Bé Na");
    await openDoseForm(page);
    await expectEmptyForm(page);
    // The numbers too, which show only once a disease is chosen.
    await disease(page, "Ho gà").check();
    await expect(box(page, "Mũi thứ mấy, Ho gà")).toHaveValue("");
  });

  test("two tabs that add a dose keep both", async ({ page, context }) => {
    await openWith(page, {});
    const other = await context.newPage();
    await openHistory(other, "Bé Na");
    // The form opened first is saved last.
    await openDoseForm(page);
    await openDoseForm(other);
    for (const [tab, name] of [
      [other, "Sởi"],
      [page, "HPV"],
    ] as const) {
      // oxlint-disable no-await-in-loop -- one after the other
      await disease(tab, name).check();
      await radio(tab, unknownDate).check();
      await save(tab);
      await expectArrival(tab, history, saved);
      // oxlint-enable no-await-in-loop
    }
    await expect(doses(page)).toHaveText([/^Sởi/, /^HPV/]);
    // In the order of the IDs, which the data file asks for.
    expect(await storedDoses(page)).toMatchObject([
      { diseases: ["hpv"] },
      { diseases: ["measles"] },
    ]);
  });

  test("the Back button after a save does not lead to the form", async ({ page }) => {
    await addFamily(page, "Bé Na");
    await page.getByRole("link", { name: "Lịch sử tiêm của “Bé Na”" }).click();
    await openDoseForm(page);
    await disease(page, "Ho gà").check();
    await radio(page, unknownDate).check();
    await save(page);
    await expectArrival(page, history, saved);
    await editDose(page).click();
    await expectArrival(page, editDoseForm);
    await save(page);
    await expectArrival(page, history, saved);
    // The history before the edit, that before the form, and then the list.
    for (let back = 0; back < 2; back++) {
      // oxlint-disable no-await-in-loop -- one after the other
      await page.goBack();
      await expect(page.getByRole("heading", { level: 1, name: history })).toBeVisible();
      await expect(doses(page)).toHaveCount(1);
      await expect(page.getByRole("status")).toHaveText("");
      // oxlint-enable no-await-in-loop
    }
    await page.goBack();
    await expectArrival(page, list);
  });
});

test.describe("on a device in another time zone", () => {
  test.use({ timezoneId: "America/Los_Angeles" });

  test("a stored dose is exactly the dose of the contract", async ({ page }) => {
    // Already 1 March in Vietnam.
    await page.clock.setFixedTime("2026-02-28T18:00:00Z");
    await openWith(page, { birth: { precision: "day", value: "2020-03-05" } });
    await openDoseForm(page);
    for (const name of ["Ho gà", "Sởi", "HPV"]) {
      // oxlint-disable-next-line no-await-in-loop
      await disease(page, name).check();
    }
    await fillDate(page, ["1", "3", "2026"]);
    await box(page, "Mũi thứ mấy, Ho gà").fill(" 2 ");
    await box(page, "Mũi thứ mấy, Sởi").fill("999");
    await typeVaccine(page, " Mây Lam ");
    await place(page).fill("VNVC");
    await box(page, "Số lô").fill("A1");
    await box(page, "Ghi chú").fill("sốt nhẹ\nmột ngày");
    // Its number stays in the form, but the dose does not have it.
    await box(page, "Mũi thứ mấy, HPV").fill("3");
    await disease(page, "HPV").uncheck();
    await save(page);
    await expectArrival(page, history, saved);
    const [created] = await storedDoses(page);
    const full: GuestDose = {
      id: created?.id ?? "",
      diseases: ["measles", "pertussis"],
      date: { precision: "day", value: "2026-03-01" },
      doseNumbers: { pertussis: 2, measles: 999 },
      freeProduct: "Mây Lam",
      place: "VNVC",
      lot: "A1",
      note: "sốt nhẹ\nmột ngày",
    };
    expect(full.id).toMatch(
      /^[0-9a-f]{8}-[0-9a-f]{4}-7[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/,
    );
    expect(created).toStrictEqual(full);
    // A number shows only where one was entered.
    await expect(doses(page).getByText("Ho gà (mũi 2), Sởi (mũi 999)")).toBeVisible();

    // The edit form shows all of it, and a blank field leaves no member.
    await editDose(page).click();
    await expect(box(page, "Mũi thứ mấy, Ho gà")).toHaveValue("2");
    await expect(box(page, "Mũi thứ mấy, Sởi")).toHaveValue("999");
    await expect(place(page)).toHaveValue("VNVC");
    await expect(box(page, "Số lô")).toHaveValue("A1");
    await expect(box(page, "Ghi chú")).toHaveValue("sốt nhẹ\nmột ngày");
    await save(page);
    await expectArrival(page, history, saved);
    expect(await storedDoses(page)).toStrictEqual([full]);

    await editDose(page).click();
    for (const name of ["Nhập tên vaccine", "Số lô", "Ghi chú", "Mũi thứ mấy, Ho gà"]) {
      // oxlint-disable-next-line no-await-in-loop
      await box(page, name).fill(" ");
    }
    await place(page).fill("");
    await disease(page, "Sởi").uncheck();
    await radio(page, unknownDate).check();
    await save(page);
    await expectArrival(page, history, saved);
    const bare: GuestDose = {
      id: full.id,
      diseases: ["pertussis"],
      date: { precision: "unknown" },
    };
    expect(await storedDoses(page)).toStrictEqual([bare]);
    await expect(doses(page).getByText("Ho gà", { exact: true })).toBeVisible();
  });

  test("“Tôi đã nhập xong” stores the day in Vietnam, and can be undone", async ({ page }) => {
    await page.clock.setFixedTime("2026-02-28T18:00:00Z");
    await openWith(page, { historyStatus: "notFinished", historyStatusAt: "2026-01-01" });
    await page.waitForTimeout(600);
    await button(page, finished).dblclick();
    await expectArrival(page, history, "Đã lưu hồ sơ “Bé Na”.");
    await expect(button(page, finished)).toHaveCount(0);
    expect(await stored(page)).toMatchObject([
      { historyStatus: "finished", historyStatusAt: "2026-03-01" },
    ]);

    await page.getByRole("link", { name: "Về danh sách hồ sơ" }).click();
    await edit(page, "Bé Na").click();
    await expect(radio(page, finished)).toBeChecked();
    await radio(page, "Đã có mũi tiêm, tôi sẽ nhập").check();
    await save(page);
    await expectArrival(page, list, "Đã lưu hồ sơ “Bé Na”.");
    await openHistory(page, "Bé Na");
    await expect(button(page, finished)).toBeVisible();
  });
});

/** Taps the button as soon as it and `sign` are there, as the second tap of a double tap would. */
const tapWhenItAppears = (page: Page, sign = finished) =>
  page.evaluate(
    ([name, text]) => {
      new MutationObserver((_, observer) => {
        const target = [...document.querySelectorAll("button")].find(
          (element) => element.textContent === name,
        );
        if (!target || !document.body.textContent.includes(text)) return;
        observer.disconnect();
        // Once React has the page ready.
        setTimeout(() => {
          target.scrollIntoView();
          const { x, y, width, height } = target.getBoundingClientRect();
          const under = document.elementFromPoint(x + width / 2, y + height / 2);
          if (under instanceof HTMLElement) under.click();
          document.body.dataset.tapped = "";
        }, 50);
      }).observe(document.body, { childList: true, subtree: true });
    },
    [finished, sign] as const,
  );

test.describe("“Tôi đã nhập xong”", () => {
  for (const historyStatus of ["forgotChildhood", "notVaccinated", "finished"] as const) {
    test(`is not there in ${historyStatus}`, async ({ page }) => {
      await openWith(page, { historyStatus, doses: [dose(1)] });
      await expect(doses(page)).toHaveCount(1);
      await expect(button(page, finished)).toHaveCount(0);
    });
  }

  test("does not replace a status that another tab changed", async ({ page, context }) => {
    await openWith(page, { historyStatus: "notFinished" });
    const other = await context.newPage();
    await open(other, "/ho-so", list);
    await edit(other, "Bé Na").click();
    await radio(other, "Chưa tiêm mũi nào").check();
    await save(other);
    await expectArrival(other, list, "Đã lưu hồ sơ “Bé Na”.");

    await page.waitForTimeout(600);
    await button(page, finished).click();
    await expectArrival(page, history);
    await expect(button(page, finished)).toHaveCount(0);
    expect(await stored(page)).toMatchObject([{ historyStatus: "notVaccinated" }]);
  });

  for (const [name, leave] of Object.entries({
    save: (page: Page) => save(page),
    "the answer of the delete dialog": async (page: Page) => {
      await button(page, "Xoá mũi tiêm").click();
      await confirm(page.getByRole("dialog"), "Xoá mũi tiêm");
    },
  })) {
    test(`takes no second tap of a double tap on ${name}`, async ({ page }) => {
      await openWith(page, { historyStatus: "notFinished", doses: [dose(1)] });
      await editDose(page).click();
      await expect(disease(page, "Ho gà")).toBeChecked();
      await tapWhenItAppears(page);
      await leave(page);
      await expect(page.locator("body[data-tapped]")).toBeVisible();
      await page.waitForTimeout(600);
      expect(await stored(page)).toMatchObject([{ historyStatus: "notFinished" }]);
      await button(page, finished).click();
      await expectArrival(page, history, "Đã lưu hồ sơ “Bé Na”.");
    });
  }

  test("takes no tap when the names of the diseases have just moved it", async ({ page }) => {
    const { promise, resolve } = Promise.withResolvers<void>();
    await page.route(currentRuleSet, async (route) => {
      await promise;
      await route.continue();
    });
    await openWith(page, { historyStatus: "notFinished", doses: [dose(1)] });
    await expect(page.getByText(loading)).toBeVisible();
    await page.waitForTimeout(600);
    await tapWhenItAppears(page, "Ho gà");
    resolve();
    await expect(page.locator("body[data-tapped]")).toBeVisible();
    await page.waitForTimeout(600);
    expect(await stored(page)).toMatchObject([{ historyStatus: "notFinished" }]);
    await button(page, finished).click();
    await expectArrival(page, history, "Đã lưu hồ sơ “Bé Na”.");
  });

  test("that fails says so, and works on the next try", async ({ page, context }) => {
    await openWith(page, { historyStatus: "notFinished" });
    await page.waitForTimeout(600);
    await breakStore(page, "put");
    await button(page, finished).press("Enter");
    await expect(page.getByRole("alert")).toHaveText("Chưa lưu được. Hãy thử lại.");
    await expect(page.getByRole("status")).toHaveText("");
    await expect(button(page, finished)).toBeFocused();
    expect(await stored(page)).toMatchObject([{ historyStatus: "notFinished" }]);
    await repairStore(page);

    const other = await context.newPage();
    await openHistory(other, "Bé Na");
    await other.waitForTimeout(600);
    await button(page, finished).click();
    await expectArrival(page, history, "Đã lưu hồ sơ “Bé Na”.");

    // A newer layout, on the tab that still has the button.
    await openNewerLayout(context);
    await other.bringToFront();
    await button(other, finished).click();
    await expect(other.getByRole("alert")).toHaveText(
      "Chưa lưu được. VaxBook đã có bản mới. Hãy tải lại trang để tiếp tục.",
    );
  });
});

test("the list has the newest dose first and those without a date last", async ({ page }) => {
  const dates = ["2020", "", "2020-03", "2020-03-15", "2021-01-01", "2020-04", "2020-03-15", ""];
  const precisions = { 0: "unknown", 4: "year", 7: "month", 10: "day" } as const;
  await openWith(page, {
    doses: dates.map((value, i) => {
      const precision = Object.entries(precisions).find(([n]) => Number(n) === value.length)?.[1];
      return dose(i + 1, {
        date: { precision: precision ?? "unknown", ...(value ? { value } : {}) },
        freeProduct: `số ${i + 1}`,
      });
    }),
  });
  await expect(doses(page)).toHaveText(
    [
      ["01/01/2021", 5],
      ["04/2020", 6],
      ["15/03/2020", 7],
      ["15/03/2020", 4],
      ["03/2020", 3],
      ["2020", 1],
      ["Không nhớ ngày", 8],
      ["Không nhớ ngày", 2],
    ].map(([date, n]) => `Ho gà${date}số ${n}Sửa`),
  );
});

/** Refused: focus is on the wrong field, which has the error. */
async function expectRefusal(page: Page, wrong: Locator, error: string) {
  await save(page);
  await expect(wrong).toBeFocused();
  await expect(page.getByRole("alert").getByText(error, { exact: true })).toBeVisible();
  await expect(wrong).toHaveAccessibleDescription(
    new RegExp(`${error.replaceAll(/[.“”]/g, "\\$&")}$`),
  );
  await expect(page).toHaveURL(/\/mui-tiem\/moi$/);
  await expect(page).toHaveTitle(`${newDoseForm} – VaxBook`);
}

test.describe("a refused form", () => {
  const boxes = ["Ngày", "Tháng", "Năm"];
  const full = "Đủ ngày, tháng, năm";
  const incomplete = "Hãy nhập ngày tiêm, hoặc chọn mức ít chi tiết hơn.";
  const notReal = "Ngày này không có thật. Hãy kiểm tra lại, hoặc chọn mức ít chi tiết hơn.";
  const badYear = "Năm cần đủ 4 chữ số, từ 1900 trở đi.";
  const inFuture = "Ngày tiêm không thể sau hôm nay.";

  // The device is behind Vietnam, where it is already 1 March 2026.
  test.use({ timezoneId: "America/Los_Angeles" });
  test.beforeEach(async ({ page }) => {
    await page.clock.setFixedTime("2026-02-28T18:00:00Z");
    await openWith(page, { birth: { precision: "day", value: "2020-05-03" } });
    await openDoseForm(page);
    await disease(page, "Sởi").check();
  });

  for (const [level, typed, wrong, error] of [
    [full, ["", "", ""], "Ngày", incomplete],
    [full, ["5", "6", " "], "Năm", incomplete],
    [full, ["31", "02", "2021"], "Ngày", notReal],
    [full, ["5", "13", "2021"], "Tháng", notReal],
    [full, ["5", "3", "1899"], "Năm", badYear],
    [full, ["5", "3", "21"], "Năm", badYear],
    [full, ["2", "3", "2026"], "Ngày", inFuture],
    [full, ["2", "5", "2020"], "Ngày", beforeBirth],
    ["Chỉ tháng và năm", ["", "4", "2026"], "Tháng", inFuture],
    ["Chỉ tháng và năm", ["", "4", "2020"], "Tháng", beforeBirth],
    ["Chỉ năm", ["", "", "2027"], "Năm", inFuture],
    ["Chỉ năm", ["", "", "2200"], "Năm", inFuture],
    ["Chỉ năm", ["", "", "2019"], "Năm", beforeBirth],
  ] as const) {
    test(`with the date ${typed.join("/")} as “${level}”`, async ({ page }) => {
      await fillDate(page, typed);
      await radio(page, level).check();
      await typeVaccine(page, "Sao Xanh");
      await box(page, "Mũi thứ mấy, Sởi").fill("1");
      await place(page).fill("Trạm y tế");
      await box(page, "Số lô").fill("B2");
      await box(page, "Ghi chú").fill("tay trái");
      await expectRefusal(page, box(page, wrong), error);

      await expect(disease(page, "Sởi")).toBeChecked();
      await expect(radio(page, level)).toBeChecked();
      await expect(typedVaccine(page)).toHaveValue("Sao Xanh");
      await expect(box(page, "Mũi thứ mấy, Sởi")).toHaveValue("1");
      await expect(place(page)).toHaveValue("Trạm y tế");
      await expect(box(page, "Số lô")).toHaveValue("B2");
      await expect(box(page, "Ghi chú")).toHaveValue("tay trái");
      await radio(page, full).check();
      for (const [i, text] of typed.entries()) {
        // oxlint-disable-next-line no-await-in-loop
        await expect(box(page, boxes[i] ?? "")).toHaveValue(text);
      }
      expect(await storedDoses(page)).toEqual([]);
    });
  }

  test("with no disease", async ({ page }) => {
    await disease(page, "Sởi").uncheck();
    // The first wrong field takes the focus, and the empty date is wrong too.
    await expectRefusal(page, disease(page, "Ho gà"), noDisease);
    await expect(page.getByText(incomplete)).toBeVisible();
  });

  for (const typed of ["0", "1000", "-1", "1.5", "1,5", "1e2", "hai"]) {
    test(`with the dose number ${typed} of one disease among several`, async ({ page }) => {
      await radio(page, unknownDate).check();
      await disease(page, "Ho gà").check();
      await disease(page, "HPV").check();
      await box(page, "Mũi thứ mấy, Ho gà").fill("1");
      await box(page, "Mũi thứ mấy, Sởi").fill(typed);
      await expectRefusal(page, box(page, "Mũi thứ mấy, Sởi"), badNumber);
      await expect(page.getByRole("alert")).toHaveCount(1);
      await expect(box(page, "Mũi thứ mấy, Sởi")).toHaveValue(typed);

      // The number of a disease that is not chosen is kept, but not checked.
      await disease(page, "Sởi").uncheck();
      await disease(page, "Sởi").check();
      await expect(box(page, "Mũi thứ mấy, Sởi")).toHaveValue(typed);
      await disease(page, "Sởi").uncheck();
      await save(page);
      await expectArrival(page, history, saved);
      expect(await storedDoses(page)).toMatchObject([
        { diseases: ["hpv", "pertussis"], doseNumbers: { pertussis: 1 } },
      ]);
    });
  }

  for (const [level, typed, date] of [
    [full, ["3", "5", "2020"], "03/05/2020"],
    [full, ["1", "3", "2026"], "01/03/2026"],
    ["Chỉ tháng và năm", ["", "5", "2020"], "05/2020"],
    ["Chỉ năm", ["", "", "2020"], "2020"],
    ["Chỉ năm", ["", "", "2026"], "2026"],
  ] as const) {
    test(`is not one with ${date}`, async ({ page }) => {
      await fillDate(page, typed);
      await radio(page, level).check();
      await save(page);
      await expectArrival(page, history, saved);
      await expect(doses(page).getByText(date, { exact: true })).toBeVisible();
    });
  }
});

test("a double tap on a link to a form changes nothing in that form", async ({ page }) => {
  const day = "2020-03-15";
  const date = { precision: "day", value: day } as const;
  await openWith(page, { doses: [1, 2, 3, 4].map((n) => dose(n, { diseases: ["hpv"], date })) });
  let hits = 0;
  for (const row of [0, 1, 2, 3, "add"] as const) {
    // oxlint-disable no-await-in-loop -- one after the other
    await openHistory(page, "Bé Na");
    // With the names there already, the form has its boxes at once.
    await expect(doses(page).first()).toContainText("HPV");
    // The history takes taps only once it has settled.
    await page.waitForTimeout(600);
    const adding = row === "add";
    const link = adding
      ? page.getByRole("link", { name: "Thêm mũi tiêm" })
      : editDose(page).nth(row);
    const spot = await link.boundingBox();
    if (!spot) throw new Error("the link has no box");
    // The left end of the link is over the form column.
    const [x, y] = [spot.x + 10, spot.y + spot.height / 2];
    await page.mouse.click(x, y);
    await expect(
      page.getByRole("heading", { name: adding ? newDoseForm : editDoseForm }),
    ).toBeVisible();
    await page.mouse.click(x, y);

    await expect(page.getByRole("checkbox", { checked: true })).toHaveCount(adding ? 0 : 1);
    await expect(disease(page, "HPV")).toBeChecked({ checked: !adding });
    await expect(radio(page, "Đủ ngày, tháng, năm")).toBeChecked();
    await expect(vaccine(page).locator("option:checked")).toHaveText("Không rõ tên vaccine");
    await expect(page.getByRole("textbox", { name: /^Mũi thứ mấy/ })).toHaveCount(adding ? 0 : 1);
    // Once the form takes taps, check what was at the second tap.
    await page.waitForTimeout(600);
    hits += await page.evaluate(
      ([left, top]) => (document.elementFromPoint(left, top)?.closest("label, select") ? 1 : 0),
      [x, y] as const,
    );
    // oxlint-enable no-await-in-loop
  }
  expect(hits).toBeGreaterThan(0);
});

test.describe("editing a dose", () => {
  test("editing one dose keeps its missing product and leaves the other dose alone", async ({
    page,
  }) => {
    const other = dose(1, { freeProduct: "Lá Bạc", note: "khác" });
    const mine = dose(2, { diseases: ["pertussis"], product: "infanrix-hexa", lot: "A1" });
    await openWith(page, { doses: [other, mine] });
    await editDose(page).first().click();
    await expect(vaccine(page).locator("option:checked")).toHaveText("Vaccine đã ghi");
    await expect(vaccine(page)).toHaveAccessibleDescription("Vaccine không còn trong danh mục");
    await box(page, "Số lô").fill("A2");
    await save(page);
    await expectArrival(page, history, saved);
    expect(await storedDoses(page)).toStrictEqual([other, { ...mine, lot: "A2" }]);

    // The next form has the text of its own dose.
    await editDose(page).last().click();
    await expectArrival(page, editDoseForm);
    await expect(typedVaccine(page)).toHaveValue("Lá Bạc");
    await expect(box(page, "Số lô")).toHaveValue("");
    await expect(box(page, "Ghi chú")).toHaveValue("khác");
  });

  test("checks the date against the birth date of now", async ({ page, context }) => {
    await openWith(page, { doses: [dose(1, { date: { precision: "year", value: "2019" } })] });
    await editDose(page).click();
    await expect(disease(page, "Ho gà")).toBeChecked();

    // Another tab puts the birth after the dose, which stays.
    const other = await context.newPage();
    await open(other, "/ho-so", list);
    await edit(other, "Bé Na").click();
    await expectArrival(other, editForm);
    await radio(other, "Chỉ năm").check();
    await box(other, "Năm").fill("2020");
    await save(other);
    await expectArrival(other, list, "Đã lưu hồ sơ “Bé Na”.");
    await openHistory(other, "Bé Na");
    await expect(doses(other).getByText("2019", { exact: true })).toBeVisible();

    await save(page);
    await expect(page.getByRole("alert")).toHaveText(beforeBirth);
    await expect(box(page, "Năm")).toBeFocused();
    await button(page, "Xoá mũi tiêm").click();
    await confirm(page.getByRole("dialog"), "Xoá mũi tiêm");
    await expectArrival(page, history, "Đã xoá mũi tiêm.");
    expect(await storedDoses(page)).toEqual([]);
  });

  test("does not bring back a dose that another tab deleted", async ({ page, context }) => {
    await openWith(page, { doses: [dose(1), dose(2, { freeProduct: "Lá Bạc" })] });
    await editDose(page).last().click();
    await box(page, "Ghi chú").fill("đang gõ dở");

    const other = await context.newPage();
    await openHistory(other, "Bé Na");
    await editDose(other).last().click();
    await button(other, "Xoá mũi tiêm").click();
    await confirm(other.getByRole("dialog"), "Xoá mũi tiêm");
    await expectArrival(other, history, "Đã xoá mũi tiêm.");

    await page.bringToFront();
    await save(page);
    await expect(page.getByRole("alert")).toHaveText("Chưa lưu được vì mũi tiêm này đã bị xoá.");
    await expect(box(page, "Ghi chú")).toHaveValue("đang gõ dở");
    expect(await storedDoses(page)).toMatchObject([{ id: id(2) }]);
    await page.reload();
    await expect(page).toHaveTitle("Không tìm thấy trang – VaxBook");
  });

  test("and adding one do not bring back a profile that another tab deleted", async ({
    page,
    context,
  }) => {
    await openWith(page, { historyStatus: "notFinished", doses: [dose(1)] });
    const adding = await context.newPage();
    await openHistory(adding, "Bé Na");
    await openDoseForm(adding);
    await disease(adding, "Sởi").check();
    await radio(adding, unknownDate).check();
    const reading = await context.newPage();
    await openHistory(reading, "Bé Na");
    await editDose(page).click();
    await box(page, "Ghi chú").fill("đang gõ dở");

    const other = await context.newPage();
    await open(other, "/ho-so", list);
    await edit(other, "Bé Na").click();
    await button(other, "Xoá hồ sơ").click();
    await confirm(other.getByRole("dialog"), "Xoá hồ sơ");
    await expectArrival(other, list, "Đã xoá hồ sơ “Bé Na”.");

    const gone = "Chưa lưu được vì hồ sơ này đã bị xoá.";
    await page.bringToFront();
    await save(page);
    await expect(page.getByRole("alert")).toHaveText(gone);
    await expect(box(page, "Ghi chú")).toHaveValue("đang gõ dở");
    await adding.bringToFront();
    await save(adding);
    await expect(adding.getByRole("alert")).toHaveText(gone);
    await expect(disease(adding, "Sởi")).toBeChecked();
    await reading.bringToFront();
    await button(reading, finished).click();
    await expect(reading.getByRole("alert")).toHaveText(gone);
    expect(await stored(page)).toEqual([]);
  });

  test("an unknown profile or dose gets the not-found page", async ({ page }) => {
    await openWith(page, {});
    const address = new URL(page.url()).pathname;
    for (const path of [
      "/ho-so/khong-co/mui-tiem",
      "/ho-so/khong-co/mui-tiem/moi",
      `${address}/khong-co`,
    ]) {
      // oxlint-disable-next-line no-await-in-loop
      await open(page, path, "Không tìm thấy trang");
    }
  });
});

test.describe("deleting a dose", () => {
  test("asks first, and leaves the others", async ({ page }) => {
    await openWith(page, { doses: [dose(1), dose(2)] });
    await editDose(page).first().click();
    await expectArrival(page, editDoseForm);
    const opener = button(page, "Xoá mũi tiêm");
    await expectCancellable(page, opener, "Xoá mũi tiêm này?");
    await opener.click();
    const dialog = page.getByRole("dialog");
    await expect(dialog).toHaveAccessibleDescription("Sau khi xoá không khôi phục được.");
    await confirm(dialog, "Xoá mũi tiêm");
    await expectArrival(page, history, "Đã xoá mũi tiêm.");
    expect(await storedDoses(page)).toEqual([dose(1)]);
  });

  test("a double tap on either button deletes one dose, and only after the question", async ({
    page,
  }) => {
    await openWith(page, { doses: [dose(1), dose(2)] });
    await editDose(page).first().click();
    await button(page, "Xoá mũi tiêm").dblclick();
    const dialog = page.getByRole("dialog");
    await expect(dialog).toBeVisible();
    await page.waitForTimeout(600);
    expect(await storedDoses(page)).toHaveLength(2);
    await dialog.getByRole("button", { name: "Xoá mũi tiêm" }).dblclick();
    await expect(doses(page)).toHaveCount(1);
    expect(await storedDoses(page)).toEqual([dose(1)]);
  });

  test("that fails says so, and works on the next try", async ({ page }) => {
    await openWith(page, { doses: [dose(1)] });
    await editDose(page).click();
    await breakStore(page, "put");
    await button(page, "Xoá mũi tiêm").click();
    const dialog = page.getByRole("dialog");
    await confirm(dialog, "Xoá mũi tiêm");
    await expect(dialog.getByRole("alert")).toHaveText("Chưa xoá được. Hãy thử lại.");
    expect(await storedDoses(page)).toHaveLength(1);
    await repairStore(page);
    await confirm(dialog, "Xoá mũi tiêm");
    await expectArrival(page, history, "Đã xoá mũi tiêm.");
  });
});

test("a failed save keeps the form and says that it is not saved", async ({ page }) => {
  await openWith(page, {});
  await openDoseForm(page);
  await disease(page, "Sởi").check();
  await fillDate(page, ["5", "3", "2020"]);
  await breakStore(page, "put");
  for (const note of ["mới", "sửa"]) {
    // oxlint-disable no-await-in-loop -- one after the other
    const before = await stored(page);
    await box(page, "Ghi chú").fill(note);
    await save(page);
    await expect(page.getByRole("alert")).toHaveText(notSaved);
    await expect(page.getByRole("status")).toHaveText("");
    await expect(box(page, "Ghi chú")).toHaveValue(note);
    await expect(disease(page, "Sởi")).toBeChecked();
    expect(await stored(page)).toEqual(before);
    await repairStore(page);
    await save(page);
    await expectArrival(page, history, saved);
    expect(await storedDoses(page)).toMatchObject([{ note }]);
    await editDose(page).click();
    await expectArrival(page, editDoseForm);
    await breakStore(page, "put");
    // oxlint-enable no-await-in-loop
  }
});

test("a newer layout in another tab asks for a reload, and the form stays", async ({
  page,
  context,
}) => {
  await openWith(page, {});
  await openDoseForm(page);
  await disease(page, "Sởi").check();
  await radio(page, unknownDate).check();
  await openNewerLayout(context);
  await page.bringToFront();
  await save(page);
  await expect(page.getByRole("alert")).toHaveText(
    "Chưa lưu được. VaxBook đã có bản mới. Hãy tải lại trang để tiếp tục. Nội dung bạn nhập trên trang này sẽ mất khi tải lại.",
  );
  await expect(disease(page, "Sởi")).toBeChecked();
});

const currentRuleSet = "/api/v1/ruleset/current";
const snapshots = "/rules/*.json";

test.describe("when the rule set does not load", () => {
  test.use({ requestsFail: true });
  const known = dose(1, {
    diseases: ["measles", "pertussis"],
    date: { precision: "month", value: "2020-03" },
    doseNumbers: { measles: 2 },
    freeProduct: "Mây Lam",
  });

  for (const [name, path, status] of [
    ["no network", currentRuleSet, undefined],
    ["a server error", currentRuleSet, 503],
    ["no snapshot", snapshots, 503],
  ] as const) {
    test(`the history shows the doses, and trying again works: ${name}`, async ({
      page,
      browserName,
    }) => {
      await page.route(path, (route) => (status ? route.fulfill({ status }) : route.abort()));
      await openWith(page, { doses: [known] });
      await expect(page.getByRole("alert")).toHaveText(unavailable);
      await expect(doses(page)).toHaveText("03/2020Mây LamSửa");
      await button(page, "Thử lại").click();
      await expect(page.getByRole("alert")).toHaveText(unavailable);
      await page.unrouteAll();
      await button(page, "Thử lại").press("Enter");
      await expect(doses(page)).toHaveText("Ho gà, Sởi (mũi 2)03/2020Mây LamSửa");
      await expect(page.getByText(unavailable)).toHaveCount(0);
      // The focus was on the button that went away, and goes on from its place.
      await expect(page.locator(":focus")).toHaveCount(1);
      await page.keyboard.press(nextControl(browserName));
      await expect(editDose(page)).toBeFocused();
    });
  }

  test("trying again keeps what was typed, and a dose needs a disease", async ({
    page,
    browserName,
  }) => {
    await page.route(currentRuleSet, (route) => route.abort());
    await openWith(page, {});
    await openDoseForm(page);
    await expect(page.getByRole("alert")).toHaveText(unavailable);
    await fillDate(page, ["5", "3", "2020"]);
    await box(page, "Ghi chú").fill("tay trái");
    await save(page);
    await expect(page.getByText(noDisease)).toBeVisible();
    await expect(page.getByRole("group", { name: "Bệnh" })).toBeFocused();
    await page.keyboard.press(nextControl(browserName));
    await expect(button(page, "Thử lại")).toBeFocused();
    expect(await storedDoses(page)).toEqual([]);

    await page.unrouteAll();
    await button(page, "Thử lại").click();
    await disease(page, "Ho gà").check();
    await expect(box(page, "Ngày")).toHaveValue("5");
    await expect(box(page, "Ghi chú")).toHaveValue("tay trái");
    await save(page);
    await expectArrival(page, history, saved);
    await expect(doses(page)).toHaveCount(1);
  });

  test("a stored dose can still be edited, and keeps its diseases", async ({ page }) => {
    await page.route(currentRuleSet, (route) => route.abort());
    await openWith(page, { doses: [known] });
    await editDose(page).click();
    await expect(page.getByRole("alert")).toHaveText(unavailable);
    await typedVaccine(page).fill("Cánh Bạc");
    await save(page);
    await expectArrival(page, history, saved);
    expect(await storedDoses(page)).toStrictEqual([{ ...known, freeProduct: "Cánh Bạc" }]);
  });
});

test("the doses do not wait for a rule set that hangs", async ({ page }) => {
  const held: Route[] = [];
  await page.route(currentRuleSet, (route) => void held.push(route));
  await openWith(page, { doses: [dose(1, { freeProduct: "Mây Lam" })] });
  await expect(doses(page)).toHaveText("Không nhớ ngàyMây LamSửa");
  await expect(page.getByText(loading)).toBeVisible();
  await editDose(page).click();
  await expectArrival(page, editDoseForm);
  await expect(page.getByText(loading)).toBeVisible();
  await box(page, "Ghi chú").fill("đang gõ");
  await Promise.all(held.map((route) => route.continue()));
  await expect(disease(page, "Ho gà")).toBeChecked();
  await expect(page.getByText(loading)).toHaveCount(0);
  await expect(box(page, "Ghi chú")).toHaveValue("đang gõ");
});

test("the next page has the names at once, without the notice for a moment", async ({ page }) => {
  await openWith(page, { doses: [dose(1)] });
  await expect(doses(page)).toContainText("Ho gà");
  await page.evaluate((text) => {
    new MutationObserver(() => {
      if (document.body.textContent.includes(text)) document.body.dataset.notice = "";
    }).observe(document.body, { childList: true, subtree: true });
  }, loading);
  await editDose(page).click();
  await expect(disease(page, "Ho gà")).toBeChecked();
  await page.getByRole("link", { name: "Huỷ" }).click();
  await expect(doses(page)).toContainText("Ho gà");
  await expect(page.locator("body[data-notice]")).toHaveCount(0);
});

test("a disease that the rule set no longer has stays with its dose", async ({ page }) => {
  await page.route(snapshots, async (route) => {
    const response = await route.fetch();
    const snapshot: Snapshot = await response.json();
    const diseases = snapshot.diseases.filter((other) => other.id !== "measles");
    await route.fulfill({ response, json: { ...snapshot, diseases } });
  });
  const old = dose(1, { diseases: ["measles", "pertussis"], doseNumbers: { measles: 2 } });
  await openWith(page, { doses: [old] });
  await expect(doses(page)).toHaveText(`Ho gà, ${noLonger} (mũi 2)Không nhớ ngàySửa`);

  // A dose that does not have it cannot get it.
  await openDoseForm(page);
  await expect(disease(page, "Ho gà")).toBeVisible();
  await expect(disease(page, noLonger)).toHaveCount(0);
  await page.getByRole("link", { name: "Huỷ" }).click();

  await editDose(page).click();
  await expectArrival(page, editDoseForm);
  await expect(disease(page, noLonger)).toBeChecked();
  await expect(box(page, `Mũi thứ mấy, ${noLonger}`)).toHaveValue("2");
  await box(page, "Số lô").fill("A1");
  await save(page);
  await expectArrival(page, history, saved);
  expect(await storedDoses(page)).toStrictEqual([{ ...old, lot: "A1" }]);

  await editDose(page).click();
  await button(page, "Xoá mũi tiêm").click();
  await confirm(page.getByRole("dialog"), "Xoá mũi tiêm");
  await expectArrival(page, history, "Đã xoá mũi tiêm.");
  expect(await storedDoses(page)).toEqual([]);
});

test.describe("axe finds nothing and nothing scrolls sideways", () => {
  test.use({ requestsFail: true });
  const long = "x".repeat(200);
  const longDose = dose(1, {
    diseases: ["hpv", "measles", "pertussis"],
    doseNumbers: { hpv: 999, measles: 999, pertussis: 999 },
    date: { precision: "day", value: "2020-03-15" },
    freeProduct: long,
    place: long,
    lot: long,
    note: long,
  });
  const many = Array.from({ length: 30 }, (_, i) => ({ ...longDose, id: id(i + 1) }));
  const states: Record<string, (page: Page) => Promise<void>> = {
    "on the empty history": (page) => openWith(page, { historyStatus: "notFinished" }),
    "on a long history with long texts": async (page) => {
      await openWith(page, { nickname: long, historyStatus: "notFinished", doses: many });
      await expect(page.getByText("HPV (mũi 999)").first()).toBeVisible();
    },
    "on the history without the disease list": async (page) => {
      await page.route(currentRuleSet, (route) => route.abort());
      await openWith(page, { doses: many });
      await expect(page.getByText(unavailable)).toBeVisible();
    },
    "on the history while the disease list loads": async (page) => {
      await page.route(currentRuleSet, () => {});
      await openWith(page, { doses: [longDose] });
      await expect(page.getByText(loading)).toBeVisible();
    },
    "on the history that could not be saved": async (page) => {
      await openWith(page, { historyStatus: "notFinished" });
      await page.waitForTimeout(600);
      await breakStore(page, "put");
      await button(page, finished).click();
      await expect(page.getByRole("alert")).toBeVisible();
    },
    "on the empty form": async (page) => {
      await openWith(page, {});
      await openDoseForm(page);
      await expect(disease(page, "Ho gà")).toBeVisible();
    },
    "on the form without the disease list": async (page) => {
      await page.route(currentRuleSet, (route) => route.abort());
      await openWith(page, {});
      await openDoseForm(page);
      await save(page);
      await expect(page.getByRole("alert")).toHaveCount(3);
    },
    "on the form with errors": async (page) => {
      await openWith(page, {});
      await openDoseForm(page);
      await save(page);
      await expect(page.getByRole("alert")).toHaveCount(2);
    },
    "on the form with a wrong number for every disease": async (page) => {
      await openWith(page, {});
      await openDoseForm(page);
      for (const name of ["Ho gà", "Sởi", "HPV"]) {
        // oxlint-disable no-await-in-loop -- one after the other
        await disease(page, name).check();
        await box(page, `Mũi thứ mấy, ${name}`).fill("0");
        // oxlint-enable no-await-in-loop
      }
      await save(page);
      await expect(page.getByRole("alert")).toHaveCount(4);
    },
    "on the edit form with long texts": async (page) => {
      await openWith(page, { doses: [longDose] });
      await editDose(page).click();
      await expect(disease(page, "Ho gà")).toBeChecked();
    },
    "with the dialog that deletes a dose": async (page) => {
      await openWith(page, { doses: [longDose] });
      await editDose(page).click();
      await button(page, "Xoá mũi tiêm").click();
      await expect(page.getByRole("dialog")).toBeVisible();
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
