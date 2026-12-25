import { type BrowserContext, expect, type Page, type Route } from "@playwright/test";
import type { GuestProfile } from "../src/guest";
import {
  christmas,
  comeBack,
  earlierRules,
  expectAdvice,
  expectLinks,
  expectNoAdvice,
  headings,
  item,
  link,
  loadingLine,
  openAdvice,
  openBlocks,
  serve,
  storeAcceptance,
  storeProfile,
} from "./advice-pages";
import { expectAccessible, expectNoSidewaysScroll, open, test } from "./checks";
import { currentRuleSet, engineFile, engineModule, serveRuleSet } from "./engine-module";
import { readRuleSet } from "./goldens";
import {
  addFamily,
  advicePage,
  box,
  breakStore,
  button,
  disclaimerPage,
  expectArrival,
  familyForm,
  fillIn,
  history,
  list,
  newFamily,
  save,
  stored,
  unreadable,
} from "./guest-pages";

// The acceptance criteria of issue #150 about failures, the day and an older tab.

// The device is behind Vietnam, where a day starts at 17:00 UTC.
test.use({ timezoneId: "America/Los_Angeles", requestsFail: true });
test.beforeEach(({ page }) => page.clock.setFixedTime(christmas));

const child: Partial<GuestProfile> = {
  birth: { precision: "day", value: "2026-08-01" },
  historyStatus: "finished",
};

const downloadFailed = "Không tải được phần tính gợi ý. Dữ liệu của bạn vẫn còn trên thiết bị này.";
const codeMissing = "Không tải được phần tính gợi ý. Hãy kiểm tra kết nối mạng rồi tải lại trang.";
const newerServer = "VaxBook đã có bản mới. Hãy tải lại trang để tiếp tục.";
const fault =
  "VaxBook gặp lỗi nên không tính được gợi ý. Dữ liệu của bạn vẫn còn trên thiết bị này.";
const refusedInput =
  "Không tính được gợi ý từ dữ liệu của hồ sơ này. Hãy kiểm tra ngày sinh trong hồ sơ và ngày giờ trên thiết bị.";

/** A snapshot with a member that only a newer engine knows. */
const serveNewer = (page: Page) =>
  serveRuleSet(
    page,
    "newer",
    JSON.stringify({ ...JSON.parse(readRuleSet("minimal-single")), addedLater: true }),
  );

const failures: Record<
  string,
  { cause: (page: Page) => Promise<unknown>; text: string; button?: string }
> = {
  "a server error for the rule set": {
    cause: (page) => page.route(currentRuleSet, (route) => route.fulfill({ status: 503 })),
    text: downloadFailed,
    button: "Thử lại",
  },
  "no network for the engine": {
    cause: (page) => page.route(engineFile, (route) => route.abort("internetdisconnected")),
    text: downloadFailed,
    button: "Thử lại",
  },
  "no network for the engine's code": {
    cause: (page) => page.route(engineModule, (route) => route.abort("internetdisconnected")),
    text: codeMissing,
    button: "Tải lại trang",
  },
  "the engine's code gone from the server": {
    cause: (page) => page.route(engineModule, (route) => route.fulfill({ status: 404 })),
    text: codeMissing,
    button: "Tải lại trang",
  },
  "a newer snapshot": { cause: serveNewer, text: newerServer, button: "Tải lại trang" },
  "no WebAssembly": {
    cause: (page) => page.addInitScript(() => Reflect.deleteProperty(globalThis, "WebAssembly")),
    text: fault,
  },
  "a birth date after today, as the clock went back": {
    cause: (page) => page.clock.setFixedTime("2026-07-31T03:00:00Z"),
    text: refusedInput,
  },
};

