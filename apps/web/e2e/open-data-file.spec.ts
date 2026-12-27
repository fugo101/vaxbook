import { unlink, writeFile } from "node:fs/promises";
import { expect, type Page } from "@playwright/test";
import { toInput } from "../src/advice/input";
import { acceptedFiles, dataFile, fileBytes, first, id } from "../test/open-data-file-fixtures";
import { link, serve, storeAcceptance, storeProfile } from "./advice-pages";
import { expectAccessible, expectNoSidewaysScroll, open, test } from "./checks";
import { engineModule, type EngineModule } from "./engine-module";
import {
  addFamily,
  breakStore,
  button,
  confirm,
  disclaimerPage,
  editDoseForm,
  editForm,
  expectArrival,
  fillIn,
  history,
  holdStore,
  list,
  middle,
  nextControl,
  openNewerLayout,
  radio,
  repairStore,
  save,
  step1,
  stored,
} from "./guest-pages";

const title = "Mở tệp dữ liệu";
const label = "Tệp đã tải về từ VaxBook";
const question = "Hồ sơ “Tôi” trong tệp là của bạn hay của người khác?";
const refused =
  "Không đọc được tệp này. Hãy chọn tệp đã tải về từ VaxBook. Nếu đã chọn đúng tệp, hãy tải lại trang rồi thử lại.";
const added = "Đã thêm 2 hồ sơ, 2 mũi tiêm.";
const family = (nickname: string) =>
  `Đã thêm “${nickname}” như người thân. Nếu cần, hãy sửa biệt danh để khỏi nhầm.`;
const none = "Không có hồ sơ nào được thêm.";
const keepAdvice = "Muốn dùng bản trong tệp, hãy xoá hồ sơ đó trên thiết bị rồi mở lại tệp.";
const at = "2026-12-27T05:00:00Z";

const input = (page: Page) => page.getByLabel(label, { exact: true });
const submit = (page: Page) => button(page, "Mở tệp");
const group = (page: Page) => page.getByRole("radiogroup", { name: question });
const statusLines = (page: Page) => page.getByRole("status").locator(":scope > span > span");
const chosenName = (page: Page) =>
  input(page).evaluate((element: HTMLInputElement) => element.files?.[0]?.name);

const extra = (n: number, nickname: string, is_self = false) => ({
  ...first(dataFile().profiles.slice(1)),
  id: id(n),
  nickname,
  is_self,
});

test.beforeEach(({ page }) => page.clock.setFixedTime(at));

async function fromList(page: Page) {
  await link(page, title).click();
  await expectArrival(page, title);
}

async function fromHome(page: Page, destination = step1) {
  await open(page, "/", "VaxBook");
  await link(page, "Bắt đầu").click();
  await expectArrival(page, destination);
  await fromList(page);
}

const choose = (page: Page, file = dataFile(), name = "data.json", bytes = fileBytes(file)) =>
  input(page).setInputFiles({ name, mimeType: "application/json", buffer: Buffer.from(bytes) });

function selfFile() {
  const file = dataFile();
  first(file.profiles).is_self = true;
  return file;
}

async function expectQuestion(page: Page, name = "data.json") {
  await expect(group(page)).toBeVisible();
  await expect(group(page)).not.toHaveAttribute("aria-invalid", "true");
  await expect(radio(page, "Của tôi")).toBeFocused();
  await expect(radio(page, "Của tôi")).not.toBeChecked();
  await expect(radio(page, "Của người khác")).not.toBeChecked();
  await expect.poll(() => chosenName(page)).toBe(name);
}

async function expectFileError(page: Page, text: string, name?: string) {
  await expect(page.getByRole("alert")).toHaveText(text);
  await expect(input(page)).toBeFocused();
  await expect(input(page)).toHaveAttribute("aria-invalid", "true");
  await expect(input(page)).toHaveAccessibleDescription(new RegExp(text.replaceAll(".", "\\.")));
  await expect.poll(() => chosenName(page)).toBe(name);
}

async function expectReflow(page: Page) {
  await expectAccessible(page);
  await expectNoSidewaysScroll(page);
  await expect(page.getByRole("status")).toHaveCount(1);
}

test("both entry points open the same form, including the empty profile list", async ({ page }) => {
  await fromHome(page);
  await expectReflow(page);
  await expect(input(page)).not.toHaveAttribute("accept");
  await link(page, "Huỷ").click();
  await expectArrival(page, list);
  await fromList(page);
  await addFamily(page, "Bé Na");
  await fromList(page);
});

