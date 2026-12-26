import { expect, type Page } from "@playwright/test";
import type { Series, Snapshot } from "../src/contracts/ruleset.gen";
import type { GuestDeclaration, GuestDose, GuestProfile } from "../src/guest";
import {
  comeBack,
  headings,
  item,
  link,
  openAdvice,
  openBlocks,
  serve,
  standardLine,
} from "./advice-pages";
import { expectAccessible, expectNoSidewaysScroll, open, test } from "./checks";
import { serveRuleSet } from "./engine-module";
import {
  advicePage,
  deleteRecord,
  expectArrival,
  fillDate,
  kinds,
  radio,
  recordForm,
  rewrite,
  save,
} from "./guest-pages";

// The acceptance criteria of issue #155 about the recommendations page, through the
// real binary and the real engine. disease-record.spec.ts has the form.

test.use({ timezoneId: "America/Los_Angeles" });
/** The clock at 10:00 of a day in Vietnam. */
const setDay = (page: Page, day: string) => page.clock.setFixedTime(`${day}T03:00:00Z`);
test.beforeEach(({ page }) => setDay(page, "2026-12-26"));

const overdue = "Quá hạn / cần tiêm bù";
const due = "Đến hạn";
const unclear = "Chưa rõ";
const outOfAge = "Không còn trong độ tuổi tiêm — hỏi bác sĩ";
const acknowledged = "Đã ghi nhận";

const agePassed = "Có thể đã quá độ tuổi tiêm — hỏi bác sĩ";
const ageLimit = "Bệnh này có giới hạn tuổi tiêm — hỏi bác sĩ sớm";
const timing = "Trong thai kỳ — hỏi bác sĩ về thời điểm";
const forgotten =
  "Chưa rõ đã tiêm hay chưa — bác sĩ có thể chỉ định xét nghiệm kháng thể hoặc tiêm bù";
const forgottenPregnant =
  "Chưa rõ đã tiêm hay chưa — đang mang thai, hãy hỏi bác sĩ trước khi tiêm";
const dosesCount = "Bệnh này đã có mũi tiêm, nên gợi ý tính theo các mũi đã nhập.";
const suspended = "Tạm ngưng tính lịch — tham khảo bác sĩ";
const ended = (day: string) =>
  `Ghi nhận “Hoãn đến ${day}” đã hết hạn. Gợi ý cho bệnh này tính như khi chưa ghi nhận gì.`;
const immuneUnused =
  "Ghi nhận “Đã có miễn dịch (xét nghiệm / đã mắc)” không được dùng cho bệnh này.";

const born = (value: string): Partial<GuestProfile> => ({
  birth: { precision: "day", value },
  historyStatus: "finished",
});
const child = born("2025-06-01");
const lan: Partial<GuestProfile> = { ...born("1995-05-20"), sex: "female" };
const pregnancy: GuestProfile["pregnancy"] = {
  status: "pregnant",
  dueDate: "2027-05-01",
  setAt: "2026-12-01",
};
const dose = (disease: string, value: string): GuestDose => ({
  id: `d-${disease}`,
  diseases: [disease],
  date: { precision: "day", value },
});
const record = (
  disease: string,
  kind: GuestDeclaration["kind"],
  until?: string,
  createdAt = "2026-12-26",
): GuestDeclaration => ({ disease, kind, createdAt, ...(until ? { until } : {}) });
/** The four that go to "Đã ghi nhận", and what the item then says. */
const inForce = [
  ["immune", undefined, "Đã có miễn dịch (xét nghiệm / đã mắc)"],
  ["doctorAdvisedAgainst", undefined, "Bác sĩ khuyên không tiêm"],
  ["postponedUntil", "2027-03-01", "Hoãn đến 01/03/2027"],
  ["declined", undefined, "Tôi chọn không tiêm lúc này"],
] as const;

