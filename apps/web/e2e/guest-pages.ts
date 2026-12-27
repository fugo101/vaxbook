import { type BrowserContext, expect, type Locator, type Page } from "@playwright/test";
import type { GuestProfile } from "../src/guest";
import { open } from "./checks";

// The guest pages as a user finds them, and the store behind them.

export const step1 = "Bạn muốn theo dõi lịch tiêm cho ai?";
export const list = "Hồ sơ tiêm chủng";
export const familyForm = "Thêm người thân";
export const editForm = "Sửa hồ sơ";
export const history = "Lịch sử tiêm";
export const newDoseForm = "Thêm mũi tiêm";
export const editDoseForm = "Sửa mũi tiêm";
export const pregnancyForm = "Mang thai";
export const recordForm = "Ghi nhận về một bệnh";
export const advicePage = "Gợi ý tiêm";
export const disclaimerPage = "Trước khi xem gợi ý";
export const unreadable = "Không đọc được dữ liệu trên thiết bị này";
export const newFamily = "/ho-so/moi?cho=nguoi-than";
export const notSaved = "Chưa lưu được. Nội dung bạn nhập vẫn còn trên trang này. Hãy thử lại.";

export const button = (page: Page, name: string) => page.getByRole("button", { name, exact: true });
export const box = (page: Page, name: string) => page.getByRole("textbox", { name, exact: true });
export const radio = (page: Page, name: string) => page.getByRole("radio", { name, exact: true });
export const vaccine = (page: Page) =>
  page.getByRole("combobox", { name: "Tên vaccine", exact: true });
export const typedVaccine = (page: Page) => box(page, "Nhập tên vaccine");
export const otherVaccine = "Vaccine khác (tự nhập)";

export async function typeVaccine(page: Page, name: string) {
  await vaccine(page).selectOption({ label: otherVaccine });
  await typedVaccine(page).fill(name);
}

export const save = (page: Page) => button(page, "Lưu").click();
export const edit = (page: Page, nickname: string) =>
  page.getByRole("link", { name: `Sửa hồ sơ “${nickname}”` });

/** The key that moves the focus. In Safari, Tab alone passes over links and buttons. */
export const nextControl = (browserName: string) => (browserName === "webkit" ? "Alt+Tab" : "Tab");

/**
 * The page after a navigation: focus on its heading, its title, its status line.
 * Before typing there too: in WebKit, text typed while the heading takes the focus
 * is lost.
 */
export async function expectArrival(page: Page, heading: string, status = "") {
  await expect(page.getByRole("heading", { level: 1, name: heading, exact: true })).toBeFocused();
  await expect(page).toHaveTitle(heading === "VaxBook" ? heading : `${heading} – VaxBook`);
  await expect(page.getByRole("status")).toHaveText(status);
}

/** Fills what the form needs, with no birth date. */
export async function fillIn(page: Page, nickname: string) {
  await box(page, "Biệt danh").fill(nickname);
  await radio(page, "Không nhập").check();
  await radio(page, "Chưa tiêm mũi nào").check();
}

/** Types a date of day precision. */
export async function fillDate(page: Page, [day, month, year]: readonly [string, string, string]) {
  await box(page, "Ngày").fill(day);
  await box(page, "Tháng").fill(month);
  await box(page, "Năm").fill(year);
}

/** Adds a family member through the form, and ends on the list. */
export async function addFamily(page: Page, nickname: string) {
  await open(page, newFamily, familyForm);
  await fillIn(page, nickname);
  await save(page);
  await expectArrival(page, list, `Đã lưu hồ sơ “${nickname}”.`);
}

export async function openHistory(page: Page, nickname: string) {
  await open(page, "/ho-so", list);
  await page.getByRole("link", { name: `Lịch sử tiêm của “${nickname}”` }).click();
  await expectArrival(page, history);
}

/** The link on the edit form to the pregnancy page. */
export const pregnancyLink = (page: Page) =>
  page.getByRole("link", { name: "Mang thai", exact: true });

export const openDoseForm = async (page: Page) => {
  await page.getByRole("link", { name: "Thêm mũi tiêm" }).click();
  await expectArrival(page, newDoseForm);
};

/** Adds a dose for pertussis with no date remembered, and ends on the history. */
export async function addDose(page: Page, nickname: string) {
  await openHistory(page, nickname);
  await openDoseForm(page);
  await page.getByRole("checkbox", { name: "Ho gà" }).check();
  await radio(page, "Không nhớ ngày, nhưng chắc chắn đã tiêm").check();
  await save(page);
  await expectArrival(page, history, "Đã lưu mũi tiêm.");
}

/** The records of a disease as the form names them (spec F04.6). */
export const kinds = {
  confirmedNotVaccinated: "Chưa tiêm mũi nào",
  unknown: "Không nhớ đã tiêm hay chưa",
  immune: "Đã có miễn dịch (xét nghiệm / đã mắc)",
  doctorAdvisedAgainst: "Bác sĩ khuyên không tiêm",
  postponedUntil: "Hoãn đến một ngày",
  declined: "Tôi chọn không tiêm lúc này",
} as const;
export const deleteRecord = "Xoá ghi nhận này";