test("download, delete everything, and open restores every member through the real buttons", async ({
  page,
}) => {
  const { id: _, ...record } = first(selfFile().profiles);
  await storeProfile(page, record);
  const before = await stored(page);
  await page.reload();
  const [download] = await Promise.all([
    page.waitForEvent("download"),
    button(page, "Tải dữ liệu của tôi").click(),
  ]);
  const path = await download.path();
  await button(page, "Xoá toàn bộ dữ liệu trên thiết bị này").click();
  await confirm(page.getByRole("dialog"), "Xoá toàn bộ");
  await expectArrival(page, "VaxBook", "Đã xoá toàn bộ dữ liệu trên thiết bị này.");
  expect(await stored(page)).toEqual([]);
  await link(page, "Bắt đầu").click();
  await expectArrival(page, step1);
  await fromList(page);
  await input(page).setInputFiles(path);
  await submit(page).click();
  await expectQuestion(page, path.split(/[\\/]/).at(-1));
  await radio(page, "Của tôi").check();
  await submit(page).click();
  await expectArrival(page, list, "Đã thêm 1 hồ sơ, 2 mũi tiêm.");
  expect(await stored(page)).toStrictEqual(before);
});

test("no file and an unreadable file keep focus at the input and can be corrected", async ({
  page,
}) => {
  await fromHome(page);
  await submit(page).click();
  await expectFileError(page, "Hãy chọn tệp.");
  await expectReflow(page);
  await choose(page, dataFile(), "broken", new Uint8Array([255]));
  await submit(page).click();
  await expectFileError(page, refused, "broken");
  await expectReflow(page);
  expect(await stored(page)).toEqual([]);
  await choose(page, dataFile(), "Tệp của bé Na.json");
  await submit(page).click();
  await expectArrival(page, list, added);
});

test("a file over 20 MB is refused before reading and another file still opens", async ({
  page,
}) => {
  await page.addInitScript(() => {
    // oxlint-disable-next-line typescript/unbound-method -- the wrapper calls it with its blob
    const read = Blob.prototype.arrayBuffer;
    Blob.prototype.arrayBuffer = function () {
      if (this instanceof File && this.name === "large.json") {
        document.documentElement.dataset.largeRead = "yes";
      }
      return read.call(this);
    };
  });
  await fromHome(page);
  await input(page).setInputFiles({
    name: "large.json",
    mimeType: "application/json",
    buffer: Buffer.alloc(20 * 1024 * 1024 + 1),
  });
  await submit(page).click();
  await expectFileError(page, refused, "large.json");
  await expect(page.locator("html")).not.toHaveAttribute("data-large-read");
  expect(await stored(page)).toEqual([]);
  await choose(page);
  await submit(page).click();
  await expectArrival(page, list, added);
});

test.describe("a file removed from disk", () => {
  test.use({ requestsFail: true });

  test("a file deleted after choosing gets the usual error and another file still opens", async ({
    page,
  }, info) => {
    await fromHome(page);
    const path = info.outputPath("deleted.json");
    await writeFile(path, fileBytes(dataFile()));
    await input(page).setInputFiles(path);
    await unlink(path);
    await submit(page).click();
    await expectFileError(page, refused, "deleted.json");
    expect(await stored(page)).toEqual([]);
    await choose(page);
    await submit(page).click();
    await expectArrival(page, list, added);
  });
});

for (const me of [true, false]) {
  test(`the self question waits for an answer, then stores it as ${me ? "mine" : "someone else's"}`, async ({
    page,
  }) => {
    await fromHome(page);
    await choose(page, selfFile());
    await submit(page).click();
    await expectQuestion(page);
    expect(await stored(page)).toEqual([]);
    await expectReflow(page);
    await submit(page).click();
    await expect(group(page)).toHaveAttribute("aria-invalid", "true");
    await expect(page.getByRole("alert")).toHaveText("Hãy chọn một mục.");
    await expect(radio(page, "Của tôi")).toBeFocused();
    await expect.poll(() => chosenName(page)).toBe("data.json");
    expect(await stored(page)).toEqual([]);
    await expectReflow(page);
    await radio(page, me ? "Của tôi" : "Của người khác").check();
    await submit(page).click();
    await expect(page.getByRole("heading", { level: 1, name: list })).toBeFocused();
    await expect(statusLines(page)).toHaveText(me ? [added] : [added, family(" Bé Na ")]);
    expect(first(await stored(page)).is_self).toBe(me);

    await fromList(page);
    await choose(page, selfFile());
    await submit(page).click();
    await expect(page.getByRole("heading", { level: 1, name: list })).toBeFocused();
    await expect(statusLines(page)).toHaveText([none, "Đã có sẵn trên thiết bị: “ Bé Na ”, “Mẹ”."]);
    await expect(group(page)).toHaveCount(0);
  });
}

