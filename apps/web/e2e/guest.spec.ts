import { expect, type Locator, type Page } from "@playwright/test";
import type { GuestProfile } from "../src/guest";
import { expectAccessible, expectNoSidewaysScroll, open, test } from "./checks";
import {
  addDose,
  addFamily,
  box,
  breakStore,
  button,
  confirm,
  disclaimerPage,
  edit,
  editDoseForm,
  editForm,
  expectArrival,
  expectCancellable,
  familyForm,
  fillIn,
  history,
  list,
  newDoseForm,
  newFamily,
  notSaved,
  openNewerLayout,
  pregnancyForm,
  pregnancyLink,
  radio,
  repairStore,
  rewrite,
  save,
  stored,
  unreadable,
  step1,
} from "./guest-pages";

// The acceptance criteria of issue #144, through the pages of the real binary.
// test/guest.test.ts has the rules of the store itself, and doses.spec.ts the
// vaccination history.

const meForm = "Tạo hồ sơ của bạn";
const newMe = "/ho-so/moi?cho=ban-than";
const deleteEverything = "Xoá toàn bộ dữ liệu trên thiết bị này";

async function expectEmptyForm(page: Page) {
  await expect(box(page, "Biệt danh")).toHaveValue("");
  await expect(radio(page, "Đủ ngày, tháng, năm")).toBeChecked();
  for (const part of ["Ngày", "Tháng", "Năm"]) {
    // oxlint-disable-next-line no-await-in-loop
    await expect(box(page, part)).toHaveValue("");
  }
  await expect(page.getByRole("combobox", { name: /^Giới tính/ })).toHaveValue("");
  await expect(page.getByRole("radio", { checked: true })).toHaveCount(1);
}

test.describe("getting started", () => {
  test("both choices lead to the Me form and then to an empty family form", async ({ page }) => {
    await open(page, "/", "VaxBook");
    await page.getByRole("link", { name: "Bắt đầu" }).click();
    await expectArrival(page, step1);
    await page.getByRole("checkbox", { name: "Bản thân" }).check();
    await page.getByRole("checkbox", { name: "Người thân (con, bố mẹ…)" }).check();
    await button(page, "Tiếp tục").click();
    await expectArrival(page, meForm);

    await box(page, "Biệt danh").fill("Tôi");
    await box(page, "Ngày").fill("7");
    await box(page, "Tháng").fill("8");
    await box(page, "Năm").fill("1990");
    await page.getByRole("combobox", { name: /^Giới tính/ }).selectOption("Nữ");
    await radio(page, "Không nhớ lịch sử thời nhỏ").check();
    await save(page);
    await expectArrival(page, familyForm, "Đã lưu hồ sơ “Tôi”.");
    await expectEmptyForm(page);

    await fillIn(page, "Bé Na");
    await save(page);
    await expectArrival(page, list, "Đã lưu hồ sơ “Bé Na”.");
    await expect(page.getByRole("listitem")).toHaveText([/^Tôi/, /^Bé Na/]);
  });

  for (const [choice, form] of [
    ["Bản thân", meForm],
    ["Người thân (con, bố mẹ…)", familyForm],
  ] as const) {
    test(`only ${choice} leads to that form only`, async ({ page }) => {
      await open(page, "/bat-dau", step1);
      await page.getByRole("checkbox", { name: choice }).check();
      await button(page, "Tiếp tục").click();
      await expectArrival(page, form);
      await fillIn(page, "Tôi");
      await save(page);
      await expectArrival(page, list, "Đã lưu hồ sơ “Tôi”.");
    });
  }

  test("no choice shows an error and stays", async ({ page }) => {
    await open(page, "/bat-dau", step1);
    await button(page, "Tiếp tục").click();
    const first = page.getByRole("checkbox", { name: "Bản thân" });
    await expect(first).toBeFocused();
    await expect(first).toHaveAccessibleDescription("Hãy chọn ít nhất một mục.");
    await expect(page).toHaveTitle(`${step1} – VaxBook`);
  });

  test("with a profile on the device the start button leads to the list", async ({ page }) => {
    await addFamily(page, "Bé Na");
    await open(page, "/", "VaxBook");
    await page.getByRole("link", { name: "Bắt đầu" }).click();
    await expectArrival(page, list);
  });

  test("the Back button leads out of the pages that send the user on", async ({ page }) => {
    await open(page, "/", "VaxBook");
    await page.getByRole("link", { name: "Bắt đầu" }).click();
    await page.getByRole("checkbox", { name: "Bản thân" }).check();
    await button(page, "Tiếp tục").click();
    await expectArrival(page, meForm);
    // Leaves the form in the history, where it has nothing to ask later.
    await page.getByRole("link", { name: "Huỷ" }).click();
    await expectArrival(page, list);
    await page.getByRole("link", { name: "+ Thêm hồ sơ của bạn" }).click();
    await expectArrival(page, meForm);
    await fillIn(page, "Tôi");
    await save(page);
    await expectArrival(page, list, "Đã lưu hồ sơ “Tôi”.");
    // Past the list, the form, step 1 and then the home page.
    for (let back = 0; back < 3; back++) {
      // oxlint-disable no-await-in-loop -- one after the other
      await page.goBack();
      await expect(page.getByRole("heading", { level: 1, name: list })).toBeVisible();
      // oxlint-enable no-await-in-loop
    }
    await page.goBack();
    await expectArrival(page, "VaxBook");
  });

  test("an address without a known form leads to step 1", async ({ page }) => {
    await open(page, "/ho-so/moi?cho=ai-do", step1);
    await open(page, "/ho-so/moi", step1);
  });

  test("the Me form goes on to what comes next once there is a Me profile", async ({ page }) => {
    await open(page, `${newMe}&tiep=nguoi-than`, meForm);
    await fillIn(page, "Tôi");
    await save(page);
    await expectArrival(page, familyForm, "Đã lưu hồ sơ “Tôi”.");

    await open(page, `${newMe}&tiep=nguoi-than`, familyForm);
    await open(page, newMe, list);
    await expect(page.getByRole("link", { name: "+ Thêm hồ sơ của bạn" })).toHaveCount(0);
  });
});