test.describe("a failure shows its text and no group", () => {
  for (const [name, { cause, text, button: way }] of Object.entries(failures)) {
    test(name, async ({ page }) => {
      const address = await storeProfile(page, { ...child, nickname: "x".repeat(200) });
      await storeAcceptance(page, "1");
      await cause(page);
      await open(page, address, advicePage);
      let loads = 0;
      page.on("load", () => loads++);
      await expect(page.getByRole("alert")).toHaveText(text);
      await expectNoAdvice(page);
      await expectLinks(page);
      const buttons = page.getByRole("button");
      await expect(buttons).toHaveText(way ? [way] : []);
      await expectNoSidewaysScroll(page);
      await expectAccessible(page);
      expect(loads).toBe(0);
      if (!way) return;

      await page.unrouteAll();
      await button(page, way).click();
      await expectAdvice(page, "25/12/2026");
      await expect(page.getByRole("alert")).toHaveCount(0);
      expect(loads).toBe(way === "Thử lại" ? 0 : 1);
    });
  }

  test("the engine's code that never arrives", async ({ page }) => {
    await page.clock.install({ time: christmas });
    await storeProfile(page, child);
    await storeAcceptance(page, "1");
    await open(page, "/ho-so", list);
    await page.route(engineModule, () => undefined);
    // Not by its address: WebKit counts the code as part of loading the page.
    await page.clock.fastForward(1000);
    await page.getByRole("link", { name: "Gợi ý tiêm của “Bé Na”" }).click();
    await expect(page.getByText(loadingLine)).toBeVisible();
    await page.clock.fastForward(30_000);
    await expect(page.getByRole("alert")).toHaveText(codeMissing);
    await expectNoAdvice(page);
    await expect(button(page, "Tải lại trang")).toBeVisible();
  });

  test("“Thử lại” keeps the focus on the page, also when it fails again", async ({ page }) => {
    await page.route(currentRuleSet, (route) => route.abort("internetdisconnected"));
    await openAdvice(page, child);
    await expect(page.getByRole("alert")).toHaveText(downloadFailed);
    const { promise, resolve } = Promise.withResolvers<void>();
    await page.route(currentRuleSet, async (route) => {
      await promise;
      await route.abort("internetdisconnected");
    });
    await button(page, "Thử lại").click();
    await expect(page.getByText(loadingLine)).toBeVisible();
    await expect(page.getByRole("alert")).toHaveCount(0);
    const place = page.locator("main div:focus");
    await expect(place).toHaveText(loadingLine);
    resolve();
    await expect(page.getByRole("alert")).toHaveText(downloadFailed);
    await expect(place).toContainText(downloadFailed);
    await page.unrouteAll();
    await button(page, "Thử lại").click();
    await expectAdvice(page, "25/12/2026");
    await expect(place).toContainText("Tính cho ngày 25/12/2026");
  });
});

test("a clock that goes back while the page is open leaves no advice until it is right", async ({
  page,
}) => {
  await openAdvice(page, child);
  await expectAdvice(page, "25/12/2026");
  await page.clock.setFixedTime("2026-07-31T03:00:00Z");
  await comeBack(page);
  await expect(page.getByRole("alert")).toHaveText(refusedInput);
  await expectNoAdvice(page);
  await page.clock.setFixedTime(christmas);
  await comeBack(page);
  await expectAdvice(page, "25/12/2026");
  await expect(page.getByRole("alert")).toHaveCount(0);
  await expect(page.getByText(/^Gợi ý này dùng bộ quy tắc/)).toHaveCount(0);
});

test("a failure to read the device when the page becomes visible leaves no advice", async ({
  page,
}) => {
  await openAdvice(page, child);
  await expectAdvice(page, "25/12/2026");
  await breakStore(page, "get");
  await comeBack(page);
  await expectArrival(page, "Không đọc được dữ liệu trên thiết bị này");
  await expect(headings(page, 2)).toHaveCount(0);
});

const suspended = "Tạm ngưng tính lịch — tham khảo bác sĩ";
const measles = { kind: "disease", id: "measles" };