test("choosing a different file removes the old question and answer", async ({ page }) => {
  await fromHome(page);
  await choose(page, selfFile());
  await submit(page).click();
  await expectQuestion(page);
  await radio(page, "Của tôi").check();
  const other = selfFile();
  first(other.profiles).id = id(3);
  await choose(page, other, "other.json");
  await expect(group(page)).toHaveCount(0);
  await submit(page).click();
  await expectQuestion(page, "other.json");
  expect(await stored(page)).toEqual([]);
  await radio(page, "Của người khác").check();
  await submit(page).click();
  await expect(statusLines(page)).toHaveText([added, family(" Bé Na ")]);
  expect((await stored(page)).map(({ id: profileId, is_self }) => [profileId, is_self])).toEqual([
    [id(2), false],
    [id(3), false],
  ]);
});

test("a self profile added in another tab while the question is open stays the only self profile", async ({
  page,
  context,
}) => {
  await fromHome(page);
  await choose(page, selfFile());
  await submit(page).click();
  await expectQuestion(page);
  const other = await context.newPage();
  await open(other, "/", "VaxBook");
  await link(other, "Bắt đầu").click();
  await expectArrival(other, step1);
  await other.getByRole("checkbox", { name: "Bản thân" }).check();
  await button(other, "Tiếp tục").click();
  await expectArrival(other, "Tạo hồ sơ của bạn");
  await fillIn(other, "Tôi ở đây");
  await save(other);
  await expectArrival(other, list, "Đã lưu hồ sơ “Tôi ở đây”.");
  await page.bringToFront();
  await radio(page, "Của tôi").check();
  await submit(page).click();
  await expect(statusLines(page)).toHaveText([added, family(" Bé Na ")]);
  expect(
    (await stored(page)).filter(({ is_self }) => is_self).map(({ nickname }) => nickname),
  ).toEqual(["Tôi ở đây"]);
});

test("two tabs opening one file together leave one set", async ({ page, context }) => {
  const other = await context.newPage();
  await Promise.all([fromHome(page), fromHome(other)]);
  await Promise.all([choose(page), choose(other)]);
  await Promise.all([submit(page).click(), submit(other).click()]);
  await Promise.all([expect(page).toHaveURL(/\/ho-so$/), expect(other).toHaveURL(/\/ho-so$/)]);
  expect(await stored(page)).toStrictEqual(dataFile().profiles);
  await expect
    .poll(async () => {
      const results = await Promise.all([
        statusLines(page).first().textContent(),
        statusLines(other).first().textContent(),
      ]);
      return new Set(results);
    })
    .toEqual(new Set([added, none]));
});

test("the second tap on Start cannot open the file page", async ({ page }) => {
  // Put the first tap exactly where the new link will be, on both viewport sizes.
  await page.setViewportSize({ width: page.viewportSize()?.width ?? 320, height: 900 });
  await open(page, "/bat-dau", step1);
  const [x, y] = await middle(link(page, title));
  await open(page, "/", "VaxBook");
  const start = link(page, "Bắt đầu");
  await start.evaluate(
    (element, point) => {
      Object.assign(element.style, {
        position: "fixed",
        margin: "0",
        left: `${point[0] - 8}px`,
        top: `${point[1] - 8}px`,
      });
    },
    [x, y] as const,
  );
  await page.mouse.click(x, y);
  await expect(page.getByRole("heading", { level: 1, name: step1 })).toBeVisible();
  await page.mouse.click(x, y);
  await expect(page).toHaveURL(/\/bat-dau$/);
  await fromList(page);
});

test("a double tap on Open submits once", async ({ page }) => {
  await fromHome(page);
  await choose(page);
  await submit(page).dblclick();
  await expectArrival(page, list, added);
  expect(await stored(page)).toStrictEqual(dataFile().profiles);
});