/** The item of a disease, in the group with this heading and with these lines only. */
async function expectItem(
  page: Page,
  disease: string,
  group: string,
  lines: string[],
  action = "Sửa ghi nhận",
) {
  await openBlocks(page);
  const section = page.locator("section").filter({
    has: page.getByRole("heading", { name: group, exact: true }),
  });
  const own = section
    .getByRole("listitem")
    .filter({ has: page.getByText(disease, { exact: true }) });
  await expect(own).toHaveText([disease, ...lines, standardLine, action].join(""));
}
/** Opens the page again, with these changes stored on the device. */
async function openWith(page: Page, address: string, changes: Partial<GuestProfile>) {
  await rewrite(page, changes);
  await open(page, address, advicePage);
}
/** Records something about a disease through the page for it. */
async function choose(page: Page, action: string, disease: string, name: string) {
  await openBlocks(page);
  await link(page, `${action}, ${disease}`).click();
  await expectArrival(page, recordForm);
  await radio(page, name).check();
  if (name === kinds.postponedUntil) await fillDate(page, ["1", "3", "2027"]);
  await save(page);
  await expect(headings(page, 1)).toHaveText(advicePage);
}

for (const [name, doses, lines] of [
  ["without a dose", [], ["Mũi 1", "Ngày đến hạn: 01/03/2026"]],
  ["with a dose", [dose("measles", "2026-03-05")], ["Mũi 2", "Ngày đến hạn: 01/12/2026"]],
] as const) {
  test(`each acknowledged record moves measles ${name}, and deleting it brings back the result`, async ({
    page,
  }) => {
    await openAdvice(page, { ...child, doses: [...doses] });
    await expectItem(page, "Sởi", overdue, [...lines], "Ghi nhận");
    for (const [kind, , text] of inForce) {
      // oxlint-disable no-await-in-loop -- one after the other
      await choose(page, "Ghi nhận", "Sởi", kinds[kind]);
      await expectItem(page, "Sởi", acknowledged, [text]);
      await choose(page, "Sửa ghi nhận", "Sởi", deleteRecord);
      await expectItem(page, "Sởi", overdue, [...lines], "Ghi nhận");
      // oxlint-enable no-await-in-loop
    }
  });
}

test("a postponement holds until the day before, and says on its date that it has ended", async ({
  page,
}) => {
  const address = await openAdvice(page, {
    ...child,
    declarations: [record("measles", "postponedUntil", "2027-03-01")],
  });
  await setDay(page, "2027-02-28");
  await open(page, address, advicePage);
  await expectItem(page, "Sởi", acknowledged, ["Hoãn đến 01/03/2027"]);
  await setDay(page, "2027-03-01");
  await open(page, address, advicePage);
  await expectItem(page, "Sởi", overdue, [
    "Mũi 1",
    "Ngày đến hạn: 01/03/2026",
    ended("01/03/2027"),
  ]);
});

test("“Không nhớ” replaced by a postponement is gone when that ends, as the form says", async ({
  page,
}) => {
  const address = await openAdvice(page, {
    ...child,
    declarations: [record("measles", "unknown")],
  });
  await expectItem(page, "Sởi", unclear, [forgotten]);
  await link(page, "Sửa ghi nhận, Sởi").click();
  await expect(
    page.getByText(
      "Mỗi bệnh chỉ có một ghi nhận. Ghi nhận mới thay thế ghi nhận cũ. Khi ghi nhận mới hết hạn hoặc bị xoá, ghi nhận cũ không trở lại.",
      { exact: true },
    ),
  ).toBeVisible();
  await radio(page, kinds.postponedUntil).check();
  await fillDate(page, ["1", "3", "2027"]);
  await save(page);
  await expectItem(page, "Sởi", acknowledged, ["Hoãn đến 01/03/2027"]);
  await setDay(page, "2027-03-01");
  await open(page, address, advicePage);
  await expectItem(page, "Sởi", overdue, [
    "Mũi 1",
    "Ngày đến hạn: 01/03/2026",
    ended("01/03/2027"),
  ]);
});

test("with a booster rule an immune record is not used, and says so", async ({ page }) => {
  await serve(page, "illustrative-boosters");
  const address = await openAdvice(page, {
    ...child,
    declarations: [record("tetanus", "immune")],
  });
  const lines = ["Mũi 1", "Ngày đến hạn: 01/08/2025"];
  await expectItem(page, "Uốn ván", overdue, [...lines, immuneUnused]);
  await expect(page.getByRole("heading", { name: acknowledged })).toHaveCount(0);
  await openWith(page, address, { declarations: [] });
  await expectItem(page, "Uốn ván", overdue, lines, "Ghi nhận");
});