test.describe("a new day", () => {
  /** 26 December in Vietnam, although it is still the 25th on the device and in UTC. */
  const nextDay = "2026-12-25T17:00:00Z";

  test("shows within a minute, with a suspension added meanwhile", async ({ page }) => {
    await page.clock.install({ time: "2026-12-25T16:59:30Z" });
    await serve(page, "illustrative-vn");
    await openAdvice(page, child);
    await expectAdvice(page, "25/12/2026");
    await expect(page.getByText(suspended)).toHaveCount(0);
    await page.unrouteAll();
    await serve(page, "illustrative-vn", [measles]);
    await page.clock.fastForward(60_000);
    await expectAdvice(page, "26/12/2026");
    await expect(item(page, "Sởi")).toContainText(suspended);
    await expect(page.getByText(/^Gợi ý này dùng bộ quy tắc/)).toHaveCount(0);
  });

  test("shows when the page becomes visible, and the wait for its rules is told", async ({
    page,
  }) => {
    await serve(page, "illustrative-vn");
    await openAdvice(page, child);
    await expectAdvice(page, "25/12/2026");
    await page.unrouteAll();
    await serve(page, "illustrative-vn", [measles]);
    const { promise, resolve } = Promise.withResolvers<void>();
    await page.route(currentRuleSet, async (route) => {
      await promise;
      await route.fallback();
    });
    await page.clock.setFixedTime(nextDay);
    await comeBack(page);
    await expectAdvice(page, "26/12/2026");
    await expect(page.getByText(earlierRules("25/12/2026"), { exact: true })).toBeVisible();
    await expect(page.locator('[aria-live="polite"]')).toContainText(earlierRules("25/12/2026"));
    await expect(button(page, "Thử lại")).toHaveCount(0);
    await expect(page.getByText(suspended)).toHaveCount(0);
    resolve();
    await expect(item(page, "Sởi")).toContainText(suspended);
    await expect(page.getByText(earlierRules("25/12/2026"))).toHaveCount(0);
  });

  test("counts when the page was left over midnight", async ({ page }) => {
    await serve(page, "illustrative-vn");
    await openAdvice(page, child);
    await expectAdvice(page, "25/12/2026");
    await link(page, "Về danh sách hồ sơ").click();
    await expectArrival(page, list);
    await page.unrouteAll();
    await serve(page, "illustrative-vn", [measles]);
    await page.clock.setFixedTime(nextDay);
    await page.getByRole("link", { name: "Gợi ý tiêm của “Bé Na”" }).click();
    await expectAdvice(page, "26/12/2026");
    await expect(item(page, "Sởi")).toContainText(suspended);
  });

  test("offline, a page left over midnight says from which day its rules are", async ({
    page,
    context,
  }) => {
    await openAdvice(page, child);
    await expectAdvice(page, "25/12/2026");
    await link(page, "Về danh sách hồ sơ").click();
    await expectArrival(page, list);
    await context.setOffline(true);
    await page.clock.setFixedTime(nextDay);
    await page.getByRole("link", { name: "Gợi ý tiêm của “Bé Na”" }).click();
    await expectAdvice(page, "26/12/2026");
    await expect(page.getByText(earlierRules("25/12/2026"), { exact: true })).toBeVisible();
    await expect(button(page, "Thử lại")).toBeVisible();
  });

  test("offline, the advice is for the new day until “Thử lại” updates it", async ({
    page,
    context,
  }) => {
    await serve(page, "illustrative-max-age");
    // The first dose can be given up to and on 25 December.
    await openAdvice(page, { ...child, birth: { precision: "day", value: "2026-09-12" } });
    const rota = "Tiêu chảy do rotavirus";
    await expect(headings(page, 2)).toHaveText(["🔴 Quá hạn / cần tiêm bù"]);
    await expect(item(page, rota)).toContainText("Mũi 1");
    // A route would answer without a network.
    await page.unrouteAll();
    await context.setOffline(true);
    await page.clock.setFixedTime(nextDay);
    await comeBack(page);
    await expectAdvice(page, "26/12/2026");
    await expect(button(page, "Thử lại")).toBeVisible();
    await expect(page.getByText(earlierRules("25/12/2026"), { exact: true })).toBeVisible();
    await expect(page.getByRole("alert")).toHaveCount(0);
    await expect(headings(page, 2)).toHaveText(["Không còn trong độ tuổi tiêm — hỏi bác sĩ"]);
    await openBlocks(page);
    await expect(item(page, rota)).not.toContainText("Mũi 1");
    await expectNoSidewaysScroll(page);
    await expectAccessible(page);

    await context.setOffline(false);
    await button(page, "Thử lại").click();
    await expect(page.getByText(/^Gợi ý này dùng bộ quy tắc/)).toHaveCount(0);
    await expect(button(page, "Thử lại")).toHaveCount(0);
    await expectAdvice(page, "26/12/2026");
    await expect(page.locator("main div:focus")).toContainText("Tính cho ngày 26/12/2026");
  });

  test("does not take the late answer to a load of the day before", async ({ page }) => {
    await serveNewer(page);
    await serve(page, "illustrative-vn");
    const { promise, resolve } = Promise.withResolvers<void>();
    let asked = false;
    const first = async (route: Route) => {
      asked = true;
      await promise;
      const answer = { version: "newer", checksum: "", url: "/rules/newer.json", suspensions: [] };
      await route.fulfill({ json: answer });
    };
    await page.route(currentRuleSet, first, { times: 1 });
    await openAdvice(page, child);
    await expect(page.getByText(loadingLine)).toBeVisible();
    await expect.poll(() => asked).toBe(true);
    await page.clock.setFixedTime(nextDay);
    await comeBack(page);
    await expectAdvice(page, "26/12/2026");
    const late = page.waitForResponse("/rules/newer.json");
    resolve();
    await late;
    // Long enough for the engine to refuse it.
    await page.waitForTimeout(500);
    await expect(page.getByRole("alert")).toHaveCount(0);
    await expectAdvice(page, "26/12/2026");
  });

  test("with a server newer than the page shows no group", async ({ page }) => {
    await openAdvice(page, child);
    await expectAdvice(page, "25/12/2026");
    await serveNewer(page);
    await page.clock.setFixedTime(nextDay);
    await comeBack(page);
    await expect(page.getByRole("alert")).toHaveText(newerServer);
    await expectNoAdvice(page);
    await expect(button(page, "Tải lại trang")).toBeVisible();
    // Nor when the user leaves and comes back.
    await link(page, "Về danh sách hồ sơ").click();
    await expectArrival(page, list);
    await page.getByRole("link", { name: "Gợi ý tiêm của “Bé Na”" }).click();
    await expect(page.getByRole("alert")).toHaveText(newerServer);
    await expectNoAdvice(page);
  });
});

