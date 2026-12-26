import { expect, type Page } from "@playwright/test";
import type { DoseRule, Snapshot } from "../src/contracts/ruleset.gen";
import { christmas, expectAdvice, item, link, storeAcceptance, storeProfile } from "./advice-pages";
import { expectAccessible, expectNoSidewaysScroll, open, test } from "./checks";
import { currentRuleSet, serveRuleSet } from "./engine-module";
import {
  advicePage,
  box,
  button,
  editDoseForm,
  expectArrival,
  fillDate,
  history,
  newDoseForm,
  nextControl,
  openDoseForm,
  otherVaccine,
  radio,
  rewrite,
  save,
  stored,
  typedVaccine,
  typeVaccine,
  vaccine,
} from "./guest-pages";
import { dose, expectSaved } from "./save-pages";

const none = "Không rõ tên vaccine";
const unknownDate = "Không nhớ ngày, nhưng chắc chắn đã tiêm";
const combination = "Sao Ba Cánh";
const newborn = "Ánh Mai";
const retired = "Mầm Cũ";
const shortSeries = "Cánh Hai";
const longSeries = "DảiSáng".repeat(16);
const catalogHint =
  "Khi chọn một vaccine trong danh sách, VaxBook đánh dấu sẵn ở dưới các bệnh mà vaccine đó phòng. Hãy đối chiếu với sổ tiêm.";
const typedHint =
  "VaxBook không tự đối chiếu tên này. Nếu vaccine có trong danh sách ở trên, hãy chọn ở đó.";
const unavailable = "Không tải được danh sách bệnh. Dữ liệu của bạn vẫn còn trên thiết bị này.";
const kept = "Tên vaccine đã lưu vẫn được giữ.";
const missingLabel = "Vaccine không còn trong danh mục";
const retiredLabel = "Không còn trong danh mục";
const rota = "Tiêu chảy do rotavirus";

const first: DoseRule = { minAge: "P6W", recommended: { from: "birth", offset: "P2M" } };
const second: DoseRule = {
  minInterval: "P4W",
  recommended: { from: "birth", offset: "P4M" },
};
const third: DoseRule = {
  minInterval: "P4W",
  recommended: { from: "birth", offset: "P6M" },
};

const rules: Snapshot = {
  version: "vaccine-form",
  illustrative: true,
  diseases: [
    { id: "hepb", name: "Viêm gan B" },
    { id: "pertussis", name: "Ho gà" },
    { id: "tetanus", name: "Uốn ván" },
    { id: "measles", name: "Sởi" },
    { id: "rota", name: rota },
  ],
  products: [
    {
      id: "three-diseases",
      name: combination,
      diseases: ["hepb", "pertussis", "tetanus"],
      live: false,
    },
    { id: "retired", name: retired, diseases: ["hepb"], live: false, retired: true },
    { id: "newborn", name: newborn, diseases: ["hepb"], live: false },
    { id: "rota-two", name: shortSeries, diseases: ["rota"], live: true },
    { id: "rota-three", name: longSeries, diseases: ["rota"], live: true },
  ],
  series: [
    {
      id: "hepb-primary",
      disease: "hepb",
      stage: "childhood",
      plans: [{ id: "main", doses: [first, second, third] }],
    },
    {
      id: "rota-short",
      disease: "rota",
      product: "rota-two",
      stage: "childhood",
      plans: [{ id: "main", doses: [first, second] }],
    },
    {
      id: "rota-long",
      disease: "rota",
      product: "rota-three",
      stage: "childhood",
      plans: [{ id: "main", doses: [first, second, third] }],
    },
  ],
  rules: [
    {
      id: "hepb-birth",
      kind: "extraDose",
      disease: "hepb",
      products: ["newborn"],
      maxAgeAtDose: "P1M",
    },
  ],
};

test.use({ timezoneId: "America/Los_Angeles" });
test.beforeEach(({ page }) => page.clock.setFixedTime(christmas));

const serveCatalog = (page: Page, snapshot = rules) =>
  serveRuleSet(page, snapshot.version, JSON.stringify(snapshot));
const doseHistory = (page: Page, address: string) => open(page, `${address}/mui-tiem`, history);
const choose = (page: Page, label: string) => vaccine(page).selectOption({ label });
const selected = (page: Page) => vaccine(page).locator("option:checked");
const disease = (page: Page, name: string) => page.getByRole("checkbox", { name, exact: true });
const row = (page: Page, text: string) =>
  page.getByRole("listitem").filter({ has: page.getByText(text, { exact: true }) });