test.describe("creating a profile", () => {
  test("the form for a second family member is empty", async ({ page }) => {
    await open(page, "/ho-so", list);
    await expect(page.getByText("Chưa có hồ sơ nào.")).toBeVisible();
    await expect(button(page, deleteEverything)).toBeVisible();
    await expect(page.getByRole("link", { name: "+ Thêm hồ sơ của bạn" })).toBeVisible();
    for (const nickname of ["Bé Na", "Bé Bi"]) {
      // oxlint-disable no-await-in-loop -- one after the other
      await page.getByRole("link", { name: "+ Thêm người thân" }).click();
      await expectArrival(page, familyForm);
      await expectEmptyForm(page);
      await box(page, "Biệt danh").fill(nickname);
      await box(page, "Ngày").fill("5");
      await box(page, "Tháng").fill("3");
      await box(page, "Năm").fill("2020");
      await radio(page, "Đã có mũi tiêm, tôi sẽ nhập").check();
      await save(page);
      await expectArrival(page, list, `Đã lưu hồ sơ “${nickname}”.`);
      // oxlint-enable no-await-in-loop
    }
  });

  test("a double tap on save stores one record, also with a second form after it", async ({
    page,
  }) => {
    await open(page, `${newMe}&tiep=nguoi-than`, meForm);
    await fillIn(page, "Tôi");
    await button(page, "Lưu").dblclick();
    await expect(page.getByRole("heading", { name: familyForm })).toBeVisible();
    // The second tap can land on the save button of the new form, which refuses it.
    await expectEmptyForm(page);
    expect(await stored(page)).toMatchObject([{ nickname: "Tôi" }]);
  });

  test("a double tap on save stores one record", async ({ page }) => {
    for (const [path, form] of [
      [newMe, meForm],
      [newFamily, familyForm],
    ] as const) {
      // oxlint-disable no-await-in-loop -- one after the other
      await open(page, path, form);
      await fillIn(page, form);
      await button(page, "Lưu").dblclick();
      await expect(edit(page, form)).toHaveCount(1);
      await open(page, "/ho-so", list);
      // oxlint-enable no-await-in-loop
    }
    expect(await stored(page)).toHaveLength(2);
  });

  // What is typed, and what the edit form shows after a reload.
  const levels = {
    "Đủ ngày, tháng, năm": { Ngày: "05", Tháng: "03", Năm: "2020" },
    "Chỉ tháng và năm": { Tháng: "03", Năm: "2020" },
    "Chỉ năm": { Năm: "2020" },
    "Không nhập": {},
  };
  for (const [level, typed] of Object.entries(levels)) {
    test(`a birth date as “${level}” survives a reload`, async ({ page }) => {
      await open(page, newFamily, familyForm);
      await fillIn(page, "Bé Na");
      await radio(page, level).check();
      await expect(page.getByRole("textbox")).toHaveCount(1 + Object.keys(typed).length);
      for (const [part, text] of Object.entries(typed)) {
        // oxlint-disable-next-line no-await-in-loop
        await box(page, part).fill(text);
      }
      await save(page);
      await expectArrival(page, list, "Đã lưu hồ sơ “Bé Na”.");
      await page.reload();
      await edit(page, "Bé Na").click();
      await expectArrival(page, editForm);
      await expect(radio(page, level)).toBeChecked();
      await expect(page.getByRole("textbox")).toHaveCount(1 + Object.keys(typed).length);
      for (const [part, text] of Object.entries(typed)) {
        // oxlint-disable-next-line no-await-in-loop
        await expect(box(page, part)).toHaveValue(text);
      }
    });
  }

  test("a changed level keeps what was typed, and a hidden box is not checked", async ({
    page,
  }) => {
    await open(page, newFamily, familyForm);
    await box(page, "Biệt danh").fill("Bé Na");
    await radio(page, "Chưa tiêm mũi nào").check();
    await box(page, "Ngày").fill("31");
    await box(page, "Tháng").fill("2");
    await box(page, "Năm").fill("2020");
    // With the keys, which also shows that focus stays on the choice.
    await radio(page, "Đủ ngày, tháng, năm").focus();
    await page.keyboard.press("ArrowDown");
    await expect(radio(page, "Chỉ tháng và năm")).toBeFocused();
    await page.keyboard.press("ArrowDown");
    await expect(radio(page, "Chỉ năm")).toBeFocused();
    await expect(radio(page, "Chỉ năm")).toBeChecked();
    await expect(box(page, "Ngày")).toHaveCount(0);
    await radio(page, "Đủ ngày, tháng, năm").check();
    await expect(box(page, "Ngày")).toHaveValue("31");
    await expect(box(page, "Tháng")).toHaveValue("2");
    await radio(page, "Chỉ năm").check();
    await save(page);
    await expectArrival(page, list, "Đã lưu hồ sơ “Bé Na”.");
    expect(await stored(page)).toMatchObject([{ birth: { precision: "year", value: "2020" } }]);
  });

  test("only the Me form offers the user's own details", async ({ page }) => {
    const tokens = async () => {
      const fields = page.locator("form :is(input:not([type=radio], [type=hidden]), select)");
      return fields.evaluateAll((all) => all.map((field) => field.getAttribute("autocomplete")));
    };
    await open(page, newMe, meForm);
    expect(await tokens()).toEqual(["off", "bday-day", "bday-month", "bday-year", "sex"]);
    await open(page, newFamily, familyForm);
    expect(await tokens()).toEqual(["off", "off", "off", "off", "off"]);
  });

  test("two tabs cannot both create a Me profile", async ({ page, context }) => {
    const tabs = [page, await context.newPage()];
    await Promise.all(
      tabs.map(async (tab, i) => {
        await open(tab, newMe, meForm);
        await fillIn(tab, `Tôi ${i}`);
      }),
    );
    await Promise.all(tabs.map(save));
    const answers = await Promise.all(
      tabs.map(async (tab) => {
        const answer = tab.getByText(/^(Đã lưu hồ sơ|Thiết bị này đã có hồ sơ của bạn\.)/);
        return (await answer.textContent())?.startsWith("Đã lưu") ? "saved" : "refused";
      }),
    );
    expect(new Set(answers)).toEqual(new Set(["saved", "refused"]));
    expect(await stored(page)).toHaveLength(1);
    // The refused form is still there, as typed.
    const refused = answers.indexOf("refused");
    await expect(box(tabs[refused] ?? page, "Biệt danh")).toHaveValue(`Tôi ${refused}`);
  });
});