test("“Không nhớ” leaves an adult's booster, and says what was recorded", async ({ page }) => {
  await serve(page, "illustrative-boosters");
  await openAdvice(page, { ...lan, declarations: [record("tetanus", "unknown")] });
  await expectItem(page, "Uốn ván", due, [
    "Mũi nhắc lại",
    "Chưa rõ lịch sử tiêm nên tạm tính như đã tiêm đủ các mũi cơ bản — kiểm tra sổ tiêm, hoặc hỏi bác sĩ có cần tiêm từ đầu không",
    "Đã ghi ngày 26/12/2026: không nhớ đã tiêm hay chưa.",
    "⚠️ dựa trên thông tin ước lượng",
  ]);
});

test("“Chưa tiêm mũi nào” corrects what an adult's booster assumes", async ({ page }) => {
  await serve(page, "illustrative-boosters");
  await openAdvice(page, { ...lan, historyStatus: "forgotChildhood" });
  await choose(page, "Ghi nhận", "Uốn ván", kinds.confirmedNotVaccinated);
  await expect(page.getByRole("status")).toHaveText("Đã lưu ghi nhận về Uốn ván.");
  await expectItem(page, "Uốn ván", overdue, [
    "Mũi 1",
    "Ngày đến hạn: 20/07/1995",
    "Đã ghi ngày 26/12/2026: chưa tiêm mũi nào.",
  ]);
});

test("in “Chưa nhập xong” a record beside a dose hides a missing one, and the item says so", async ({
  page,
}) => {
  await openAdvice(page, {
    ...child,
    historyStatus: "notFinished",
    doses: [dose("measles", "2026-03-05")],
    declarations: [record("measles", "unknown")],
  });
  await expectItem(page, "Sởi", overdue, [
    "Mũi 2",
    "Ngày đến hạn: 01/12/2026",
    "Đã ghi ngày 26/12/2026: không nhớ đã tiêm hay chưa.",
    dosesCount,
    "Nếu còn mũi chưa nhập, hãy xoá ghi nhận này.",
  ]);
  await choose(page, "Sửa ghi nhận", "Sởi", deleteRecord);
  await expectItem(
    page,
    "Sởi",
    unclear,
    ["Chưa nhập mũi tiếp theo — kiểm tra sổ tiêm"],
    "Ghi nhận",
  );
});

test("“Không nhớ” still hides a dose that falls due later", async ({ page }) => {
  const address = await openAdvice(page, {
    ...born("2026-02-10"),
    declarations: [record("measles", "unknown")],
  });
  await expectItem(page, "Sởi", unclear, [forgotten]);
  await setDay(page, "2027-08-20");
  await open(page, address, advicePage);
  await expectItem(page, "Sởi", unclear, [forgotten]);
});

