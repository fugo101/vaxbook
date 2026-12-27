import { buffer } from "node:stream/consumers";
import { type Download, expect, type Locator, type Page } from "@playwright/test";
import type { GuestProfile } from "../src/guest";
import { storeAcceptance, storeProfile } from "./advice-pages";
import { expectAccessible, expectNoSidewaysScroll, open, test } from "./checks";
import {
  addFamily,
  box,
  breakStore,
  button,
  confirm,
  edit,
  editDoseForm,
  editForm,
  elsewhere,
  expectArrival,
  holdStore,
  list,
  middle,
  nextControl,
  openNewerLayout,
  radio,
  repairStore,
  stored,
} from "./guest-pages";

const at = "2026-12-26T18:00:00.000Z";
const name = "vaxbook-2026-12-27.json";
const made = `Đã tạo tệp ${name}. Hãy kiểm tra xem tệp đã được lưu chưa.`;
const downloadMyData = "Tải dữ liệu của tôi";
const downloadFirst = "Tải về trước";
const deleteEverything = "Xoá toàn bộ dữ liệu trên thiết bị này";
const deleteProfile = "Xoá hồ sơ";
const storageFailure = "Chưa tạo được tệp. Hãy thử lại.";
const live = (where: Page | Locator) => where.locator('[aria-live="polite"]');

test.beforeEach(({ page }) => page.clock.setFixedTime(at));

async function expectFile(download: Download, profiles: GuestProfile[]) {
  expect(download.suggestedFilename()).toBe(name);
  const bytes = await buffer(await download.createReadStream());
  expect(JSON.parse(bytes.toString("utf8"))).toStrictEqual({
    schemaVersion: 1,
    exported_at: at,
    profiles,
  });
}

async function takeDownload(page: Page, press: () => Promise<void>) {
  const [download] = await Promise.all([page.waitForEvent("download"), press()]);
  return download;
}

const downloadsOf = (page: Page) => {
  const downloads: Download[] = [];
  page.on("download", (download) => downloads.push(download));
  return downloads;
};

const meta = (page: Page) =>
  page.evaluate(
    () =>
      new Promise<unknown[]>((resolve, reject) => {
        const opening = indexedDB.open("vaxbook");
        opening.addEventListener("error", () => reject(opening.error));
        opening.addEventListener("success", () => {
          const db = opening.result;
          const transaction = db.transaction("meta");
          const store = transaction.objectStore("meta");
          const keys = store.getAllKeys();
          const values = store.getAll();
          transaction.addEventListener("complete", () => resolve([keys.result, values.result]));
          transaction.addEventListener("abort", () => reject(transaction.error));
          db.close();
        });
      }),
  );

async function expectReflow(page: Page) {
  await page.setViewportSize({ width: 320, height: 640 });
  await expectNoSidewaysScroll(page);
  await expectAccessible(page);
}

test("the list downloads profiles added in another tab and announces each download", async ({
  page,
  context,
}) => {
  await addFamily(page, "Bé Na");
  await storeAcceptance(page, "1");
  const other = await context.newPage();
  await addFamily(other, "Bé Bi");
  await other.close();
  await page.bringToFront();
  await expect(page.getByRole("listitem")).toHaveCount(1);

  const profiles = await stored(page);
  const acceptance = await meta(page);
  expect(new Set(profiles.map(({ nickname }) => nickname))).toEqual(new Set(["Bé Na", "Bé Bi"]));
  const download = button(page, downloadMyData);
  const result = live(page).and(page.locator(":not(dialog *)"));
  await expect(result).toHaveText("");
  await expectFile(await takeDownload(page, () => download.click()), profiles);
  await expect(result).toHaveText(made);
  await expect(download).toBeFocused();
  await expect(page.getByRole("listitem")).toHaveCount(1);
  await expect(page.getByRole("status")).toHaveText("Đã lưu hồ sơ “Bé Na”.");

  const firstAnnouncement = await result.getByText(made).elementHandle();
  const point = await middle(download);
  // The next raw tap is a separate activation.
  await page.waitForTimeout(600);
  await expectFile(await takeDownload(page, () => page.mouse.click(...point)), profiles);
  await expect.poll(() => firstAnnouncement.evaluate((text) => text.isConnected)).toBe(false);
  await expect(result).toHaveText(made);
  await expect(download).toBeFocused();
  expect(await stored(page)).toEqual(profiles);
  expect(await meta(page)).toEqual(acceptance);
});