/** Refused: focus is on the wrong field, which has the error, and nothing is lost. */
async function expectRefusal(page: Page, wrong: Locator, error: string) {
  await save(page);
  await expect(wrong).toBeFocused();
  await expect(page.getByText(error)).toBeVisible();
  await expect(page).toHaveURL(newFamily);
}

test.describe("a refused form", () => {
  const boxes = ["Ngày", "Tháng", "Năm"];
  const incomplete = "Hãy nhập ngày sinh, hoặc chọn “Không nhập”.";
  const notReal = "Ngày này không có thật. Hãy kiểm tra lại, hoặc chọn mức ít chi tiết hơn.";
  const badYear = "Năm cần đủ 4 chữ số, từ 1900 trở đi.";
  const inFuture = "Ngày sinh không thể sau hôm nay.";

  // The device is behind Vietnam, where it is already 1 March 2026.
  test.use({ timezoneId: "America/Los_Angeles" });
  test.beforeEach(async ({ page }) => {
    await page.clock.setFixedTime("2026-02-28T18:00:00Z");
    await open(page, newFamily, familyForm);
    await fillIn(page, "Bé Na");
  });

  for (const [level, typed, wrong, error] of [
    ["Đủ ngày, tháng, năm", ["", "", ""], "Ngày", incomplete],
    ["Đủ ngày, tháng, năm", ["5", " ", "2020"], "Tháng", incomplete],
    ["Đủ ngày, tháng, năm", ["31", "02", "2020"], "Ngày", notReal],
    ["Đủ ngày, tháng, năm", ["5", "13", "2020"], "Tháng", notReal],
    ["Đủ ngày, tháng, năm", ["5", "3", "1899"], "Năm", badYear],
    ["Đủ ngày, tháng, năm", ["5", "3", "20"], "Năm", badYear],
    ["Đủ ngày, tháng, năm", ["2", "3", "2026"], "Ngày", inFuture],
    ["Chỉ tháng và năm", ["", "13", "2020"], "Tháng", notReal],
    ["Chỉ tháng và năm", ["", "4", "2026"], "Tháng", inFuture],
    ["Chỉ năm", ["", "", ""], "Năm", incomplete],
    ["Chỉ năm", ["", "", "20200"], "Năm", badYear],
    ["Chỉ năm", ["", "", "2027"], "Năm", inFuture],
    ["Chỉ năm", ["", "", "2200"], "Năm", inFuture],
  ] as const) {
    test(`with the birth date ${typed.join("/")} as “${level}”`, async ({ page }) => {
      await radio(page, "Đủ ngày, tháng, năm").check();
      for (const [i, text] of typed.entries()) {
        // oxlint-disable-next-line no-await-in-loop
        await box(page, boxes[i] ?? "").fill(text);
      }
      await radio(page, level).check();
      await expectRefusal(page, box(page, wrong), error);
      await expect(box(page, wrong)).toHaveAccessibleDescription(`Năm gồm 4 chữ số. ${error}`);

      await expect(box(page, "Biệt danh")).toHaveValue("Bé Na");
      await expect(radio(page, "Chưa tiêm mũi nào")).toBeChecked();
      await expect(radio(page, level)).toBeChecked();
      await radio(page, "Đủ ngày, tháng, năm").check();
      for (const [i, text] of typed.entries()) {
        // oxlint-disable-next-line no-await-in-loop
        await expect(box(page, boxes[i] ?? "")).toHaveValue(text);
      }
      await open(page, "/ho-so", list);
      expect(await stored(page)).toEqual([]);
    });
  }

  for (const nickname of ["", "   "]) {
    test(`with the nickname “${nickname}”`, async ({ page }) => {
      await box(page, "Biệt danh").fill(nickname);
      await expectRefusal(page, box(page, "Biệt danh"), "Hãy nhập biệt danh.");
      await expect(box(page, "Biệt danh")).toHaveAccessibleDescription(/Hãy nhập biệt danh\.$/);
      await expect(box(page, "Biệt danh")).toHaveValue(nickname);
    });
  }

  test("announces the error also when the wrong field has focus already", async ({ page }) => {
    await box(page, "Biệt danh").fill("");
    await box(page, "Biệt danh").press("Enter");
    await expect(page.getByRole("alert")).toHaveText("Hãy nhập biệt danh.");
    await expect(box(page, "Biệt danh")).toBeFocused();
  });

  test("with no history status, and then with more", async ({ page }) => {
    await page.reload();
    await box(page, "Biệt danh").fill("Bé Na");
    await radio(page, "Không nhập").check();
    await expectRefusal(page, radio(page, "Đã có mũi tiêm, tôi sẽ nhập"), "Hãy chọn một mục.");
    await expect(
      page.getByRole("radiogroup", { name: "Tình trạng lịch sử tiêm" }),
    ).toHaveAccessibleDescription("Hãy chọn một mục.");
    // The first wrong field takes the focus.
    await box(page, "Biệt danh").fill("");
    await expectRefusal(page, box(page, "Biệt danh"), "Hãy nhập biệt danh.");
  });

  for (const [level, typed] of [
    ["Đủ ngày, tháng, năm", { Ngày: "1", Tháng: "3", Năm: "2026" }],
    ["Chỉ tháng và năm", { Tháng: "3", Năm: "2026" }],
    ["Chỉ năm", { Năm: "2026" }],
  ] as const) {
    test(`is not one with the current date as “${level}”`, async ({ page }) => {
      await radio(page, level).check();
      for (const [part, text] of Object.entries(typed)) {
        // oxlint-disable-next-line no-await-in-loop
        await box(page, part).fill(text);
      }
      await save(page);
      await expectArrival(page, list, "Đã lưu hồ sơ “Bé Na”.");
    });
  }
});