test.describe("a disease with an age limit", () => {
  const rota = "Tiêu chảy do rotavirus";

  test("says so while it is hidden, and that the age may have passed once it has", async ({
    page,
  }) => {
    await serve(page, "illustrative-max-age");
    const address = await openAdvice(page, born("2026-10-01"));
    await expect(headings(page, 2)).toHaveText([`🔴 ${overdue}`]);
    const postponed = [record("rota", "postponedUntil", "2027-01-20")];
    await openWith(page, address, { declarations: postponed });
    await expectItem(page, rota, acknowledged, ["Hoãn đến 20/01/2027", ageLimit]);
    await setDay(page, "2027-01-20");
    await open(page, address, advicePage);
    await expectItem(page, rota, outOfAge, [ended("20/01/2027")]);

    await setDay(page, "2027-02-01");
    await openWith(page, address, { declarations: [record("rota", "declined")] });
    await expectItem(page, rota, acknowledged, [kinds.declined, agePassed]);
    await openWith(page, address, { declarations: [record("rota", "doctorAdvisedAgainst")] });
    await expectItem(page, rota, acknowledged, [kinds.doctorAdvisedAgainst]);

    await setDay(page, "2026-12-26");
    await openWith(page, address, {
      birth: { precision: "month", value: "2026-09" },
      declarations: [record("rota", "declined")],
    });
    await expect(item(page, rota)).toHaveCount(0);
    await openBlocks(page);
    await expect(item(page, rota)).toContainText(kinds.declined + agePassed);
    await openWith(page, address, { declarations: [record("rota", "doctorAdvisedAgainst")] });
    await openBlocks(page);
    await expect(item(page, rota)).toContainText(kinds.doctorAdvisedAgainst);
    await expect(page.getByText(agePassed)).toHaveCount(0);
    await expect(page.getByText(ageLimit)).toHaveCount(0);
  });

  test("also when only the age at the first dose is limited", async ({ page }) => {
    await serve(page, "illustrative-start-age");
    await openAdvice(page, {
      ...born("2015-03-01"),
      declarations: [record("hpv", "postponedUntil", "2027-03-01")],
    });
    await expectItem(page, "HPV", acknowledged, ["Hoãn đến 01/03/2027", ageLimit]);
  });
});

test("a suspension hides “Không nhớ”, and an acknowledged record wins over it", async ({
  page,
}) => {
  await serve(page, "illustrative-vn", [{ kind: "disease", id: "measles" }]);
  const address = await openAdvice(page, {
    ...child,
    declarations: [record("measles", "unknown")],
  });
  await expectItem(page, "Sởi", unclear, [suspended]);
  for (const [kind, until, text] of inForce) {
    // oxlint-disable no-await-in-loop -- one after the other
    await openWith(page, address, { declarations: [record("measles", kind, until)] });
    await expectItem(page, "Sởi", acknowledged, [text]);
    // oxlint-enable no-await-in-loop
  }
});

test.describe("while pregnant", () => {
  test.beforeEach(({ page }) => serve(page, "illustrative-pregnancy"));

  test("an acknowledged record moves measles, and a live-vaccine note opens its block", async ({
    page,
  }) => {
    const address = await openAdvice(page, { ...lan, pregnancy });
    for (const [kind, until, text] of inForce) {
      // oxlint-disable no-await-in-loop -- one after the other
      await openWith(page, address, { declarations: [record("measles", kind, until)] });
      await expect(headings(page, 2)).not.toHaveCount(0);
      await expect(page.getByRole("button", { expanded: true })).toHaveCount(0);
      await expectItem(page, "Sởi", acknowledged, [text]);
      // oxlint-enable no-await-in-loop
    }
    await openWith(page, address, {
      doses: [{ ...dose("measles", "2026-06-20"), product: "mmr" }],
    });
    await expect(page.getByRole("button", { expanded: true })).toHaveAccessibleName(
      "Xem 1 bệnh, Đã ghi nhận",
    );
    await expect(item(page, "Sởi")).toContainText(
      "Có thể đã tiêm vaccine sống gần hoặc trong thai kỳ — hỏi bác sĩ",
    );
  });

  test("a record made before does not hide what a pregnancy asks for", async ({ page }) => {
    const address = await openAdvice(page, { ...lan, pregnancy });
    for (const [kind, until, text] of inForce) {
      // oxlint-disable no-await-in-loop -- one after the other
      await openWith(page, address, {
        declarations: [record("pertussis", kind, until, "2024-05-02")],
      });
      await expectItem(page, "Ho gà", acknowledged, [text, timing]);
      // oxlint-enable no-await-in-loop
    }
  });

  test("“Không nhớ” sends to a doctor, and after the due date reads as usual", async ({ page }) => {
    const address = await openAdvice(page, {
      ...lan,
      pregnancy,
      declarations: [record("measles", "unknown")],
    });
    await expectItem(page, "Sởi", unclear, [forgottenPregnant]);
    await setDay(page, "2027-05-02");
    await open(page, address, advicePage);
    await expectItem(page, "Sởi", unclear, [forgotten]);
  });
});

const lost = "Có ghi nhận cho bệnh không còn trong danh mục, nên không được dùng cho gợi ý nào.";