test("the profile dialog downloads all profiles, keeps focus and clears its result on reopening", async ({
  page,
  browserName,
}) => {
  await addFamily(page, "Bé Na");
  await addFamily(page, "Bé Bi");
  await storeAcceptance(page, "1");
  await edit(page, "Bé Na").click();
  const profiles = await stored(page);
  const acceptance = await meta(page);

  const opener = button(page, deleteProfile);
  await opener.click();
  const dialog = page.getByRole("dialog");
  const download = dialog.getByRole("button", { name: downloadFirst, exact: true });
  await expect(dialog.getByRole("button", { name: "Huỷ" })).toBeFocused();
  await page.keyboard.press(nextControl(browserName));
  await expect(download).toBeFocused();
  await page.keyboard.press(nextControl(browserName));
  await expect(dialog.getByRole("button", { name: deleteProfile, exact: true })).toBeFocused();
  await expect(live(dialog)).toHaveText("");

  await expectFile(await takeDownload(page, () => confirm(dialog, downloadFirst)), profiles);
  await expect(live(dialog)).toHaveText(made);
  await expect(download).toBeFocused();
  await expect(dialog).toBeVisible();
  await expectReflow(page);
  expect(await stored(page)).toEqual(profiles);
  expect(await meta(page)).toEqual(acceptance);

  await page.keyboard.press("Escape");
  await expect(opener).toBeFocused();
  await opener.click();
  await expect(dialog).toBeVisible();
  await expect(live(dialog)).toHaveText("");
  await confirm(dialog, deleteProfile);
  await expectArrival(page, list, "Đã xoá hồ sơ “Bé Na”.");
  expect(await stored(page)).toEqual(profiles.filter(({ nickname }) => nickname !== "Bé Na"));
  expect(await meta(page)).toEqual(acceptance);
});

test("double taps and the moving delete-all button leave both stores alone until a later delete", async ({
  page,
}) => {
  await addFamily(page, "Bé Na");
  await storeAcceptance(page, "1");
  await open(page, "/ho-so", list);
  const profiles = await stored(page);
  const acceptance = await meta(page);
  const downloads = downloadsOf(page);
  const dialog = page.getByRole("dialog");
  const download = dialog.getByRole("button", { name: downloadFirst, exact: true });
  // Both clicks in one task, so that the second is always within the double-tap time.
  await button(page, deleteEverything).evaluate((opener: HTMLElement) => {
    opener.click();
    const buttons = [...document.querySelectorAll<HTMLElement>("dialog[open] button")];
    buttons.find(({ textContent }) => textContent === "Tải về trước")?.click();
  });
  const remove = dialog.getByRole("button", { name: "Xoá toàn bộ", exact: true });
  await expect(dialog.getByRole("button", { name: "Huỷ" })).toBeFocused();
  await page.waitForTimeout(600);
  await expect(live(dialog)).toHaveText("");
  expect(downloads).toHaveLength(0);
  const release = await holdStore(page);
  const point = await middle(download);
  const pending = page.waitForEvent("download");
  await page.mouse.dblclick(...point);
  await page.mouse.click(...(await middle(remove)));
  // Later than a double tap, while the file is still being made.
  await page.waitForTimeout(600);
  await page.mouse.click(...point);
  await expect(live(dialog)).toHaveText("");
  expect(downloads).toHaveLength(0);
  await release();
  const file = await pending;

  await expect(live(dialog)).toHaveText(made);
  const underFinger = await remove.evaluate(
    (element, [x, y]) => element.contains(document.elementFromPoint(x, y)),
    point,
  );
  if (page.viewportSize()?.width === 320) expect(underFinger).toBe(true);
  // At wider widths the buttons can share a row, so aim at Delete there.
  await page.mouse.click(...(underFinger ? point : await middle(remove)));
  await expect(dialog).toBeVisible();
  expect(await stored(page)).toEqual(profiles);
  expect(await meta(page)).toEqual(acceptance);
  expect(downloads).toHaveLength(1);
  await expectReflow(page);

  await confirm(dialog, "Xoá toàn bộ");
  await expectArrival(page, "VaxBook", "Đã xoá toàn bộ dữ liệu trên thiết bị này.");
  expect(await stored(page)).toEqual([]);
  expect(await meta(page)).toEqual([[], []]);
  await expectFile(file, profiles);
});

for (const change of ["changes the status", "deletes the profile"]) {
  test(`downloading keeps the open edit form when another tab ${change}`, async ({
    page,
    context,
  }) => {
    await addFamily(page, "Bé Na");
    await edit(page, "Bé Na").click();
    await expectArrival(page, editForm);
    const address = page.url();
    await box(page, "Biệt danh").fill("Na đang gõ dở");
    if (change === "changes the status") {
      await elsewhere(page, { historyStatus: "finished", historyStatusAt: "2026-12-26" });
    } else {
      const other = await context.newPage();
      await open(other, new URL(address).pathname, editForm);
      await button(other, deleteProfile).click();
      await confirm(other.getByRole("dialog"), deleteProfile);
      await expectArrival(other, list, "Đã xoá hồ sơ “Bé Na”.");
      await other.close();
    }
    await page.bringToFront();
    const profiles = await stored(page);
    await button(page, deleteProfile).click();
    const dialog = page.getByRole("dialog");
    await expectFile(await takeDownload(page, () => confirm(dialog, downloadFirst)), profiles);
    await expect(live(dialog)).toHaveText(made);
    await page.keyboard.press("Escape");
    await expect(page).toHaveURL(address);
    await expect(box(page, "Biệt danh")).toHaveValue("Na đang gõ dở");
    await expect(radio(page, "Chưa tiêm mũi nào")).toBeChecked();
    await expect(page.locator('input[name="openedStatus"]')).toHaveValue("notVaccinated");
  });
}