const holdReads = (page: Page) =>
  page.addInitScript(() => {
    // oxlint-disable-next-line typescript/unbound-method -- the wrapper calls it with its blob
    const read = Blob.prototype.arrayBuffer;
    Blob.prototype.arrayBuffer = async function () {
      if (this instanceof File && this.name === "held.json") {
        await new Promise<void>((resolve) => Reflect.set(globalThis, "releaseFile", resolve));
        const bytes = await read.call(this);
        document.documentElement.dataset.fileReleased = "yes";
        return bytes;
      }
      return read.call(this);
    };
  });

async function submitHeld(page: Page) {
  await choose(page, dataFile(), "held.json");
  await submit(page).click();
  await expect
    .poll(() => page.evaluate(() => typeof Reflect.get(globalThis, "releaseFile")))
    .toBe("function");
}

async function startHeldRead(page: Page) {
  await holdReads(page);
  await addFamily(page, "Đang có");
  const before = await stored(page);
  await fromList(page);
  await submitHeld(page);
  return before;
}

async function releaseFile(page: Page) {
  await page.evaluate(() => Reflect.get(globalThis, "releaseFile")());
  await expect(page.locator("html")).toHaveAttribute("data-file-released", "yes");
}

for (const leave of ["Huỷ", "Back"]) {
  test(`${leave} during a read leaves the store and the next page alone`, async ({ page }) => {
    const before = await startHeldRead(page);
    if (leave === "Huỷ") await link(page, "Huỷ").click();
    else await page.goBack();
    await expectArrival(page, list);
    await releaseFile(page);
    await fromList(page);
    await link(page, "Huỷ").click();
    await expectArrival(page, list);
    expect(await stored(page)).toStrictEqual(before);
  });

  test(`${leave} during a read leaves the store alone while the list is still loading`, async ({
    page,
  }) => {
    const before = await startHeldRead(page);
    const freeStore = await holdStore(page);
    try {
      if (leave === "Huỷ") await link(page, "Huỷ").click();
      else {
        await page.evaluate(
          () =>
            new Promise<void>((resolve) => {
              window.addEventListener("popstate", () => resolve(), { once: true });
              window.history.back();
            }),
        );
      }
      await releaseFile(page);
      await expect(page.getByRole("heading", { level: 1, name: title })).toBeVisible();
    } finally {
      await freeStore();
    }
    await expectArrival(page, list);
    expect(await stored(page)).toStrictEqual(before);
  });
}

// The home page loads nothing, so the router never shows that the user is leaving.
test("going back to the home page during a read opens nothing", async ({ page }) => {
  await holdReads(page);
  await fromHome(page);
  await submitHeld(page);
  await page.evaluate(() => window.history.go(-2));
  await expectArrival(page, "VaxBook");
  await releaseFile(page);
  // Step 1 would send a device with profiles on to the list.
  await link(page, "Bắt đầu").click();
  await expectArrival(page, step1);
  expect(await stored(page)).toEqual([]);
});

test("a failed write keeps the file, the question and the checked answer for retry", async ({
  page,
}) => {
  await fromHome(page);
  await choose(page, selfFile());
  await submit(page).click();
  await expectQuestion(page);
  await radio(page, "Của tôi").check();
  await breakStore(page, "add");
  await submit(page).click();
  await expect(page.getByRole("alert")).toHaveText("Chưa lưu được. Hãy thử lại.");
  await expect(group(page)).toBeVisible();
  await expect(radio(page, "Của tôi")).toBeChecked();
  await expect.poll(() => chosenName(page)).toBe("data.json");
  expect(await stored(page)).toEqual([]);
  await repairStore(page);
  await submit(page).click();
  await expectArrival(page, list, added);
});

test("a newer store layout asks for a reload and leaves the chosen file", async ({
  page,
  context,
}) => {
  await fromHome(page);
  await choose(page);
  await openNewerLayout(context);
  await submit(page).click();
  await expect(page.getByRole("alert")).toHaveText(
    "Chưa lưu được. VaxBook đã có bản mới. Hãy tải lại trang để tiếp tục.",
  );
  await expect.poll(() => chosenName(page)).toBe("data.json");
  expect(await stored(page)).toEqual([]);
});