test.describe("on a device in another time zone", () => {
  test.use({ timezoneId: "America/Los_Angeles" });

  test("a stored profile is exactly the record of the data file", async ({ page }) => {
    // Already 1 March in Vietnam.
    await page.clock.setFixedTime("2026-02-28T18:00:00Z");
    await open(page, newFamily, familyForm);
    await box(page, "Biệt danh").fill(" Bé Na ");
    await box(page, "Ngày").fill("5");
    await box(page, "Tháng").fill("3");
    await box(page, "Năm").fill("2020");
    await radio(page, "Đã có mũi tiêm, tôi sẽ nhập").check();
    await save(page);
    await expectArrival(page, list, "Đã lưu hồ sơ “Bé Na”.");
    const [created] = await stored(page);
    const id = created?.id ?? "";
    expect(id).toMatch(/^[0-9a-f]{8}-[0-9a-f]{4}-7[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/);
    const record: GuestProfile = {
      id,
      nickname: "Bé Na",
      is_self: false,
      birth: { precision: "day", value: "2020-03-05" },
      historyStatus: "notFinished",
      historyStatusAt: "2026-03-01",
      doses: [],
      declarations: [],
    };
    expect(created).toStrictEqual(record);

    // Later, an edit keeps the day while the status stays the same.
    await page.clock.setFixedTime("2026-05-31T18:00:00Z");
    await edit(page, "Bé Na").click();
    await expectArrival(page, editForm);
    await expect(radio(page, "Tôi đã nhập xong")).toHaveCount(0);
    await page.getByRole("combobox", { name: /^Giới tính/ }).selectOption("Nữ");
    await save(page);
    await expectArrival(page, list, "Đã lưu hồ sơ “Bé Na”.");
    expect(await stored(page)).toStrictEqual([{ ...record, sex: "female" }]);

    // A new status takes the new day, and a blank sex leaves no member.
    await edit(page, "Bé Na").click();
    await expect(page.getByRole("combobox", { name: /^Giới tính/ })).toHaveValue("female");
    await page.getByRole("combobox", { name: /^Giới tính/ }).selectOption("Để trống");
    await radio(page, "Chưa tiêm mũi nào").check();
    await save(page);
    await expectArrival(page, list, "Đã lưu hồ sơ “Bé Na”.");
    expect(await stored(page)).toStrictEqual([
      { ...record, historyStatus: "notVaccinated", historyStatusAt: "2026-06-01" },
    ]);
  });
});

test.describe("editing a profile", () => {
  test("offers “Tôi đã nhập xong” only where it is stored, and keeps it", async ({ page }) => {
    const day = "2025-01-01";
    await addFamily(page, "Bé Na");
    await rewrite(page, { historyStatus: "finished", historyStatusAt: day });
    await edit(page, "Bé Na").click();
    await expectArrival(page, editForm);
    await expect(radio(page, "Tôi đã nhập xong")).toBeChecked();
    await box(page, "Biệt danh").fill("Na");
    await save(page);
    await expectArrival(page, list, "Đã lưu hồ sơ “Na”.");
    expect(await stored(page)).toMatchObject([
      { nickname: "Na", historyStatus: "finished", historyStatusAt: day },
    ]);
  });

  test("does not undo a status that another tab changed", async ({ page, context }) => {
    await addFamily(page, "Bé Na");
    await edit(page, "Bé Na").click();
    await expectArrival(page, editForm);
    await box(page, "Biệt danh").fill("Na");

    const other = await context.newPage();
    await open(other, "/ho-so", list);
    await edit(other, "Bé Na").click();
    await radio(other, "Không nhớ lịch sử thời nhỏ").check();
    await save(other);
    await expectArrival(other, list, "Đã lưu hồ sơ “Bé Na”.");

    await save(page);
    await expectArrival(page, list, "Đã lưu hồ sơ “Na”.");
    expect(await stored(page)).toMatchObject([
      { nickname: "Na", historyStatus: "forgotChildhood" },
    ]);
  });

  test("another tab that deletes everything leaves the open forms alone", async ({
    page,
    context,
  }) => {
    await addFamily(page, "Bé Na");
    await edit(page, "Bé Na").click();
    await expectArrival(page, editForm);
    await box(page, "Biệt danh").fill("Na đang gõ dở");
    const adding = await context.newPage();
    await open(adding, newFamily, familyForm);
    await box(adding, "Biệt danh").fill("Bi đang gõ dở");

    const other = await context.newPage();
    await addFamily(other, "Bé Bi");
    await button(other, deleteEverything).click();
    await confirm(other.getByRole("dialog"), "Xoá toàn bộ");
    await expectArrival(other, "VaxBook", "Đã xoá toàn bộ dữ liệu trên thiết bị này.");

    await adding.bringToFront();
    await expect(box(adding, "Biệt danh")).toHaveValue("Bi đang gõ dở");
    await page.bringToFront();
    await expect(box(page, "Biệt danh")).toHaveValue("Na đang gõ dở");

    // Saving does not bring the deleted profile back, and keeps the form too.
    await save(page);
    await expect(page.getByRole("alert")).toHaveText("Chưa lưu được vì hồ sơ này đã bị xoá.");
    await expect(box(page, "Biệt danh")).toHaveValue("Na đang gõ dở");
    expect(await stored(page)).toEqual([]);
  });

  test("an unknown profile gets the not-found page", async ({ page }) => {
    await open(page, "/ho-so/khong-co/sua", "Không tìm thấy trang");
    await expect(page).toHaveTitle("Không tìm thấy trang – VaxBook");
    await page.getByRole("link", { name: "Về trang chủ" }).click();
    await expectArrival(page, "VaxBook");
  });
});

test.describe("deleting", () => {
  test("one profile asks first, and leaves the others", async ({ page }) => {
    await addFamily(page, "Bé Na");
    await addFamily(page, "Bé Bi");
    await edit(page, "Bé Na").click();
    await expectArrival(page, editForm);
    const opener = button(page, "Xoá hồ sơ");
    await expectCancellable(page, opener, "Xoá hồ sơ “Bé Na”?");

    await opener.click();
    const dialog = page.getByRole("dialog");
    await expect(dialog).toHaveAccessibleDescription(
      "Toàn bộ lịch sử tiêm của hồ sơ này sẽ bị xoá và không khôi phục được.",
    );
    await confirm(dialog, "Xoá hồ sơ");
    await expectArrival(page, list, "Đã xoá hồ sơ “Bé Na”.");
    await expect(page.getByRole("listitem")).toHaveText([/^Bé Bi/]);
    expect(await stored(page)).toMatchObject([{ nickname: "Bé Bi" }]);
  });

  test("everything asks first, and leaves nothing", async ({ page }) => {
    await addFamily(page, "Bé Na");
    await addFamily(page, "Bé Bi");
    const opener = button(page, deleteEverything);
    await expectCancellable(page, opener, `${deleteEverything}?`);

    await opener.click();
    const dialog = page.getByRole("dialog");
    await expect(dialog).toHaveAccessibleDescription(
      "Mọi hồ sơ và lịch sử tiêm trên thiết bị này sẽ bị xoá và không khôi phục được.",
    );
    await confirm(dialog, "Xoá toàn bộ");
    await expectArrival(page, "VaxBook", "Đã xoá toàn bộ dữ liệu trên thiết bị này.");
    expect(await stored(page)).toEqual([]);
    await open(page, "/ho-so", list);
    await expect(page.getByText("Chưa có hồ sơ nào.")).toBeVisible();
  });

  test("a double click on the button that asks deletes nothing", async ({ page }) => {
    await page.setViewportSize({ width: 1440, height: 900 });
    await addFamily(page, "Bé Na");
    // Without the status line, which moves the page down.
    await open(page, "/ho-so", list);
    const opener = button(page, deleteEverything);
    const dialog = page.getByRole("dialog");
    const openerBox = await opener.boundingBox();
    await opener.click();
    const remove = dialog.getByRole("button", { name: "Xoá toàn bộ" });
    const deleteBox = await remove.boundingBox();
    await dialog.getByRole("button", { name: "Huỷ" }).click();
    if (!openerBox || !deleteBox) throw new Error("a button has no box");
    // Centre the dialog's delete button at the height of the opener.
    const height =
      900 + Math.round(2 * (openerBox.y - deleteBox.y) + openerBox.height - deleteBox.height);
    await page.setViewportSize({ width: 1440, height });
    const below = await opener.boundingBox();
    await opener.click();
    const above = await remove.boundingBox();
    await dialog.getByRole("button", { name: "Huỷ" }).click();
    if (!below || !above) throw new Error("a button has no box");
    const left = Math.max(below.x, above.x);
    const right = Math.min(below.x + below.width, above.x + above.width);
    const top = Math.max(below.y, above.y);
    const bottom = Math.min(below.y + below.height, above.y + above.height);
    expect(right - left).toBeGreaterThan(2);
    expect(bottom - top).toBeGreaterThan(2);

    // Past the guards that the dialogs opened above have started.
    await page.waitForTimeout(600);
    await page.mouse.dblclick((left + right) / 2, (top + bottom) / 2, { delay: 50 });
    await expect(dialog).toBeVisible();
    // Time for a deletion to show, if there was one.
    await page.waitForTimeout(600);
    await expect(dialog).toBeVisible();
    expect(await stored(page)).toHaveLength(1);
    await confirm(dialog, "Xoá toàn bộ");
    await expectArrival(page, "VaxBook", "Đã xoá toàn bộ dữ liệu trên thiết bị này.");
  });

  test("that fails says so, and works on the next try", async ({ page }) => {
    await addFamily(page, "Bé Na");
    for (const [method, opener, answer] of [
      ["clear", deleteEverything, "Xoá toàn bộ"],
      ["delete", "Xoá hồ sơ", "Xoá hồ sơ"],
    ] as const) {
      // oxlint-disable no-await-in-loop -- one after the other
      await breakStore(page, method);
      if (method === "delete") await edit(page, "Bé Na").click();
      await button(page, opener).click();
      const dialog = page.getByRole("dialog");
      await confirm(dialog, answer);
      await expect(dialog.getByRole("alert")).toHaveText("Chưa xoá được. Hãy thử lại.");
      expect(await stored(page)).toHaveLength(1);
      await repairStore(page);
      if (method === "clear") {
        await dialog.getByRole("button", { name: "Huỷ" }).click();
        // The next question starts without the error of the last one.
        await button(page, opener).click();
        await expect(dialog).toBeVisible();
        await expect(dialog.getByRole("alert")).toHaveCount(0);
        await dialog.getByRole("button", { name: "Huỷ" }).click();
      } else await confirm(dialog, answer);
      // oxlint-enable no-await-in-loop
    }
    await expectArrival(page, list, "Đã xoá hồ sơ “Bé Na”.");
    expect(await stored(page)).toEqual([]);
  });
});

test.describe("when the store fails", () => {
  test("a failed save keeps the form and says that it is not saved", async ({ page }) => {
    await addFamily(page, "Bé Na");
    for (const [method, nickname, path, form] of [
      ["add", "Bé Bi", "+ Thêm người thân", familyForm],
      ["put", "Na", "Sửa hồ sơ “Bé Na”", editForm],
    ] as const) {
      // oxlint-disable no-await-in-loop -- one after the other
      const before = await stored(page);
      await breakStore(page, method);
      await page.getByRole("link", { name: path }).click();
      await expectArrival(page, form);
      await fillIn(page, nickname);
      await save(page);
      await expect(page.getByRole("alert")).toHaveText(notSaved);
      await expect(page.getByRole("status")).toHaveText("");
      await expect(box(page, "Biệt danh")).toHaveValue(nickname);
      await expect(radio(page, "Chưa tiêm mũi nào")).toBeChecked();
      expect(await stored(page)).toEqual(before);

      await repairStore(page);
      await save(page);
      await expectArrival(page, list, `Đã lưu hồ sơ “${nickname}”.`);
      // oxlint-enable no-await-in-loop
    }
  });

  test("a failed read says so, and another try works", async ({ page }) => {
    await addFamily(page, "Bé Na");
    await breakStore(page, "get");
    await edit(page, "Bé Na").click();
    await expectArrival(page, unreadable);
    await repairStore(page);
    await button(page, "Thử lại").click();
    await expectArrival(page, editForm);
    await expect(box(page, "Biệt danh")).toHaveValue("Bé Na");
  });

  test("another try that finds a newer layout moves focus to that page", async ({
    page,
    context,
  }) => {
    await addFamily(page, "Bé Na");
    await breakStore(page, "get");
    await edit(page, "Bé Na").click();
    await expectArrival(page, unreadable);
    await openNewerLayout(context);
    await page.bringToFront();
    await button(page, "Thử lại").click();
    await expectArrival(page, "VaxBook đã có bản mới");
  });

  test("another try works also after the browser closed the connection", async ({ page }) => {
    // Keeps the connection of the app, to close it as the browser would.
    await page.addInitScript(() => {
      const real = Reflect.get(IDBFactory.prototype, "open");
      IDBFactory.prototype.open = function (...args) {
        const opening = Reflect.apply(real, this, args);
        opening.addEventListener("success", () => {
          Reflect.set(globalThis, "connection", opening.result);
        });
        return opening;
      };
    });
    await addFamily(page, "Bé Na");
    await page.evaluate(() => Reflect.get(globalThis, "connection").close());
    await edit(page, "Bé Na").click();
    await expectArrival(page, unreadable);
    await button(page, "Thử lại").click();
    await expectArrival(page, editForm);
    await expect(box(page, "Biệt danh")).toHaveValue("Bé Na");
  });

  test("the home page still opens", async ({ page }) => {
    await page.addInitScript(() => {
      IDBFactory.prototype.open = () => {
        throw new DOMException("no storage", "UnknownError");
      };
    });
    await open(page, "/", "VaxBook");
    await page.getByRole("link", { name: "Bắt đầu" }).click();
    await expectArrival(page, unreadable);
  });

  test("a newer layout in another tab asks for a reload, and the form stays", async ({
    page,
    context,
  }) => {
    await addFamily(page, "Bé Na");
    await page.getByRole("link", { name: "+ Thêm người thân" }).click();
    await expectArrival(page, familyForm);
    await fillIn(page, "Bé Bi");
    await openNewerLayout(context);

    let loads = 0;
    page.on("load", () => loads++);
    await page.bringToFront();
    await save(page);
    await expect(page.getByRole("alert")).toHaveText(
      "Chưa lưu được. VaxBook đã có bản mới. Hãy tải lại trang để tiếp tục. Nội dung bạn nhập trên trang này sẽ mất khi tải lại.",
    );
    await expect(box(page, "Biệt danh")).toHaveValue("Bé Bi");
    await expect(page).toHaveURL(newFamily);

    // A page that has to read says so too, and reloads only when asked.
    await page.getByRole("link", { name: "Huỷ" }).click();
    await expectArrival(page, "VaxBook đã có bản mới");
    await expect(page.getByText("Hãy tải lại trang để tiếp tục.")).toBeVisible();
    expect(loads).toBe(0);
    await button(page, "Tải lại trang").click();
    await expect.poll(() => loads).toBe(1);
  });
});

test.describe("axe finds nothing and nothing scrolls sideways", () => {
  const long = "x".repeat(200);
  const states: Record<string, (page: Page) => Promise<void>> = {
    "on step 1": (page) => open(page, "/bat-dau", step1),
    "on step 1 with an error": async (page) => {
      await open(page, "/bat-dau", step1);
      await button(page, "Tiếp tục").click();
      await expect(page.getByText("Hãy chọn ít nhất một mục.")).toBeVisible();
    },
    "on the empty form": (page) => open(page, newMe, meForm),
    "on the form with errors": async (page) => {
      await open(page, newFamily, familyForm);
      await save(page);
      await expect(page.locator("form").getByText(/^Hãy /)).toHaveCount(3);
    },
    "on the empty list": (page) => open(page, "/ho-so", list),
    "on the list with a long nickname": (page) => addFamily(page, long),
    "on the edit form": async (page) => {
      await addFamily(page, long);
      await edit(page, long).click();
      await expectArrival(page, editForm);
    },
    "with the dialog that deletes a profile": async (page) => {
      await addFamily(page, "Bé Na");
      await edit(page, "Bé Na").click();
      await button(page, "Xoá hồ sơ").click();
      await expect(page.getByRole("dialog")).toBeVisible();
    },
    "with the dialog that deletes everything": async (page) => {
      await addFamily(page, long);
      await button(page, deleteEverything).click();
      await expect(page.getByRole("dialog")).toBeVisible();
    },
    "on the form that could not be saved": async (page) => {
      await open(page, "/ho-so", list);
      await breakStore(page, "add");
      await page.getByRole("link", { name: "+ Thêm người thân" }).click();
      await expectArrival(page, familyForm);
      await fillIn(page, long);
      await save(page);
      await expect(page.getByRole("alert")).toBeVisible();
    },
    "on the storage error page": async (page) => {
      await page.addInitScript(() => {
        IDBFactory.prototype.open = () => {
          throw new DOMException("no storage", "UnknownError");
        };
      });
      await open(page, "/ho-so", unreadable);
    },
  };
  test("a long nickname fits in the dialog that deletes it", async ({ page }) => {
    await addFamily(page, long);
    await edit(page, long).click();
    await button(page, "Xoá hồ sơ").click();
    await expect(page.getByRole("dialog")).toBeVisible();
    await expectNoSidewaysScroll(page);
  });

  for (const [name, reach] of Object.entries(states)) {
    test(name, async ({ page }) => {
      await reach(page);
      await page.evaluate(() => document.fonts.ready);
      await expectNoSidewaysScroll(page);
      await expectAccessible(page);
    });
  }
});

test("a double tap on save does not open the dialog that deletes everything", async ({ page }) => {
  await addFamily(page, "Bé Na");
  await edit(page, "Bé Na").click();
  await expectArrival(page, editForm);
  // High enough to show the end of the list on every device.
  await page.setViewportSize({ width: page.viewportSize()?.width ?? 320, height: 1200 });
  // The list as it is after a save, with its status line.
  await save(page);
  await expectArrival(page, list, "Đã lưu hồ sơ “Bé Na”.");
  const opener = await button(page, deleteEverything).boundingBox();
  if (!opener) throw new Error("the button has no box");
  await edit(page, "Bé Na").click();
  await expectArrival(page, editForm);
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

test("step 1 and the list say where the data is", async ({ page }) => {
  const notice =
    "Dữ liệu chỉ lưu trên thiết bị này, có thể mất nếu xoá dữ liệu trình duyệt. Trình duyệt có thể tự xoá nếu lâu không mở hoặc khi dùng chế độ ẩn danh; người khác dùng chung thiết bị có thể xem được.";
  await open(page, "/bat-dau", step1);
  await expect(page.getByText(notice)).toBeVisible();
  await addFamily(page, "Bé Na");
  await expect(page.getByText(notice)).toBeVisible();
});

test("only the history and the forms of a dose request the rule set, and no page the engine", async ({
  page,
}) => {
  const requested: string[] = [];
  page.on("request", (request) => requested.push(new URL(request.url()).pathname));
  // e2e/engine.spec.ts shows that the words match what a load of the engine requests.
  const ofTheEngine = () => requested.filter((path) => /engine|rule|\/api\//.test(path));

  await open(page, "/", "VaxBook");
  await open(page, "/bat-dau", step1);
  await page.getByRole("link", { name: "Mở tệp dữ liệu" }).click();
  await expectArrival(page, "Mở tệp dữ liệu");
  await open(page, newMe, meForm);
  await addFamily(page, "Bé Na");
  await edit(page, "Bé Na").click();
  await expectArrival(page, editForm);
  await pregnancyLink(page).click();
  await expectArrival(page, pregnancyForm);
  await page.reload();
  await expect(page.getByRole("heading", { name: pregnancyForm })).toBeVisible();
  await radio(page, "Dự định mang thai").check();
  await save(page);
  await expectArrival(page, disclaimerPage, "Đã lưu hồ sơ “Bé Na”.");
  await page.waitForLoadState("networkidle");
  expect(requested).toContain("/bat-dau");
  expect(ofTheEngine()).toEqual([]);

  // Each of them, opened at its address, asks for it once.
  const ruleSet = ["/api/v1/ruleset/current", expect.stringMatching(/^\/rules\/[^/]+\.json$/)];
  await addDose(page, "Bé Na");
  await page.getByRole("listitem").getByRole("link", { name: "Sửa" }).click();
  await expectArrival(page, editDoseForm);
  const editAddress = new URL(page.url()).pathname;
  for (const [address, heading] of [
    [editAddress.replace(/\/[^/]+$/, ""), history],
    [editAddress.replace(/[^/]+$/, "moi"), newDoseForm],
    [editAddress, editDoseForm],
  ] as const) {
    // oxlint-disable no-await-in-loop -- one after the other
    requested.length = 0;
    await open(page, address, heading);
    await page.waitForLoadState("networkidle");
    expect(ofTheEngine()).toEqual(ruleSet);
    // oxlint-enable no-await-in-loop
  }
  // The names stay for the life of the page.
  await page.getByRole("link", { name: "Huỷ" }).click();
  await expectArrival(page, history);
  await expect(page.getByText("Ho gà")).toBeVisible();
  await page.waitForLoadState("networkidle");
  expect(ofTheEngine()).toEqual(ruleSet);
});