const numbered = (n: number) =>
  `Xem ghi nhận ${n}: “Tôi chọn không tiêm lúc này”, ghi ngày 26/12/2026`;

test("records of diseases that the rule set lacks are named, and lead to their forms", async ({
  page,
}) => {
  const address = await openAdvice(page, child);
  await expect(page.getByRole("listitem")).toHaveCount(2);
  await openBlocks(page);
  const results = await page.getByRole("listitem").allTextContents();
  await expect(page.getByText(lost)).toHaveCount(0);

  await openWith(page, address, { declarations: [record("gone", "doctorAdvisedAgainst")] });
  await openBlocks(page);
  await expect(page.getByText(lost, { exact: true })).toBeVisible();
  await expect(page.getByRole("listitem")).toHaveText(results);
  await link(page, "Xem ghi nhận “Bác sĩ khuyên không tiêm”, ghi ngày 26/12/2026").click();
  await expectArrival(page, recordForm);
  await expect(radio(page, kinds.doctorAdvisedAgainst)).toBeChecked();

  // The same kind and day twice.
  const both = ["gone", "past"].map((disease) => record(disease, "declined"));
  await openWith(page, address, { declarations: both });
  await openBlocks(page);
  await expect(page.getByRole("listitem")).toHaveText(results);
  await expect(link(page, numbered(1))).toHaveAttribute("href", `${address}/benh/gone`);
  await link(page, numbered(2)).click();
  await expectArrival(page, recordForm);
  await expect(page).toHaveURL(`${address}/benh/past`);
  await radio(page, deleteRecord).check();
  await save(page);
  await expectArrival(page, advicePage, "Đã xoá ghi nhận.");
  await expect(page.getByText(lost, { exact: true })).toBeVisible();
  await expect(page.getByRole("link", { name: /^Xem ghi nhận/ })).toHaveCount(1);
});

test("a record from another tab shows when the page becomes visible", async ({ page, context }) => {
  await openAdvice(page, child);
  await link(page, "Ghi nhận, Sởi").focus();
  const other = await context.newPage();
  await other.goto("/");
  for (const [declarations, action, group] of [
    [[record("measles", "unknown")], "Sửa ghi nhận", unclear],
    [[], "Ghi nhận", overdue],
  ] as const) {
    // oxlint-disable no-await-in-loop -- one after the other
    await rewrite(other, { declarations: [...declarations] });
    await comeBack(page);
    await expect(link(page, `${action}, Sởi`)).toBeVisible();
    await expect(
      page
        .locator("section")
        .filter({ has: page.getByRole("heading", { name: group, exact: true }) })
        .getByText("Sởi", { exact: true }),
    ).toBeVisible();
    // oxlint-enable no-await-in-loop
  }
});

const series = (disease: string, limits: Partial<Series> = {}): Series => ({
  id: `${disease}-series`,
  disease,
  stage: "childhood",
  ...limits,
  plans: [
    {
      id: "main",
      doses: [
        { minAge: "P2M", recommended: { from: "birth", offset: "P2M" } },
        { minInterval: "P4W", recommended: { from: "previousDose", offset: "P3M" } },
      ],
    },
  ],
});