test.describe("a tab with the first layout of the store", () => {
  const oldTab = "VaxBook đang mở ở một thẻ khác với bản cũ";
  const profile: GuestProfile = {
    id: "0198c5a0-0000-7000-8000-000000000001",
    nickname: "Bé Na",
    is_self: false,
    birth: { precision: "day", value: "1995-05-20" },
    sex: "female",
    historyStatus: "finished",
    historyStatusAt: "2026-12-01",
    pregnancy: { status: "pregnant", dueDate: "2027-05-01", setAt: "2026-12-01" },
    doses: [
      {
        id: "0198c5a0-0000-7000-8000-00000000000a",
        diseases: ["measles"],
        date: { precision: "day", value: "2020-01-10" },
      },
    ],
    declarations: [{ disease: "hpv", kind: "declined", createdAt: "2026-12-01" }],
  };

  /** A page that stores the profile the old way and does not let go of the store. */
  async function holdOldLayout(context: BrowserContext) {
    const old = await context.newPage();
    await old.goto("/");
    await old.evaluate(
      (record) =>
        new Promise<void>((resolve, reject) => {
          const opening = indexedDB.open("vaxbook", 1);
          opening.addEventListener("upgradeneeded", () => {
            opening.result.createObjectStore("profiles", { keyPath: "id" });
          });
          opening.addEventListener("error", () => reject(opening.error));
          opening.addEventListener("success", () => {
            const db = opening.result;
            // Else the browser could collect the connection.
            Reflect.set(globalThis, "oldConnection", db);
            const change = db.transaction("profiles", "readwrite");
            change.objectStore("profiles").put(record);
            change.addEventListener("complete", () => resolve());
          });
        }),
      profile,
    );
    return old;
  }

  test("is told on every page that reads the device, until it is closed", async ({
    page,
    context,
  }) => {
    test.slow();
    const old = await holdOldLayout(context);
    const address = `/ho-so/${profile.id}`;
    for (const path of [
      "/bat-dau",
      "/ho-so",
      "/ho-so/moi?cho=ban-than",
      `${address}/sua`,
      `${address}/mang-thai`,
      `${address}/mui-tiem`,
      `${address}/mui-tiem/moi`,
      `${address}/mui-tiem/${profile.doses[0]?.id}`,
      address,
    ]) {
      // oxlint-disable no-await-in-loop -- one after the other
      await page.goto(path);
      await expect(headings(page, 1), path).toHaveText(oldTab, { timeout: 10_000 });
      await expect(page.getByText("Hãy đóng các thẻ VaxBook khác rồi thử lại.")).toBeVisible();
      // oxlint-enable no-await-in-loop
    }
    await expectNoSidewaysScroll(page);
    await expectAccessible(page);
    // Still blocked, once this try has ended.
    await button(page, "Thử lại").click();
    await page.waitForTimeout(2000);
    await expect(headings(page, 1)).toHaveText(oldTab);

    await old.close();
    await button(page, "Thử lại").click();
    await expectArrival(page, disclaimerPage);
    await expect(page.getByText("Bé Na", { exact: true })).toBeVisible();
    expect(await stored(page)).toEqual([profile]);
    await link(page, "Lịch sử tiêm").click();
    await expectArrival(page, history);
    await expect(page.getByText("10/01/2020")).toBeVisible();
  });

  test("is told to a second new tab too, and then another failure takes its place", async ({
    page,
    context,
  }) => {
    const old = await holdOldLayout(context);
    await page.goto("/ho-so");
    // The browser does not tell this one that it is blocked: it waits behind the first.
    const second = await context.newPage();
    await second.goto("/ho-so");
    for (const each of [page, second]) {
      // oxlint-disable-next-line no-await-in-loop -- one after the other
      await expect(headings(each, 1)).toHaveText(oldTab, { timeout: 15_000 });
    }
    await old.close();
    await breakStore(page, "getAll");
    await button(page, "Thử lại").click();
    // A page of its own, whose heading takes the focus.
    await expectArrival(page, unreadable);
    await button(second, "Thử lại").click();
    await expectArrival(second, list);
    await expect(second.getByText("Bé Na", { exact: true })).toBeVisible();
  });

  test("is told by a form that cannot save, which keeps its text", async ({ page, context }) => {
    const old = await holdOldLayout(context);
    await open(page, newFamily, familyForm);
    await fillIn(page, "Bé Bi");
    await save(page);
    await expect(page.getByRole("alert")).toHaveText(
      "Chưa lưu được. VaxBook đang mở ở một thẻ khác với bản cũ. Hãy đóng các thẻ VaxBook khác rồi thử lại.",
      { timeout: 10_000 },
    );
    await expect(box(page, "Biệt danh")).toHaveValue("Bé Bi");
    await old.close();
    await save(page);
    await expectArrival(page, list, "Đã lưu hồ sơ “Bé Bi”.");
    expect((await stored(page)).map(({ nickname }) => nickname)).toEqual(["Bé Na", "Bé Bi"]);
  });
});

test("offline from the start, the page says so and keeps its links", async ({ page, context }) => {
  await addFamily(page, "Bé Na");
  await storeAcceptance(page, "1");
  await context.setOffline(true);
  await page.getByRole("link", { name: "Gợi ý tiêm của “Bé Na”" }).click();
  await expect(page.getByRole("alert")).toHaveText(codeMissing);
  await expectNoAdvice(page);
  await expectLinks(page);
});
