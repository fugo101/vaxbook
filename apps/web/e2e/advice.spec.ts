import { expect, type Page } from "@playwright/test";
import type { GuestDose, GuestProfile } from "../src/guest";
import {
  christmas,
  comeBack,
  expectAdvice,
  expectLinks,
  headings,
  item,
  link,
  loadingLine,
  openAdvice,
  openBlocks,
  serve,
  standardLine,
  storeAcceptance,
  storeProfile,
} from "./advice-pages";
import { allGroups, inAllGroups } from "./all-groups";
import { expectAccessible, expectNoSidewaysScroll, open, test } from "./checks";
import { engineFile, engineModule, serveRuleSet } from "./engine-module";
import {
  addFamily,
  advicePage,
  box,
  breakStore,
  button,
  confirm,
  disclaimerPage,
  editForm,
  expectArrival,
  fillDate,
  history,
  list,
  pregnancyForm,
  radio,
  repairStore,
  rewrite,
  save,
  step1,
  stored,
  unreadable,
} from "./guest-pages";

// The acceptance criteria of issue #150 about the disclaimer and what the page
// says, through the real binary and the real engine. advice-failures.spec.ts has
// the failures and the days.

test.use({ timezoneId: "America/Los_Angeles" });
test.beforeEach(({ page }) => page.clock.setFixedTime(christmas));

const disclaimer = "Tôi hiểu thông tin chỉ để tham khảo, không thay thế tư vấn của bác sĩ";
const tick = (page: Page) => page.getByRole("checkbox", { name: disclaimer, exact: true });
const goOn = (page: Page) => button(page, "Xem gợi ý").click();
const adviceLink = (page: Page, nickname: string) =>
  page.getByRole("link", { name: `Gợi ý tiêm của “${nickname}”` });