const storedDoses = async (page: Page) => (await stored(page)).flatMap((profile) => profile.doses);

async function editDose(page: Page, text: string) {
  // The history pauses taps after navigation and when the catalog arrives.
  await page.waitForTimeout(600);
  await row(page, text).getByRole("link", { name: /^Sửa/ }).click();
  await expectArrival(page, editDoseForm);
}

async function checked(page: Page, names: string[]) {
  const checks = page.getByRole("checkbox", { checked: true });
  await expect(checks).toHaveCount(names.length);
  for (const name of names) {
    // oxlint-disable-next-line no-await-in-loop
    await expect(disease(page, name)).toBeChecked();
  }
}

async function expectLayout(page: Page) {
  await page.evaluate(() => document.fonts.ready);
  await expectNoSidewaysScroll(page);
  await expectAccessible(page);
}

async function typeOptionInitial(page: Page, initial: string) {
  // Native selects find options by initial. Wait for the previous search to expire.
  await page.waitForTimeout(1200);
  await page.keyboard.press(initial);
}

test("a new dose offers the catalog first and stores the checked diseases and their numbers", async ({
  page,
  browserName,
}) => {
  await serveCatalog(page);
  const address = await storeProfile(page);
  await doseHistory(page, address);
  await page.waitForTimeout(600);
  await openDoseForm(page);
  await expect(vaccine(page).locator("option")).toHaveText([
    none,
    otherVaccine,
    combination,
    newborn,
    shortSeries,
    longSeries,
  ]);
  await expect(selected(page)).toHaveText(none);
  await expect(vaccine(page)).toHaveAccessibleDescription(catalogHint);

  const tab = nextControl(browserName);
  await expectArrival(page, newDoseForm);
  await page.keyboard.press(tab);
  await expect(vaccine(page)).toBeFocused();
  await page.keyboard.press(tab);
  await expect(disease(page, "Viêm gan B")).toBeFocused();
  await expectLayout(page);

  await choose(page, combination);
  await checked(page, ["Viêm gan B", "Ho gà", "Uốn ván"]);
  await expect(page.getByRole("textbox", { name: /^Mũi thứ mấy,/ })).toHaveCount(3);
  await box(page, "Mũi thứ mấy, Viêm gan B").fill("1");
  await box(page, "Mũi thứ mấy, Ho gà").fill("2");
  await box(page, "Mũi thứ mấy, Uốn ván").fill("3");
  await disease(page, "Uốn ván").uncheck();
  await expect(box(page, "Mũi thứ mấy, Uốn ván")).toBeHidden();
  await fillDate(page, ["25", "12", "2026"]);
  await expectLayout(page);
  await save(page);
  await expectSaved(page);
  expect(await storedDoses(page)).toStrictEqual([
    {
      id: expect.stringMatching(
        /^[0-9a-f]{8}-[0-9a-f]{4}-7[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/,
      ),
      diseases: ["hepb", "pertussis"],
      date: { precision: "day", value: "2026-12-25" },
      doseNumbers: { hepb: 1, pertussis: 2 },
      product: "three-diseases",
    },
  ]);
});

test("keyboard changes replace catalog ticks and keep hand ticks and unticks", async ({
  page,
  browserName,
}) => {
  await serveCatalog(page);
  const address = await storeProfile(page);
  await doseHistory(page, address);
  await page.waitForTimeout(600);
  await openDoseForm(page);
  await expect(vaccine(page).locator("option")).toHaveCount(6);
  const tab = nextControl(browserName);
  await page.keyboard.press(tab);
  await expect(vaccine(page)).toBeFocused();

  await typeOptionInitial(page, "s");
  await expect(selected(page)).toHaveText(combination);
  await checked(page, ["Viêm gan B", "Ho gà", "Uốn ván"]);
  await page.keyboard.press(tab);
  await page.keyboard.press(tab);
  await expect(disease(page, "Ho gà")).toBeFocused();
  await page.keyboard.press("Space");
  await page.keyboard.press(tab);
  await page.keyboard.press(tab);
  await expect(disease(page, "Sởi")).toBeFocused();
  await page.keyboard.press("Space");

  const back = browserName === "webkit" ? "Alt+Shift+Tab" : "Shift+Tab";
  for (let i = 0; i < 4; i++) {
    // oxlint-disable-next-line no-await-in-loop
    await page.keyboard.press(back);
  }
  await expect(vaccine(page)).toBeFocused();
  await typeOptionInitial(page, "c");
  await expect(selected(page)).toHaveText(shortSeries);
  await checked(page, ["Sởi", rota]);
  await typeOptionInitial(page, "s");
  await expect(selected(page)).toHaveText(combination);
  await checked(page, ["Viêm gan B", "Uốn ván", "Sởi"]);

  await typeOptionInitial(page, "k");
  await expect(selected(page)).toHaveText(none);
  await checked(page, ["Sởi"]);
  await typeOptionInitial(page, "d");
  await expect(selected(page)).toHaveText(longSeries);
  await checked(page, ["Sởi", rota]);
  await expectLayout(page);
  await page.evaluate(() => document.documentElement.style.setProperty("font-size", "200%"));
  await expectLayout(page);
});

test("saving a stored dose or correcting its name keeps its own diseases", async ({ page }) => {
  await serveCatalog(page);
  const original = {
    ...dose(1, ["measles", "pertussis"], "2026-02-01"),
    product: "three-diseases",
    doseNumbers: { pertussis: 2 },
  };
  const address = await storeProfile(page, { doses: [original] });
  await doseHistory(page, address);
  await expect(row(page, combination)).toBeVisible();
  await editDose(page, "01/02/2026");
  await checked(page, ["Ho gà", "Sởi"]);
  await expect(box(page, "Mũi thứ mấy, Ho gà")).toHaveValue("2");
  await expectLayout(page);
  await save(page);
  await expectSaved(page);
  expect(await storedDoses(page)).toStrictEqual([original]);

  await editDose(page, "01/02/2026");
  await choose(page, newborn);
  await checked(page, ["Viêm gan B", "Sởi"]);
  await choose(page, none);
  await checked(page, ["Ho gà", "Sởi"]);
  await choose(page, combination);
  await checked(page, ["Ho gà", "Sởi"]);
  await typeVaccine(page, "Vệt Nắng");
  await checked(page, ["Ho gà", "Sởi"]);
  await save(page);
  await expectSaved(page);
  expect(await storedDoses(page)).toStrictEqual([
    {
      id: original.id,
      diseases: ["measles", "pertussis"],
      date: { precision: "day", value: "2026-02-01" },
      doseNumbers: { pertussis: 2 },
      freeProduct: "Vệt Nắng",
    },
  ]);
});

test("a typed name survives a choice while open and only the final choice is saved", async ({
  page,
}) => {
  await serveCatalog(page);
  const address = await storeProfile(page);
  await open(page, `${address}/mui-tiem/moi`, newDoseForm);
  await expect(vaccine(page).locator("option")).toHaveCount(6);
  await typeVaccine(page, "  Vệt Nắng  ");
  await expect(typedVaccine(page)).toHaveAccessibleDescription(typedHint);
  await expectLayout(page);
  await disease(page, "Sởi").check();
  await radio(page, unknownDate).check();
  await save(page);
  await expectSaved(page);
  const [original] = await storedDoses(page);
  const bare = { id: original?.id, diseases: ["measles"], date: { precision: "unknown" } };
  expect(original).toStrictEqual({ ...bare, freeProduct: "Vệt Nắng" });

  await editDose(page, "Vệt Nắng");
  await expect(selected(page)).toHaveText(otherVaccine);
  await expect(typedVaccine(page)).toHaveValue("Vệt Nắng");
  await typedVaccine(page).fill(" ");
  await save(page);
  await expectSaved(page);
  expect(await storedDoses(page)).toStrictEqual([bare]);

  await editDose(page, "Sởi");
  await typeVaccine(page, "Mây Non");
  await choose(page, none);
  await expect(typedVaccine(page)).toBeHidden();
  await choose(page, otherVaccine);
  await expect(typedVaccine(page)).toHaveValue("Mây Non");
  await choose(page, none);
  await save(page);
  await expectSaved(page);
  expect(await storedDoses(page)).toStrictEqual([bare]);

  await editDose(page, "Sởi");
  await typeVaccine(page, "Vệt Nắng");
  await save(page);
  await expectSaved(page);
  await editDose(page, "Vệt Nắng");
  await choose(page, newborn);
  await expect(typedVaccine(page)).toBeHidden();
  await save(page);
  await expectSaved(page);
  expect(await storedDoses(page)).toStrictEqual([
    {
      id: original?.id,
      diseases: ["hepb", "measles"],
      date: { precision: "unknown" },
      product: "newborn",
    },
  ]);
});

test("history names catalog, retired, missing and typed vaccines and omits an empty name", async ({
  page,
}) => {
  await serveCatalog(page);
  const address = await storeProfile(page, {
    doses: [
      { ...dose(1, "rota", "2026-05-05"), product: "rota-three" },
      { ...dose(2, "hepb", "2026-04-04"), product: "retired" },
      { ...dose(3, "hepb", "2026-03-03"), product: "not-listed" },
      { ...dose(4, "hepb", "2026-02-02"), freeProduct: "Vệt Nắng" },
      dose(5, "hepb", "2026-01-01"),
    ],
  });
  await doseHistory(page, address);
  await expect(row(page, "05/05/2026").getByText(longSeries, { exact: true })).toBeVisible();
  await expect(row(page, "04/04/2026")).toHaveText(
    "Viêm gan B04/04/2026Mầm Cũ (Không còn trong danh mục)Sửa",
  );
  await expect(row(page, "03/03/2026")).toHaveText(
    "Viêm gan B03/03/2026Vaccine không còn trong danh mụcSửa",
  );
  await expect(row(page, "02/02/2026")).toHaveText("Viêm gan B02/02/2026Vệt NắngSửa");
  await expect(row(page, "01/01/2026")).toHaveText("Viêm gan B01/01/2026Sửa");
  await expectLayout(page);
  await page.evaluate(() => document.documentElement.style.setProperty("font-size", "200%"));
  await expectLayout(page);

  await page.evaluate(() => document.documentElement.style.removeProperty("font-size"));
  for (const [day, option, label, id] of [
    ["04/04/2026", retired, retiredLabel, "retired"],
    ["03/03/2026", "Vaccine đã ghi", missingLabel, "not-listed"],
  ] as const) {
    // oxlint-disable no-await-in-loop -- each edit returns to the same history
    await editDose(page, day);
    await expect(selected(page)).toHaveText(option);
    await expect(page.getByText(label, { exact: true }).and(page.locator("p"))).toBeVisible();
    await expect(vaccine(page)).toHaveAccessibleDescription(`${catalogHint} ${label}`);
    await expectLayout(page);
    await save(page);
    await expectSaved(page);
    expect(await storedDoses(page)).toContainEqual({
      id:
        id === "retired"
          ? "019b0000-0000-7000-8000-000000000002"
          : "019b0000-0000-7000-8000-000000000003",
      diseases: ["hepb"],
      date: { precision: "day", value: id === "retired" ? "2026-04-04" : "2026-03-03" },
      product: id,
    });

    await editDose(page, day);
    await typeVaccine(page, "Lá Bạc");
    await expect(page.getByText(label, { exact: true }).and(page.locator("p"))).toHaveCount(0);
    await save(page);
    await expectSaved(page);
    await expect(row(page, day).getByText("Lá Bạc", { exact: true })).toBeVisible();
    expect(await storedDoses(page)).not.toContainEqual(expect.objectContaining({ product: id }));
    // oxlint-enable no-await-in-loop
  }
});

test("a catalog with only retired products offers the two default options without hints", async ({
  page,
}) => {
  await serveCatalog(page, {
    ...rules,
    products: [{ id: "retired", name: retired, diseases: ["hepb"], live: false, retired: true }],
    series: [],
    rules: [],
  });
  const address = await storeProfile(page);
  await open(page, `${address}/mui-tiem/moi`, newDoseForm);
  await expect(vaccine(page).locator("option")).toHaveText([none, otherVaccine]);
  await expect(vaccine(page)).toHaveAccessibleDescription("");
  await typeVaccine(page, "Vệt Nắng");
  await expect(typedVaccine(page)).toHaveAccessibleDescription("");
  await expectLayout(page);
});

test.describe("when the catalog is unavailable", () => {
  test.use({ requestsFail: true });

  test("saved vaccines survive editing and retry keeps the typed text and focus", async ({
    page,
  }) => {
    await page.route(currentRuleSet, (route) => route.fulfill({ status: 503 }));
    const catalogDose = { ...dose(1, "hepb", "2026-04-04"), product: "newborn" };
    const typedDose = { ...dose(2, "hepb", "2026-03-03"), freeProduct: "Vệt Nắng" };
    const address = await storeProfile(page, { doses: [catalogDose, typedDose] });
    await doseHistory(page, address);
    await expect(page.getByRole("alert")).toHaveText(unavailable);
    await expect(row(page, "04/04/2026")).toHaveText("04/04/2026Sửa");
    await expectLayout(page);

    await editDose(page, "04/04/2026");
    await expect(page.getByRole("alert")).toHaveText(unavailable);
    await expect(page.getByText(kept, { exact: true })).toBeVisible();
    await expect(vaccine(page)).toHaveCount(0);
    await expect(typedVaccine(page)).toBeHidden();
    await expectLayout(page);
    await save(page);
    await expectSaved(page);
    expect(await storedDoses(page)).toContainEqual(catalogDose);

    await editDose(page, "03/03/2026");
    await expect(page.getByRole("alert")).toHaveText(unavailable);
    await expect(vaccine(page)).toHaveCount(0);
    await expect(typedVaccine(page)).toHaveValue("Vệt Nắng");
    await expectLayout(page);
    await typedVaccine(page).fill("Lá Bạc");
    await save(page);
    await expectSaved(page);
    expect(await storedDoses(page)).toContainEqual({ ...typedDose, freeProduct: "Lá Bạc" });

    await editDose(page, "03/03/2026");
    await expect(button(page, "Thử lại")).toBeVisible();
    await typedVaccine(page).fill("Mây Non");
    await page.unroute(currentRuleSet);
    await serveCatalog(page);
    const release = Promise.withResolvers<void>();
    await page.route(currentRuleSet, async (route) => {
      await release.promise;
      await route.fallback();
    });
    await page.waitForTimeout(600);
    await button(page, "Thử lại").click();
    await expect(page.getByText("Đang tải danh sách bệnh…", { exact: true })).toBeVisible();
    await expect(page.locator(":focus").getByText("Đang tải danh sách bệnh…")).toBeVisible();
    await typedVaccine(page).focus();
    release.resolve();
    await expect(selected(page)).toHaveText(otherVaccine);
    await expect(typedVaccine(page)).toBeFocused();
    await expect(typedVaccine(page)).toHaveValue("Mây Non");
    await expectLayout(page);
    await save(page);
    await expectSaved(page);
    await expect(row(page, "04/04/2026").getByText(newborn, { exact: true })).toBeVisible();
    await expect(row(page, "03/03/2026").getByText("Mây Non", { exact: true })).toBeVisible();
  });

  test("a form without a vaccine control keeps the product saved in another tab", async ({
    page,
    context,
  }) => {
    await page.route(currentRuleSet, (route) => route.fulfill({ status: 503 }));
    const original = dose(1, "hepb", "2026-04-04");
    const address = await storeProfile(page, { doses: [original] });
    const path = `${address}/mui-tiem/${original.id}`;
    await open(page, path, editDoseForm);
    await expect(page.getByRole("alert")).toHaveText(unavailable);
    await expect(vaccine(page)).toHaveCount(0);
    await expect(typedVaccine(page)).toBeHidden();
    await box(page, "Ghi chú").fill("tay trái");
    await expectLayout(page);

    const other = await context.newPage();
    await other.clock.setFixedTime(christmas);
    await serveCatalog(other);
    await open(other, path, editDoseForm);
    await choose(other, newborn);
    await save(other);
    await expectSaved(other);
    expect(await storedDoses(other)).toStrictEqual([{ ...original, product: "newborn" }]);

    await page.bringToFront();
    await expect(vaccine(page)).toHaveCount(0);
    await save(page);
    await expectSaved(page);
    expect(await storedDoses(page)).toStrictEqual([
      { ...original, product: "newborn", note: "tay trái" },
    ]);
  });
});

const finishedChild = {
  birth: { precision: "day", value: "2026-01-01" },
  historyStatus: "finished",
} as const;
const overdue = "Quá hạn / cần tiêm bù";
const complete = "Đã hoàn thành";
const unclear = "Chưa rõ";
const adviceGroup = (page: Page, heading: string) =>
  page
    .locator("section")
    .filter({ has: page.getByRole("heading", { name: heading, exact: true }) });

async function showAdvice(page: Page) {
  await page.waitForTimeout(600);
  await link(page, "Gợi ý tiêm").click();
  await expectArrival(page, advicePage);
  await expectAdvice(page, "25/12/2026");
}

test("two rota doses need a third until recorded with the two-dose vaccine", async ({ page }) => {
  await serveCatalog(page);
  const address = await storeProfile(page, {
    ...finishedChild,
    doses: [dose(1, "rota", "2026-03-01"), dose(2, "rota", "2026-05-01")],
  });
  await storeAcceptance(page, "1");
  await doseHistory(page, address);
  await expect(row(page, "01/05/2026")).toContainText(rota);
  await showAdvice(page);
  const overdueRota = adviceGroup(page, overdue).getByText(rota, { exact: true });
  await expect(overdueRota).toBeVisible();
  await expect(item(page, rota).getByText("Mũi 3", { exact: true })).toBeVisible();
  await expectLayout(page);

  await link(page, "Lịch sử tiêm").click();
  await expectArrival(page, history);
  for (const day of ["01/03/2026", "01/05/2026"]) {
    // oxlint-disable no-await-in-loop -- each edit returns to the same history
    await editDose(page, day);
    await choose(page, shortSeries);
    await save(page);
    await expectSaved(page);
    // oxlint-enable no-await-in-loop
  }
  await showAdvice(page);
  await expect(adviceGroup(page, complete).getByText(rota, { exact: true })).toBeVisible();
  await expect(item(page, rota).getByText("Mũi 3", { exact: true })).toHaveCount(0);
  await expectLayout(page);
});

test("a listed newborn vaccine settles the advice after the same typed name leaves it unclear", async ({
  page,
}) => {
  await serveCatalog(page);
  const address = await storeProfile(page, {
    ...finishedChild,
    doses: [dose(1, "hepb", "2026-01-01")],
  });
  await doseHistory(page, address);
  await expect(row(page, "01/01/2026")).toContainText("Viêm gan B");
  await editDose(page, "01/01/2026");
  await typeVaccine(page, newborn);
  await save(page);
  await expectSaved(page);
  await storeAcceptance(page, "1");
  await showAdvice(page);
  const hepb = item(page, "Viêm gan B");
  const waiting = hepb.getByText(
    "Mũi tiêm ngày 01/01/2026: bổ sung ngày tiêm, tên vaccine của mũi này hoặc ngày sinh để tính lịch",
    { exact: true },
  );
  await expect(adviceGroup(page, unclear).getByText("Viêm gan B", { exact: true })).toBeVisible();
  await expect(waiting).toBeVisible();
  await expectLayout(page);

  await link(page, "Lịch sử tiêm").click();
  await expectArrival(page, history);
  await editDose(page, "01/01/2026");
  await choose(page, newborn);
  await save(page);
  await expectSaved(page);
  await showAdvice(page);
  await expect(adviceGroup(page, overdue).getByText("Viêm gan B", { exact: true })).toBeVisible();
  await expect(hepb.getByText("Mũi 1", { exact: true })).toBeVisible();
  await expect(waiting).toHaveCount(0);
  await expectLayout(page);
});

test("advice names two catalog vaccines on one date and handles a missing product", async ({
  page,
}) => {
  await serveCatalog(page);
  const date = "2026-02-04";
  const address = await storeProfile(page, {
    ...finishedChild,
    doses: [
      { ...dose(1, "hepb", date), product: "newborn" },
      { ...dose(2, "hepb", date), product: "three-diseases" },
    ],
  });
  await storeAcceptance(page, "1");
  await open(page, address, advicePage);
  await expectAdvice(page, "25/12/2026");
  const hepb = item(page, "Viêm gan B");
  await expect(
    hepb.getByText(
      "Mũi tiêm ngày 04/02/2026 (Ánh Mai): có thể sớm hơn khuyến cáo — hỏi bác sĩ có cần tiêm lại không",
      { exact: true },
    ),
  ).toBeVisible();
  await expect(
    hepb.getByText(
      "Mũi tiêm ngày 04/02/2026 (Sao Ba Cánh): có thể sớm hơn khuyến cáo — hỏi bác sĩ có cần tiêm lại không",
      { exact: true },
    ),
  ).toBeVisible();
  await expectLayout(page);

  await rewrite(page, {
    doses: [
      { ...dose(1, "hepb", date), product: "newborn" },
      { ...dose(2, "hepb", date), product: "not-listed" },
    ],
  });
  await open(page, address, advicePage);
  await expectAdvice(page, "25/12/2026");
  await expect(
    hepb.getByText(
      "Mũi tiêm ngày 04/02/2026: vaccine đã ghi không có trong danh mục hiện tại — nhập lại tên vaccine theo sổ tiêm",
      { exact: true },
    ),
  ).toBeVisible();
  await expectLayout(page);
});