/** Answers an open dialog, which takes no answer in its first half second. */
export async function confirm(dialog: Locator, name: string) {
  await dialog.page().waitForTimeout(600);
  await dialog.getByRole("button", { name }).click();
}

/** The records on the device. Only for a page that has opened the store already. */
export const stored = (page: Page) =>
  page.evaluate(
    () =>
      new Promise<GuestProfile[]>((resolve, reject) => {
        const opening = indexedDB.open("vaxbook");
        opening.addEventListener("error", () => reject(opening.error));
        opening.addEventListener("success", () => {
          const db = opening.result;
          const reading = db.transaction("profiles").objectStore("profiles").getAll();
          reading.addEventListener("success", () => resolve(reading.result));
          db.close();
        });
      }),
  );

/** Changes the only record on the device, for a state that no page makes or that takes long to type. */
export const rewrite = (page: Page, changes: Partial<GuestProfile>) =>
  page.evaluate(
    (members) =>
      new Promise<void>((resolve, reject) => {
        const opening = indexedDB.open("vaxbook");
        opening.addEventListener("error", () => reject(opening.error));
        opening.addEventListener("success", () => {
          const db = opening.result;
          const change = db.transaction("profiles", "readwrite");
          const profiles = change.objectStore("profiles");
          const reading = profiles.getAll();
          reading.addEventListener("success", () => {
            profiles.put({ ...reading.result[0], ...members });
          });
          change.addEventListener("complete", () => resolve());
          db.close();
        });
      }),
    changes,
  );

/** Until the repair, a call of the store does not finish, as when the disk is full. */
export const breakStore = (
  page: Page,
  method: "add" | "put" | "delete" | "clear" | "get" | "getAll",
) =>
  page.evaluate((name) => {
    const store = IDBObjectStore.prototype;
    const real = Reflect.get(store, name);
    Reflect.set(store, name, function (this: IDBObjectStore, ...args: unknown[]) {
      const request = Reflect.apply(real, this, args);
      this.transaction.abort();
      return request;
    });
    Reflect.set(globalThis, "repairStore", () => Reflect.set(store, name, real));
  }, method);
export const repairStore = (page: Page) =>
  page.evaluate(() => Reflect.get(globalThis, "repairStore")());

/** Changes the profile from a page that is not the one under test, which has not read it yet. */
export async function elsewhere(page: Page, changes: Parameters<typeof rewrite>[1]) {
  const other = await page.context().newPage();
  await other.goto("/");
  await rewrite(other, changes);
  await other.close();
}

/** Holds the profiles, as a slow device does, until the returned function runs. */
export async function holdStore(page: Page) {
  await page.evaluate(
    () =>
      new Promise<void>((resolve, reject) => {
        const opening = indexedDB.open("vaxbook");
        opening.addEventListener("error", () => reject(opening.error));
        opening.addEventListener("success", () => {
          const db = opening.result;
          const holding = db.transaction("profiles", "readwrite").objectStore("profiles");
          let held = true;
          Reflect.set(globalThis, "releaseStore", () => (held = false));
          // A transaction ends once it has no request left.
          const ask = () => {
            if (held) holding.count().addEventListener("success", ask);
          };
          ask();
          db.close();
          resolve();
        });
      }),
  );
  return () => page.evaluate(() => Reflect.get(globalThis, "releaseStore")());
}

/** Another tab opens the store with the next layout. Resolves once nothing blocks it. */
export async function openNewerLayout(context: BrowserContext) {
  const newer = await context.newPage();
  await newer.goto("/");
  await newer.evaluate(
    () =>
      new Promise<void>((resolve, reject) => {
        const opening = indexedDB.open("vaxbook", 3);
        opening.addEventListener("error", () => reject(opening.error));
        opening.addEventListener("success", () => {
          opening.result.close();
          resolve();
        });
      }),
  );
}

/** The place of a button or a link in the middle of the screen, for the mouse. */
export async function middle(target: Locator) {
  await target.evaluate((element) => element.scrollIntoView({ block: "center" }));
  const bounds = await target.boundingBox();
  if (!bounds) throw new Error("nothing to press");
  return [bounds.x + bounds.width / 2, bounds.y + bounds.height / 2] as const;
}

/** Cancel and Esc close the dialog, change nothing and give the focus back. */
export async function expectCancellable(page: Page, opener: Locator, dialogName: string) {
  const before = await stored(page);
  const dialog = page.getByRole("dialog", { name: dialogName });
  for (const cancel of [
    () => dialog.getByRole("button", { name: "Huỷ" }).click(),
    () => page.keyboard.press("Escape"),
  ]) {
    // oxlint-disable no-await-in-loop -- one after the other
    await opener.click();
    await expect(dialog).toBeVisible();
    await expect(dialog.getByRole("button", { name: "Huỷ" })).toBeFocused();
    await cancel();
    await expect(dialog).toBeHidden();
    await expect(opener).toBeFocused();
    // oxlint-enable no-await-in-loop
  }
  expect(await stored(page)).toEqual(before);
}