test("a read failure is announced in the dialog and makes no file", async ({ page }) => {
  await addFamily(page, "Bé Na");
  const downloads = downloadsOf(page);
  await breakStore(page, "getAll");
  const opener = button(page, deleteEverything);
  await opener.click();
  const dialog = page.getByRole("dialog");
  await confirm(dialog, downloadFirst);
  await expect(live(dialog)).toHaveText(storageFailure);
  await expect(dialog.getByRole("button", { name: downloadFirst })).toBeFocused();
  await expectReflow(page);
  await page.keyboard.press("Escape");
  await expect(opener).toBeFocused();
  await opener.click();
  await expect(dialog).toBeVisible();
  await expect(live(dialog)).toHaveText("");
  expect(downloads).toEqual([]);
});

test("a newer layout in another tab asks for a reload and makes no file", async ({
  page,
  context,
}) => {
  await addFamily(page, "Bé Na");
  const downloads = downloadsOf(page);
  await openNewerLayout(context);
  await page.bringToFront();
  await button(page, deleteEverything).click();
  const dialog = page.getByRole("dialog");
  await confirm(dialog, downloadFirst);
  await expect(live(dialog)).toHaveText(
    "Chưa tạo được tệp. VaxBook đã có bản mới. Hãy tải lại trang để tiếp tục.",
  );
  await expectReflow(page);
  expect(downloads).toEqual([]);
});

test("an older tab holding the store asks to close it and makes no file", async ({
  page,
  context,
}) => {
  await addFamily(page, "Bé Na");
  const [profile] = await stored(page);
  if (!profile) throw new Error("the profile was not stored");
  const downloads = downloadsOf(page);
  // A failed read drops this tab's connection. Its next read must open the store again.
  await breakStore(page, "getAll");
  await button(page, deleteEverything).click();
  const dialog = page.getByRole("dialog");
  await confirm(dialog, downloadFirst);
  await expect(live(dialog)).toHaveText(storageFailure);
  await repairStore(page);

  const old = await context.newPage();
  await old.goto("/");
  await old.evaluate(async (record) => {
    await new Promise<void>((resolve, reject) => {
      const removing = indexedDB.deleteDatabase("vaxbook");
      removing.addEventListener("success", () => resolve());
      removing.addEventListener("error", () => reject(removing.error));
    });
    await new Promise<void>((resolve, reject) => {
      const opening = indexedDB.open("vaxbook", 1);
      opening.addEventListener("upgradeneeded", () => {
        opening.result.createObjectStore("profiles", { keyPath: "id" }).add(record);
      });
      opening.addEventListener("success", () => {
        Reflect.set(globalThis, "oldConnection", opening.result);
        resolve();
      });
      opening.addEventListener("error", () => reject(opening.error));
    });
  }, profile);
  await page.bringToFront();
  await confirm(dialog, downloadFirst);
  await expect(live(dialog)).toHaveText(
    "Chưa tạo được tệp. VaxBook đang mở ở một thẻ khác với bản cũ. Hãy đóng các thẻ VaxBook khác rồi thử lại.",
    { timeout: 10_000 },
  );
  await expectReflow(page);
  await old.close();
  expect(downloads).toEqual([]);
});

test("a direct visit to the download address opens the profile list without a file", async ({
  page,
}) => {
  await addFamily(page, "Bé Na");
  const downloads = downloadsOf(page);
  await open(page, "/tai-du-lieu", list);
  await expect(page).toHaveURL("/ho-so");
  expect(downloads).toEqual([]);
});

test("an empty device and a dose delete dialog have no download button", async ({ page }) => {
  await open(page, "/ho-so", list);
  await expect(page.getByRole("link", { name: "Mở tệp dữ liệu" })).toBeVisible();
  await expect(button(page, downloadMyData)).toHaveCount(0);
  await button(page, deleteEverything).click();
  const dialog = page.getByRole("dialog");
  await expect(dialog).toBeVisible();
  await expect(dialog.getByRole("button", { name: downloadFirst })).toHaveCount(0);
  await page.keyboard.press("Escape");

  const id = "019b0000-0000-7000-8000-000000000001";
  const address = await storeProfile(page, {
    doses: [{ id, diseases: ["measles"], date: { precision: "unknown" } }],
  });
  await open(page, `${address}/mui-tiem/${id}`, editDoseForm);
  await button(page, "Xoá mũi tiêm").click();
  await expect(dialog).toBeVisible();
  await expect(dialog.getByRole("button", { name: downloadFirst })).toHaveCount(0);
});