for (const accepted of [true, false]) {
  test(`opening preserves the ${accepted ? "accepted" : "unticked"} disclaimer`, async ({
    page,
  }) => {
    await open(page, "/ho-so", list);
    if (accepted) await storeAcceptance(page, "1");
    await fromList(page);
    await choose(page);
    await submit(page).click();
    await expectArrival(page, list, added);
    await page
      .getByRole("link", { name: /Gợi ý tiêm của/ })
      .first()
      .click();
    if (accepted)
      await expect(page.getByRole("heading", { level: 1, name: "Gợi ý tiêm" })).toBeVisible();
    else {
      await expectArrival(page, disclaimerPage);
      await expect(page.getByRole("checkbox")).not.toBeChecked();
    }
  });
}

for (const older of [true, false]) {
  test(`keeps device data over ${older ? "an older" : "a newer"} file until the user deletes the stored profile`, async ({
    page,
  }) => {
    const { id: _, ...record } = first(dataFile().profiles);
    await storeProfile(page, record);
    const before = first(await stored(page));
    const file = dataFile();
    file.exported_at = older ? "2025-01-01T00:00:00Z" : "2027-01-01T00:00:00Z";
    const changed = first(file.profiles);
    changed.id = before.id;
    changed.doses.pop();
    file.profiles = [changed];
    await fromList(page);
    await choose(page, file);
    await submit(page).click();
    await expect(statusLines(page)).toHaveText([
      none,
      `Giữ nguyên “ Bé Na ” trên thiết bị (2 mũi tiêm), khác với bản trong tệp tạo ngày 01/01/${older ? "2025" : "2027"} (1 mũi tiêm).`,
      keepAdvice,
    ]);
    expect(await stored(page)).toStrictEqual([before]);
    await page.getByRole("link", { name: /Sửa hồ sơ/ }).click();
    await expectArrival(page, editForm);
    await button(page, "Xoá hồ sơ").click();
    await confirm(page.getByRole("dialog"), "Xoá hồ sơ");
    await expect(page).toHaveURL(/\/ho-so$/);
    await fromList(page);
    await choose(page, file);
    await submit(page).click();
    await expectArrival(page, list, "Đã thêm 1 hồ sơ, 1 mũi tiêm.");
    expect(await stored(page)).toStrictEqual([changed]);
  });
}

test("the longest summary wraps and keeps identical lines separate", async ({ page }) => {
  const file = dataFile();
  const long = "Tên".repeat(100);
  for (const profile of file.profiles) profile.nickname = `${long}\n\u2028\u2029 Bé Na`;
  const base = first(first(file.profiles).doses);
  const second = first(file.profiles.slice(1));
  second.doses = [
    { ...base, id: id(21) },
    { ...base, id: id(22) },
  ];
  await fromHome(page);
  await choose(page, file);
  await submit(page).click();
  await expectArrival(page, list, "Đã thêm 2 hồ sơ, 4 mũi tiêm.");

  const incoming = structuredClone(file);
  for (const profile of incoming.profiles) profile.doses.pop();
  const own = { ...dataFile(), profiles: [extra(3, "Tôi", true), extra(4, "Mẹ"), extra(5, "Bà")] };
  await fromList(page);
  await choose(page, own);
  await submit(page).click();
  await expectQuestion(page);
  await radio(page, "Của tôi").check();
  await submit(page).click();
  await expectArrival(page, list, "Đã thêm 3 hồ sơ, 0 mũi tiêm.");

  incoming.profiles.push(extra(4, "Mẹ"), extra(5, "Bà"), extra(6, "Tôi khác", true));
  await fromList(page);
  await choose(page, incoming);
  await submit(page).click();
  const kept = `Giữ nguyên “${long} Bé Na” trên thiết bị (2 mũi tiêm), khác với bản trong tệp tạo ngày 27/12/2026 (1 mũi tiêm).`;
  await expect(statusLines(page)).toHaveText([
    "Đã thêm 1 hồ sơ, 0 mũi tiêm.",
    "Đã có sẵn trên thiết bị: “Mẹ”, “Bà”.",
    family("Tôi khác"),
    kept,
    kept,
    keepAdvice,
  ]);
  await expectReflow(page);
  expect(first(await stored(page)).nickname).toBe(`${long}\n\u2028\u2029 Bé Na`);
});