test.describe("every row of the table", () => {
  // 90 letters without a space.
  const longName = `Bệnh${"dài".repeat(29)}`.slice(0, 90);
  const names = {
    immune: "Bệnh đã miễn dịch",
    advised: "Bệnh bác sĩ khuyên",
    limited: longName,
    aged: "Bệnh quá tuổi",
    timed: "Bệnh nên hỏi",
    paused: "Bệnh tạm ngưng",
    info: "Bệnh lưu trữ",
    boosted: "Bệnh có mũi nhắc",
    ended: "Bệnh hết hoãn",
    forgotten: "Bệnh không nhớ",
    never: "Bệnh chưa tiêm",
    dosed: "Bệnh có mũi tiêm",
  };
  const scheduled = [
    "immune",
    "advised",
    "limited",
    "aged",
    "timed",
    "paused",
    "boosted",
    "ended",
    "forgotten",
    "never",
    "dosed",
  ] as const;
  const limits: Partial<Record<string, Partial<Series>>> = {
    limited: { maxAgeStart: "P60Y" },
    aged: { maxAgeComplete: "P8M" },
  };
  const snapshot: Snapshot = {
    version: "every-row",
    diseases: [
      { id: "info", name: names.info, scheduling: "infoOnly" },
      { id: "timed", name: names.timed, pregnancyConsider: true },
      ...scheduled.filter((id) => id !== "timed").map((id) => ({ id, name: names[id] })),
    ],
    series: scheduled.map((id) => series(id, limits[id])),
    rules: [
      {
        id: "booster",
        kind: "booster",
        disease: "boosted",
        afterSeries: "boosted-series",
        every: "P10Y",
        minInterval: "P5Y",
      },
    ],
  };
  const profile: Partial<GuestProfile> = {
    ...lan,
    historyStatus: "notFinished",
    pregnancy,
    doses: [dose("dosed", "2025-01-10")],
    declarations: [
      record("advised", "doctorAdvisedAgainst"),
      record("aged", "declined"),
      record("boosted", "immune"),
      record("dosed", "unknown"),
      record("ended", "postponedUntil", "2026-12-26"),
      record("forgotten", "unknown"),
      record("gone", "declined"),
      record("immune", "immune"),
      record("info", "declined"),
      record("limited", "postponedUntil", "2027-03-01"),
      record("never", "confirmedNotVaccinated"),
      record("past", "declined"),
      record("paused", "unknown"),
      record("timed", "postponedUntil", "2027-03-01"),
    ],
  };

  test("shows, each link has a name of its own, axe finds nothing and nothing scrolls sideways", async ({
    page,
  }) => {
    await serveRuleSet(page, snapshot.version, JSON.stringify(snapshot), [
      { kind: "disease", id: "paused" },
    ]);
    await openAdvice(page, profile);
    const ask = "Đang mang thai — hỏi bác sĩ vaccine này có dùng được không";
    for (const [disease, group, lines] of [
      [names.immune, acknowledged, ["Đã có miễn dịch (xét nghiệm / đã mắc)"]],
      [names.advised, acknowledged, ["Bác sĩ khuyên không tiêm"]],
      [names.limited, acknowledged, ["Hoãn đến 01/03/2027", ageLimit]],
      [names.aged, acknowledged, ["Tôi chọn không tiêm lúc này", agePassed]],
      [names.timed, acknowledged, ["Hoãn đến 01/03/2027", timing]],
      [names.paused, unclear, [suspended]],
      [
        names.info,
        "Chỉ lưu trữ — không nhắc lịch",
        ["Ghi nhận “Tôi chọn không tiêm lúc này” không được dùng cho bệnh này."],
      ],
      [names.boosted, unclear, ["Chưa nhập — kiểm tra sổ tiêm", immuneUnused]],
      [names.ended, unclear, ["Chưa nhập — kiểm tra sổ tiêm", ended("26/12/2026")]],
      [names.forgotten, unclear, [forgottenPregnant]],
      [
        names.never,
        overdue,
        ["Mũi 1", "Ngày đến hạn: 20/07/1995", ask, "Đã ghi ngày 26/12/2026: chưa tiêm mũi nào."],
      ],
      [
        names.dosed,
        overdue,
        [
          "Mũi 2",
          "Ngày đến hạn: 10/04/2025",
          ask,
          "Đã ghi ngày 26/12/2026: không nhớ đã tiêm hay chưa.",
          dosesCount,
          "Nếu còn mũi chưa nhập, hãy xoá ghi nhận này.",
        ],
      ],
    ] as const) {
      // oxlint-disable-next-line no-await-in-loop
      await expectItem(page, disease, group, [...lines]);
    }
    await expect(page.getByText(lost, { exact: true })).toBeVisible();

    const labels = await page
      .getByRole("link")
      .evaluateAll((links) => links.map((a) => a.ariaLabel ?? a.textContent));
    expect(new Set(labels).size).toBe(labels.length);
    expect(labels.filter((label) => /ghi nhận/i.test(label ?? ""))).toHaveLength(14);
    await expectNoSidewaysScroll(page);
    await expectAccessible(page);
  });
});