/** What the page has requested of the engine. */
function watchEngine(page: Page) {
  const requested: string[] = [];
  page.on("request", (request) => {
    const { pathname } = new URL(request.url());
    if (/engine|rule|\/api\//.test(pathname)) requested.push(pathname);
  });
  return requested;
}

const lan: Partial<GuestProfile> = {
  birth: { precision: "day", value: "1995-05-20" },
  sex: "female",
  historyStatus: "finished",
};
const pregnancy: GuestProfile["pregnancy"] = {
  status: "pregnant",
  dueDate: "2027-05-01",
  setAt: "2026-12-01",
};
/** A dose of the live measles vaccine of illustrative-pregnancy. */
const liveDose = (value: string): GuestDose => ({
  id: "d1",
  diseases: ["measles"],
  product: "mmr",
  date: { precision: "day", value },
});

test.describe("the disclaimer", () => {
  test("shows in place of the advice until it is ticked, once for the device", async ({ page }) => {
    const requested = watchEngine(page);
    await addFamily(page, "Bé Na");
    await addFamily(page, "Bé Bi");
    await adviceLink(page, "Bé Na").click();
    await expectArrival(page, disclaimerPage);
    await expect(page.getByText("Bé Na", { exact: true })).toBeVisible();
    await expect(tick(page)).not.toBeChecked();
    await expect(headings(page, 2)).toHaveCount(0);
    await expectLinks(page);

    await goOn(page);
    await expect(page.getByRole("alert")).toHaveText("Hãy đánh dấu ô này để xem gợi ý.");
    await expect(tick(page)).toBeFocused();
    await expect(tick(page)).toHaveAttribute("aria-invalid", "true");
    await expect(tick(page)).toHaveAccessibleDescription("Hãy đánh dấu ô này để xem gợi ý.");
    await page.waitForLoadState("networkidle");
    expect(requested).toEqual([]);

    await tick(page).check();
    await goOn(page);
    await expectArrival(page, advicePage);
    await expectAdvice(page, "25/12/2026");
    expect(requested).toContain(engineFile);
    await page.reload();
    await expectAdvice(page, "25/12/2026");
    await link(page, "Về danh sách hồ sơ").click();
    await adviceLink(page, "Bé Bi").click();
    await expectArrival(page, advicePage);
    await expect(page.getByText("Bé Bi", { exact: true })).toBeVisible();
    await expectAdvice(page, "25/12/2026");
  });

  test("is asked again for a stored older version", async ({ page }) => {
    const address = await storeProfile(page);
    await storeAcceptance(page, "0");
    const requested = watchEngine(page);
    await open(page, address, disclaimerPage);
    await expect(tick(page)).not.toBeChecked();
    await page.waitForLoadState("networkidle");
    expect(requested).toEqual([]);
  });

  test("shows no advice when the tick cannot be stored", async ({ page }) => {
    const address = await storeProfile(page);
    const requested = watchEngine(page);
    await open(page, address, disclaimerPage);
    await breakStore(page, "put");
    await tick(page).check();
    await goOn(page);
    await expect(page.getByRole("alert")).toHaveText("Chưa lưu được. Hãy thử lại.");
    await expect(headings(page, 1)).toHaveText(disclaimerPage);
    await expect(tick(page)).toBeChecked();
    await expect(tick(page)).not.toHaveAttribute("aria-invalid");
    await page.waitForLoadState("networkidle");
    expect(requested).toEqual([]);
    await repairStore(page);
    await goOn(page);
    await expectArrival(page, advicePage);
  });

  test("does not count as accepted when the device cannot read it", async ({ page }) => {
    const address = await storeProfile(page);
    await storeAcceptance(page, "1");
    await page.addInitScript(() => {
      const store = IDBObjectStore.prototype;
      const real = Reflect.get(store, "get");
      Reflect.set(store, "get", function (this: IDBObjectStore, ...args: unknown[]) {
        const request = Reflect.apply(real, this, args);
        if (this.name === "meta") this.transaction.abort();
        return request;
      });
    });
    const requested = watchEngine(page);
    await open(page, address, unreadable);
    await page.waitForLoadState("networkidle");
    expect(requested).toEqual([]);
  });

  test("is asked again after everything was deleted", async ({ page }) => {
    await openAdvice(page);
    await open(page, "/ho-so", list);
    await button(page, "Xoá toàn bộ dữ liệu trên thiết bị này").click();
    await confirm(page.getByRole("dialog"), "Xoá toàn bộ");
    await expectArrival(page, "VaxBook", "Đã xoá toàn bộ dữ liệu trên thiết bị này.");
    await addFamily(page, "Bé Bi");
    await adviceLink(page, "Bé Bi").click();
    await expectArrival(page, disclaimerPage);
  });

  test("a double tap on the link to it ticks nothing", async ({ page }) => {
    const address = await storeProfile(page);
    await open(page, address, disclaimerPage);
    const target = await tick(page).boundingBox();
    if (!target) throw new Error("the checkbox has no box");
    const [x, y] = [target.x + target.width / 2, target.y + target.height / 2];
    await open(page, "/ho-so", list);
    // The link where the box comes, so that the second tap would tick it.
    await adviceLink(page, "Bé Na").evaluate(
      (element: HTMLElement, [left, top]) => {
        Object.assign(element.style, {
          position: "fixed",
          left: `${left - 10}px`,
          top: `${top - 20}px`,
        });
      },
      [x, y] as const,
    );
    // The list takes no taps at first either.
    await page.waitForTimeout(600);
    await page.mouse.click(x, y);
    await expect(headings(page, 1)).toHaveText(disclaimerPage);
    await page.mouse.click(x, y);
    await expect(tick(page)).not.toBeChecked();
    // Taps count by now, and this one is on the box.
    await page.waitForTimeout(600);
    await page.mouse.click(x, y);
    await expect(tick(page)).toBeChecked();
  });
});

test("each profile has its own nickname and its own results", async ({ page }) => {
  await storeProfile(page, { ...lan, nickname: "Lan" });
  // No birth date.
  await addFamily(page, "Bé Bi");
  const bi = (await stored(page)).find(({ nickname }) => nickname === "Bé Bi");
  await storeAcceptance(page, "1");
  const noBirthDate = "Chưa có ngày sinh nên chưa tính được lịch — nhập ngày sinh trong hồ sơ";

  await open(page, `/ho-so/${bi?.id}`, advicePage);
  await expect(page.getByText("Bé Bi", { exact: true })).toBeVisible();
  await expect(headings(page, 2)).toHaveText(["⚪ Chưa rõ"]);
  await expect(page.getByText(noBirthDate)).toHaveCount(3);
  await link(page, "Về danh sách hồ sơ").click();
  await adviceLink(page, "Lan").click();
  await expect(page.getByText("Lan", { exact: true })).toBeVisible();
  await expect(headings(page, 2)).toHaveText(["🔴 Quá hạn / cần tiêm bù"]);
  await expect(page.getByText(noBirthDate)).toHaveCount(0);
  await expect(page.getByText("Bé Bi")).toHaveCount(0);
});

test("the history page and the list lead to the advice", async ({ page }) => {
  await openAdvice(page);
  await link(page, "Lịch sử tiêm").click();
  await expectArrival(page, history);
  await link(page, "Gợi ý tiêm").click();
  await expectArrival(page, advicePage);
  await link(page, "Về danh sách hồ sơ").click();
  await expectArrival(page, list);
  await adviceLink(page, "Bé Na").click();
  await expectArrival(page, advicePage);
});

test("every disease of the served rule set shows once, each with the standard line", async ({
  page,
}) => {
  // Overdue, upcoming and not yet scheduled.
  await openAdvice(page, { ...lan, birth: { precision: "day", value: "2026-08-01" } });
  await expect(
    page.getByText("Tính cho ngày 25/12/2026, theo bộ quy tắc illustrative-vn-s2.", {
      exact: true,
    }),
  ).toBeVisible();
  await expect(
    page.getByText(
      "Đây là dữ liệu minh hoạ, chưa được kiểm chứng. Không dùng để quyết định tiêm.",
      { exact: true },
    ),
  ).toBeVisible();
  await expectLinks(page);
  await openBlocks(page);
  await expect(headings(page, 2)).toHaveText([
    "🔴 Quá hạn / cần tiêm bù",
    "🟡 Sắp tới",
    "Chưa tới lịch tiêm",
  ]);
  await expect(page.getByRole("listitem").locator("p:first-child")).toHaveText([
    "Ho gà",
    "Sởi",
    "HPV",
  ]);
  await expect(page.getByRole("listitem").getByText(standardLine, { exact: true })).toHaveCount(3);
  await expect(item(page, "Sởi")).toHaveText(
    `SởiMũi 1Ngày đến hạn: 01/05/2027${standardLine}Ghi nhận`,
  );
});

test("all groups: headings, controls and the standard line on every item", async ({ page }) => {
  await serveRuleSet(page, allGroups.version, JSON.stringify(allGroups));
  await openAdvice(page, inAllGroups);
  await expectAdvice(page, "25/12/2026");
  const outline = page.locator("h1, h2, h3, h4, h5, h6");
  await expect(outline).toHaveText([
    "Gợi ý tiêm",
    "🔴 Quá hạn / cần tiêm bù",
    "🟠 Đến hạn",
    "🟡 Sắp tới",
    "⚪ Chưa rõ",
    "Nên hỏi bác sĩ hoặc xét nghiệm",
    "✅ Đã hoàn thành",
    "Chưa tới lịch tiêm",
    "Không còn trong độ tuổi tiêm — hỏi bác sĩ",
    "Chỉ lưu trữ — không nhắc lịch",
    "Đã ghi nhận",
    "Hoãn trong thai kỳ — hỏi bác sĩ",
    "Trong thai kỳ — hỏi bác sĩ về thời điểm",
  ]);
  await expect(headings(page, 1)).toHaveCount(1);
  await expect(headings(page, 2)).toHaveCount(11);
  await expect(headings(page, 3)).toHaveText(["Nên hỏi bác sĩ hoặc xét nghiệm"]);
  // Without its emoji for assistive technology.
  await expect(page.getByRole("heading", { name: "Chưa rõ", exact: true })).toBeVisible();

  const controls = page.getByRole("button", { name: /^Xem / });
  await expect(controls).toHaveText(Array.from({ length: 6 }, () => "Xem 1 bệnh"));
  // The block with the note about a live vaccine is open, and no other one.
  await expect(page.getByRole("button", { expanded: true })).toHaveCount(1);
  await expect(
    page.getByRole("button", {
      name: "Xem 1 bệnh, Hoãn trong thai kỳ — hỏi bác sĩ",
      exact: true,
      expanded: true,
    }),
  ).toBeVisible();
  await expect(
    page.getByText("Có thể đã tiêm vaccine sống gần hoặc trong thai kỳ — hỏi bác sĩ"),
  ).toBeVisible();
  await expect(page.getByText("Bệnh lưu trữ")).toHaveCount(0);
  await openBlocks(page);
  await expect(page.getByRole("listitem")).toHaveCount(12);
  await expect(page.getByRole("listitem").getByText(standardLine, { exact: true })).toHaveCount(12);
  for (const { name } of allGroups.diseases) {
    // oxlint-disable-next-line no-await-in-loop
    await expect(item(page, name)).toHaveCount(1);
  }
  await button(page, "Xem 1 bệnh, Đã ghi nhận").click();
  await expect(item(page, "Bệnh đã miễn dịch")).toHaveCount(0);
});

test("the emoji of an estimate is hidden from assistive technology", async ({ page }) => {
  await openAdvice(page, { ...lan, birth: { precision: "month", value: "2026-08" } });
  const estimate = page.getByText("dựa trên thông tin ước lượng").first();
  await expect(estimate).toHaveText("⚠️ dựa trên thông tin ước lượng");
  await expect(estimate).toMatchAriaSnapshot("- paragraph: dựa trên thông tin ước lượng");
});

test.describe("the line about a pregnancy", () => {
  const notRecorded =
    "Gợi ý này tính cho người không mang thai. Nếu đang mang thai hoặc dự định mang thai, hãy ghi vào hồ sơ.";
  const planned =
    "Đã ghi: dự định mang thai. Gợi ý này tính cho người chưa mang thai; nếu đã mang thai, hãy sửa lại.";
  const expecting =
    "Đã ghi: đang mang thai, ngày dự sinh 01/05/2027. Hỏi bác sĩ trước khi tiêm bất kỳ vaccine nào.";
  const overdue =
    "Ngày dự sinh 01/11/2026 đã qua, nên gợi ý này tính cho người không còn mang thai. Nếu đang mang thai, hãy cập nhật ngày dự sinh.";
  const past = { ...pregnancy, dueDate: "2026-11-01" };
  const planning: GuestProfile["pregnancy"] = { status: "planning", setAt: "2026-12-01" };
  const child: Partial<GuestProfile> = { birth: { precision: "year", value: "2020" } };

  for (const [name, members, text] of [
    ["a Female profile", lan, notRecorded],
    ["a blank sex without a birth date", {}, notRecorded],
    ["exactly 10 years", { birth: { precision: "day", value: "2016-12-25" } }, notRecorded],
    ["10 years tomorrow", { birth: { precision: "day", value: "2016-12-26" } }, undefined],
    ["a Male profile", { ...lan, sex: "male" }, undefined],
    ["a plan", { ...lan, pregnancy: planning }, planned],
    ["a plan of a Male profile", { ...lan, sex: "male", pregnancy: planning }, planned],
    ["a pregnancy", { ...lan, pregnancy }, expecting],
    ["a pregnancy of a child", { ...child, pregnancy }, expecting],
    ["a due date that has passed", { ...lan, pregnancy: past }, overdue],
  ] as const) {
    test(`for ${name}`, async ({ page }) => {
      await openAdvice(page, members);
      await expectAdvice(page, "25/12/2026");
      const lines = page.getByText(/mang thai/).filter({ hasNot: page.locator("*") });
      if (text === undefined) {
        await expect(page.getByText("mang thai")).toHaveCount(0);
        return;
      }
      await expect(lines.first()).toHaveText(text);
      await link(page, "Thông tin mang thai").click();
      await expectArrival(page, pregnancyForm);
    });
  }

  test("says pregnant on the due date, and one day later for whom the advice is", async ({
    page,
  }) => {
    await page.clock.setFixedTime("2027-05-01T03:00:00Z");
    await openAdvice(page, { ...lan, pregnancy });
    await expectAdvice(page, "01/05/2027");
    await expect(page.getByText(expecting, { exact: true })).toBeVisible();
    await page.clock.setFixedTime("2027-05-02T03:00:00Z");
    await page.reload();
    await expectAdvice(page, "02/05/2027");
    await expect(page.getByText(overdue.replace("01/11/2026", "01/05/2027"))).toBeVisible();
    await expect(page.getByText("Đã ghi: đang mang thai")).toHaveCount(0);
  });
});

test.describe("with the engine and vaccines that a pregnancy excludes", () => {
  test.beforeEach(({ page }) => serve(page, "illustrative-pregnancy"));

  test("a pregnant profile has no live product, and both pregnancy blocks", async ({ page }) => {
    await openAdvice(page, { ...lan, pregnancy });
    await expect(headings(page, 2)).toHaveText([
      "🔴 Quá hạn / cần tiêm bù",
      "Hoãn trong thai kỳ — hỏi bác sĩ",
      "Trong thai kỳ — hỏi bác sĩ về thời điểm",
    ]);
    await expect(page.getByRole("button", { expanded: true })).toHaveCount(0);
    await openBlocks(page);
    await expect(page.getByRole("listitem")).toHaveCount(4);
    await expect(item(page, "Viêm não Nhật Bản")).toContainText(
      "Vaccine: Vắc xin viêm não Nhật Bản bất hoạt minh hoạ",
    );
    await expect(page.getByText(/sống minh hoạ|sởi – quai bị/)).toHaveCount(0);
  });

  test("the block with the note about a live vaccine is open at first", async ({ page }) => {
    await openAdvice(page, { ...lan, pregnancy, doses: [liveDose("2026-06-20")] });
    await expect(item(page, "Sởi")).toContainText(
      "Có thể đã tiêm vaccine sống gần hoặc trong thai kỳ — hỏi bác sĩ",
    );
    await expect(page.getByRole("button", { expanded: true })).toHaveAccessibleName(
      "Xem 1 bệnh, Hoãn trong thai kỳ — hỏi bác sĩ",
    );
  });

  test("one day after the due date both products are back, under the line at the top", async ({
    page,
  }) => {
    await page.clock.setFixedTime("2027-05-02T03:00:00Z");
    await openAdvice(page, { ...lan, pregnancy, doses: [liveDose("2027-04-20")] });
    await expect(item(page, "Viêm não Nhật Bản")).toContainText(
      "Vaccine: Vắc xin viêm não Nhật Bản bất hoạt minh hoạ, Vắc xin viêm não Nhật Bản sống minh hoạ",
    );
    await expect(page.getByText("Nếu đang mang thai, hãy cập nhật ngày dự sinh.")).toBeVisible();
    await expect(item(page, "Sởi")).toContainText("mũi tiếp dự kiến 02/2028");
    await expect(item(page, "Sởi")).toContainText("Sau sinh — hỏi bác sĩ");
  });

  test("“Lưu” and “Huỷ” on the pregnancy page lead back, and the advice follows", async ({
    page,
  }) => {
    await openAdvice(page, lan);
    await expect(headings(page, 2)).toHaveText([
      "🔴 Quá hạn / cần tiêm bù",
      "Chỉ lưu trữ — không nhắc lịch",
    ]);
    await link(page, "Thông tin mang thai").click();
    await radio(page, "Đang mang thai").check();
    await fillDate(page, ["1", "5", "2027"]);
    await save(page);
    await expectArrival(page, advicePage, "Đã lưu hồ sơ “Bé Na”.");
    await expect(page.getByText("Đã ghi: đang mang thai, ngày dự sinh 01/05/2027.")).toBeVisible();
    await expect(headings(page, 2)).toHaveText([
      "🔴 Quá hạn / cần tiêm bù",
      "Hoãn trong thai kỳ — hỏi bác sĩ",
      "Trong thai kỳ — hỏi bác sĩ về thời điểm",
    ]);
    await link(page, "Thông tin mang thai").click();
    await radio(page, "Dự định mang thai").check();
    await link(page, "Huỷ").click();
    await expectArrival(page, advicePage);
    await expect(page.getByText("Đã ghi: đang mang thai, ngày dự sinh 01/05/2027.")).toBeVisible();
  });
});

test("a profile not finished says so, until its button on the history page", async ({ page }) => {
  const line =
    "Hồ sơ này ở trạng thái “Chưa nhập xong”, nên mũi còn thiếu có thể đã quá hạn mà chưa hiện là quá hạn. Khi đã nhập đủ các mũi, hãy chọn “Tôi đã nhập xong” trong “Lịch sử tiêm”.";
  await openAdvice(page, { ...lan, historyStatus: "notFinished" });
  await expect(headings(page, 2)).toHaveText(["⚪ Chưa rõ"]);
  await expect(page.getByText(line, { exact: true })).toBeVisible();
  await link(page, "Lịch sử tiêm").click();
  await expectArrival(page, history);
  // It takes no second tap of a double tap on the page before.
  await page.waitForTimeout(600);
  await button(page, "Tôi đã nhập xong").click();
  await expectArrival(page, history, "Đã lưu hồ sơ “Bé Na”.");
  await link(page, "Gợi ý tiêm").click();
  await expect(headings(page, 2)).toHaveText(["🔴 Quá hạn / cần tiêm bù"]);
  await expect(page.getByText("Chưa nhập xong")).toHaveCount(0);
});

test("a dose for a disease that is gone from the rule set leaves the other results", async ({
  page,
}) => {
  const gone = "Có mũi tiêm cho bệnh không còn trong danh mục, nên không có gợi ý cho bệnh đó.";
  const doses = [{ ...liveDose("2020-01-10"), diseases: ["gone"], product: undefined }];
  const address = await openAdvice(page, { ...lan, doses });
  await expect(page.getByRole("listitem")).toHaveCount(3);
  await expect(page.getByText(gone, { exact: true })).toBeVisible();
  await rewrite(page, { doses: [] });
  await open(page, address, advicePage);
  await expect(page.getByRole("listitem")).toHaveCount(3);
  await expect(page.getByText(gone)).toHaveCount(0);
});

test.describe("another tab", () => {
  test("a pregnancy and a dose count when the page becomes visible", async ({ page, context }) => {
    await serve(page, "illustrative-pregnancy");
    await openAdvice(page, lan);
    const block = button(page, "Xem 1 bệnh, Chỉ lưu trữ — không nhắc lịch");
    await block.click();
    // WebKit gives a button that is tapped no focus.
    await block.focus();
    await expect(item(page, "Virus hợp bào hô hấp (RSV)")).toBeVisible();

    const other = await context.newPage();
    await other.goto("/");
    await rewrite(other, { doses: [liveDose("2026-12-01")] });
    await expect(page.getByText("Đang theo phác đồ")).toHaveCount(0);
    await comeBack(page);
    await expect(item(page, "Sởi")).toContainText("Đang theo phác đồ — mũi tiếp dự kiến 10/2027");
    await expect(block).toBeFocused();
    await expect(item(page, "Virus hợp bào hô hấp (RSV)")).toBeVisible();

    await rewrite(other, { pregnancy, doses: [liveDose("2026-06-20")] });
    await comeBack(page);
    await expect(page.getByText("Đã ghi: đang mang thai")).toBeVisible();
    await expect(headings(page, 2)).toHaveText([
      "🔴 Quá hạn / cần tiêm bù",
      "Hoãn trong thai kỳ — hỏi bác sĩ",
      "Trong thai kỳ — hỏi bác sĩ về thời điểm",
    ]);
  });

  test("a note that comes with the change opens its block, and a block stays open", async ({
    page,
    context,
  }) => {
    await serve(page, "illustrative-pregnancy");
    const old = { ...lan, pregnancy, doses: [liveDose("2026-01-20")] };
    await openAdvice(page, old);
    const block = button(page, "Xem 1 bệnh, Hoãn trong thai kỳ — hỏi bác sĩ");
    await expect(block).toHaveAttribute("aria-expanded", "false");
    const other = await context.newPage();
    await other.goto("/");
    for (const value of ["2026-06-20", "2026-01-20"]) {
      // oxlint-disable no-await-in-loop -- one after the other
      await rewrite(other, { doses: [liveDose(value)] });
      await comeBack(page);
      await expect(page.getByText("Có thể đã tiêm vaccine sống")).toHaveCount(
        value === "2026-06-20" ? 1 : 0,
      );
      await expect(block).toHaveAttribute("aria-expanded", "true");
      // oxlint-enable no-await-in-loop
    }
  });

  test("changes no form that was opened from the advice", async ({ page, context }) => {
    await openAdvice(page, lan);
    await link(page, "Sửa hồ sơ").click();
    await expectArrival(page, editForm);
    await box(page, "Biệt danh").fill("Lan Anh");
    const other = await context.newPage();
    await open(other, "/ho-so", list);
    await button(other, "Xoá toàn bộ dữ liệu trên thiết bị này").click();
    await confirm(other.getByRole("dialog"), "Xoá toàn bộ");
    await expectArrival(other, "VaxBook", "Đã xoá toàn bộ dữ liệu trên thiết bị này.");
    await comeBack(page);
    // Long enough to read the device.
    await page.waitForTimeout(500);
    await expect(headings(page, 1)).toHaveText(editForm);
    await expect(box(page, "Biệt danh")).toHaveValue("Lan Anh");
  });

  test("a profile deleted there gives the not-found page", async ({ page, context }) => {
    await openAdvice(page, lan);
    await expectAdvice(page, "25/12/2026");
    const other = await context.newPage();
    await open(other, "/ho-so", list);
    await other.getByRole("link", { name: "Sửa hồ sơ “Bé Na”" }).click();
    await button(other, "Xoá hồ sơ").click();
    await confirm(other.getByRole("dialog"), "Xoá hồ sơ");
    await expectArrival(other, list, "Đã xoá hồ sơ “Bé Na”.");
    await expectAdvice(page, "25/12/2026");
    await comeBack(page);
    await expectArrival(page, "Không tìm thấy trang");
    await expect(headings(page, 2)).toHaveCount(0);
  });
});

test("no page but this one and the forms that use it requests the engine, also after the tick", async ({
  page,
}) => {
  const requested = watchEngine(page);
  // Step 1 opens only without a profile.
  await open(page, "/bat-dau", step1);
  await storeAcceptance(page, "1");
  await open(page, "/bat-dau", step1);
  await page.waitForLoadState("networkidle");
  expect(requested).toEqual([]);

  const address = await openAdvice(page, { doses: [liveDose("2020-01-10")] });
  await expectAdvice(page, "25/12/2026");
  requested.length = 0;
  for (const [path, heading] of [
    ["/", "VaxBook"],
    ["/ho-so", list],
    ["/ho-so/moi?cho=nguoi-than", "Thêm người thân"],
    [`${address}/sua`, "Sửa hồ sơ"],
    [`${address}/mang-thai`, pregnancyForm],
    [`${address}/mui-tiem`, history],
  ] as const) {
    // oxlint-disable no-await-in-loop -- one after the other
    await open(page, path, heading);
    await page.waitForLoadState("networkidle");
    // oxlint-enable no-await-in-loop
  }
  // The history asks for the diseases. save-engine.spec.ts has those forms.
  expect(requested.filter((path) => /engine/.test(path))).toEqual([]);
});

test("the loading line and the day are announced", async ({ page }) => {
  // A screen reader tells what changes in a region, not what a region comes with.
  await page.addInitScript(() => {
    new MutationObserver((changes) => {
      for (const node of changes.flatMap(({ addedNodes }) => [...addedNodes])) {
        const region = node instanceof Element && node.querySelector('[aria-live="polite"]');
        if (region) document.documentElement.dataset.cameWith = `“${region.textContent}”`;
      }
    }).observe(document, { childList: true, subtree: true });
  });
  const release = Promise.withResolvers<void>();
  await page.route(engineFile, async (route) => {
    await release.promise;
    await route.continue();
  });
  await openAdvice(page, lan);
  const announced = page.locator('[aria-live="polite"]');
  await expect(announced).toHaveText(loadingLine);
  await expect(page.locator("html")).toHaveAttribute("data-came-with", "“”");
  await expect(headings(page, 2)).toHaveCount(0);
  await expectLinks(page);
  // What is on the device does not wait for the engine.
  await expect(page.getByText("Bé Na", { exact: true })).toBeVisible();
  await expect(link(page, "Thông tin mang thai")).toBeVisible();
  release.resolve();
  await expect(announced).toHaveText(
    "Tính cho ngày 25/12/2026, theo bộ quy tắc illustrative-vn-s2.",
  );
});

test("the second tap of a double tap on “Xem gợi ý” presses nothing", async ({ page }) => {
  const address = await storeProfile(page, lan);
  await open(page, address, disclaimerPage);
  await tick(page).check();
  await button(page, "Xem gợi ý").click();
  await expect(headings(page, 1)).toHaveText(advicePage);
  const target = await link(page, "Lịch sử tiêm").boundingBox();
  if (!target) throw new Error("the link has no box");
  await page.mouse.click(target.x + 10, target.y + 10);
  await page.waitForTimeout(600);
  await expect(headings(page, 1)).toHaveText(advicePage);
  await page.mouse.click(target.x + 10, target.y + 10);
  await expectArrival(page, history);
});

test("the second tap of a double tap on the link to the list opens nothing", async ({ page }) => {
  await openAdvice(page, lan);
  await link(page, "Về danh sách hồ sơ").click();
  await expect(headings(page, 1)).toHaveText(list);
  // The first link of the list comes where the finger is.
  const target = await adviceLink(page, "Bé Na").boundingBox();
  if (!target) throw new Error("the link has no box");
  await page.mouse.click(target.x + 10, target.y + 10);
  await page.waitForTimeout(600);
  await expect(headings(page, 1)).toHaveText(list);
  await page.mouse.click(target.x + 10, target.y + 10);
  await expect(headings(page, 1)).toHaveText(advicePage);
});

test("text at 200% scrolls nothing sideways", async ({ page }) => {
  const address = await openAdvice(page, lan);
  for (const [path, heading] of [
    [address, advicePage],
    [`${address}/mui-tiem`, history],
    ["/ho-so", list],
  ] as const) {
    // oxlint-disable no-await-in-loop -- one after the other
    await open(page, path, heading);
    await page.evaluate(() => document.documentElement.style.setProperty("font-size", "200%"));
    await expectNoSidewaysScroll(page);
    // oxlint-enable no-await-in-loop
  }
});

test.describe("axe finds nothing and nothing scrolls sideways", () => {
  const nickname = "x".repeat(200);
  const states: Record<string, (page: Page) => Promise<void>> = {
    "with the disclaimer": async (page) =>
      open(page, await storeProfile(page, { nickname }), disclaimerPage),
    "with the error of the disclaimer": async (page) => {
      await open(page, await storeProfile(page, { nickname }), disclaimerPage);
      await goOn(page);
      await expect(page.getByRole("alert")).toBeVisible();
    },
    "while loading": async (page) => {
      await storeProfile(page, { nickname });
      await storeAcceptance(page, "1");
      await open(page, "/ho-so", list);
      await page.route(engineModule, () => undefined);
      // Not by its address: WebKit counts the code as part of loading the page.
      await adviceLink(page, nickname).click();
      await expectArrival(page, advicePage);
      await expect(page.getByText(loadingLine)).toBeVisible();
    },
    "with all groups filled and the blocks open": async (page) => {
      await serveRuleSet(page, allGroups.version, JSON.stringify(allGroups));
      await openAdvice(page, { ...inAllGroups, nickname });
      await openBlocks(page);
      await expect(page.getByRole("listitem")).toHaveCount(12);
    },
    "on the list": async (page) => {
      await storeProfile(page, { nickname });
      await open(page, "/ho-so", list);
      await expect(adviceLink(page, nickname)).toBeVisible();
    },
  };
  for (const [name, reach] of Object.entries(states)) {
    test(name, async ({ page }) => {
      await reach(page);
      await expectNoSidewaysScroll(page);
      await expectAccessible(page);
    });
  }
});