test("the file form, its errors and its question work with the keyboard", async ({
  page,
  browserName,
}) => {
  const tab = nextControl(browserName);
  await open(page, "/", "VaxBook");
  await page.keyboard.press(tab);
  await expect(link(page, "Bắt đầu")).toBeFocused();
  await page.keyboard.press("Enter");
  await expectArrival(page, step1);
  for (const name of ["Bản thân", "Người thân (con, bố mẹ…)"]) {
    // oxlint-disable-next-line no-await-in-loop -- focus advances one field at a time
    await page.keyboard.press(tab);
    // oxlint-disable-next-line no-await-in-loop -- focus advances one field at a time
    await expect(page.getByRole("checkbox", { name, exact: true })).toBeFocused();
  }
  await page.keyboard.press(tab);
  await expect(button(page, "Tiếp tục")).toBeFocused();
  await page.keyboard.press(tab);
  await expect(link(page, title)).toBeFocused();
  await page.keyboard.press("Enter");
  await expectArrival(page, title);
  await page.keyboard.press(tab);
  await expect(input(page)).toBeFocused();
  await page.keyboard.press(tab);
  await expect(submit(page)).toBeFocused();
  await page.keyboard.press("Enter");
  await expectFileError(page, "Hãy chọn tệp.");
  const [chooser] = await Promise.all([
    page.waitForEvent("filechooser"),
    page.keyboard.press("Space"),
  ]);
  await chooser.setFiles({
    name: "data.json",
    mimeType: "application/json",
    buffer: Buffer.from(fileBytes(selfFile())),
  });
  await page.keyboard.press(tab);
  await expect(submit(page)).toBeFocused();
  await page.keyboard.press("Enter");
  await expectQuestion(page);
  await page.keyboard.press("ArrowDown");
  await expect(radio(page, "Của người khác")).toBeChecked();
  await page.keyboard.press(tab);
  await expect(submit(page)).toBeFocused();
  await page.keyboard.press("Enter");
  await expect(page.getByRole("heading", { level: 1, name: list })).toBeFocused();
  await expect(statusLines(page)).toHaveText([added, family(" Bé Na ")]);
});

for (const { name, file, bytes, expected, futureBirth } of acceptedFiles) {
  test(`the list, history, edit pages and real engine read ${name}`, async ({ page }) => {
    const snapshot = await serve(page, "illustrative-products");
    await fromHome(page);
    await choose(page, file, "Tệp dữ liệu.json", bytes);
    await submit(page).click();
    await expectArrival(page, list, file.profiles.length ? added : none);
    const profiles = await stored(page);
    expect(profiles).toStrictEqual(expected ?? file.profiles);
    const day = "2026-12-27";
    const engineInputs = profiles.map(
      (profile) => toInput(profile, { snapshot, suspensions: [] }, day).input,
    );
    const results = await page.evaluate(
      async ({ path, today, inputs }) => {
        const module: EngineModule = await import(path);
        const engine = await module.loadEngine(today);
        return inputs.map((given) => {
          try {
            return { today: engine.evaluate(given).today };
          } catch (error) {
            if (!(error instanceof Error) || error.name !== "EngineError") throw error;
            if (!("kind" in error) || !("problems" in error)) throw error;
            const { kind, problems } = error;
            return { kind, problems };
          }
        });
      },
      { path: engineModule, today: day, inputs: engineInputs },
    );
    expect(results).toEqual(
      profiles.map((_, i) =>
        futureBirth && i === 0
          ? {
              kind: "input",
              problems: [
                expect.objectContaining({ code: "DATE_IN_FUTURE", path: "/profile/birth/value" }),
              ],
            }
          : { today: day },
      ),
    );

    for (const profile of profiles) {
      // oxlint-disable no-await-in-loop -- these pages share the tab
      await page.locator(`a[href="/ho-so/${profile.id}/mui-tiem"]`).click();
      await expectArrival(page, history);
      for (const dose of profile.doses) {
        await page.locator(`a[href="/ho-so/${profile.id}/mui-tiem/${dose.id}"]`).click();
        await expectArrival(page, editDoseForm);
        await link(page, "Huỷ").click();
        await expectArrival(page, history);
      }
      await link(page, "Sửa hồ sơ").click();
      await expectArrival(page, editForm);
      await link(page, "Huỷ").click();
      await expectArrival(page, list);
      // oxlint-enable no-await-in-loop
    }
  });
}
