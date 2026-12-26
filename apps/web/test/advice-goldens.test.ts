import { describe, expect, test } from "vitest";
import { asStored, readGoldens, readRuleSet } from "../e2e/goldens";
import { type AdviceItem, groupAdvice } from "../src/advice";
import type { Assessment, Output, Snapshot } from "../src/contracts/ruleset.gen";
import type { DeclarationKind } from "../src/guest";

// What the engine gives, in the words of the user (spec F05.13).

const goldens = readGoldens().map((golden) => {
  const { profile, filled } = asStored(golden);
  const snapshot: Snapshot = JSON.parse(readRuleSet(golden.ruleset));
  // Copied for the type: a golden is not typed.
  const output: Output = JSON.parse(JSON.stringify(golden.output));
  const advise = (today = filled.today) => groupAdvice({ ...output, today }, profile, snapshot);
  return { file: golden.file, output, profile, snapshot, advise };
});

/** In the order of the page. */
const headings = {
  overdue: "Quá hạn / cần tiêm bù",
  due: "Đến hạn",
  upcoming: "Sắp tới",
  unknown: "Chưa rõ",
  complete: "Đã hoàn thành",
  notYetScheduled: "Chưa tới lịch tiêm",
  outOfAge: "Không còn trong độ tuổi tiêm — hỏi bác sĩ",
  infoOnly: "Chỉ lưu trữ — không nhắc lịch",
  acknowledged: "Đã ghi nhận",
  pregnancyDeferred: "Hoãn trong thai kỳ — hỏi bác sĩ",
  inPregnancy: "Trong thai kỳ — hỏi bác sĩ về thời điểm",
};
const order = Object.values(headings);
const headingOf = new Map(Object.entries(headings));
const placeOf = ({ bucket, block }: Assessment) => bucket ?? block ?? "none";

/** The codes that only an unclear item shows. */
const unclearOnly = [
  "BIRTH_DATE_IMPRECISE",
  "NO_BIRTH_DATE",
  "INVALID_DATE",
  "OUT_OF_RANGE",
  "UNEXPECTED_VALUE",
  "DATE_IN_FUTURE",
  "DATE_BEFORE_BIRTH",
  "UNKNOWN_PRODUCT",
  "OVERLAPPING_ESTIMATED_DATES",
  "NUMBERING_CONFLICT",
  "DOSE_INVALID",
  "DOSE_AFTER_MAX_AGE",
  "DOSE_POSSIBLY_INVALID",
  "DOSE_POSSIBLY_EXTRA",
  "PREVIOUS_DOSE_DATE_UNKNOWN",
  "CHECK_PRODUCT_NAME",
  "MIXED_PRODUCTS",
  "OUT_OF_AGE_UNCERTAIN",
  "NO_SERIES_IN_EFFECT",
  "CATCH_UP_ASK_DOCTOR",
  "RULE_CHANGE_PENDING",
  "NOT_ENTERED",
  "FORGOT_CHILDHOOD",
  "DECLARED_UNKNOWN",
  "SUSPENDED",
];
const dated = ["overdue", "due", "upcoming", "complete", "notYetScheduled"];

const vietnamese = (date: string) => date.split("-").toReversed().join("/");

const hasCode = ({ reasons }: Assessment, code: string) =>
  reasons?.some((reason) => reason.code === code) ?? false;
/** The engine's mark of the adult question, on either of its two codes (spec F05.13). */
const marked = ({ reasons }: Assessment) =>
  reasons?.some(
    (reason) =>
      (reason.code === "NOT_ENTERED" || reason.code === "FORGOT_CHILDHOOD") &&
      reason.params?.variant === "everVaccinated",
  ) ?? false;
const askedOf = (items: AdviceItem[]) => items.filter(({ question }) => question);

test("the goldens are there", () => {
  expect(goldens.length).toBeGreaterThan(200);
});

describe.each(goldens)("$file", ({ output, profile, advise }) => {
  const groups = advise();
  const everything = groups.map(({ heading, items, askDoctor }) => ({
    heading,
    items: [...items, ...(askDoctor?.items ?? [])],
  }));

  test("shows each disease once, in the group of its bucket or block", () => {
    const shown = everything.flatMap(({ heading, items }) =>
      items.map(({ id }) => `${id}: ${heading}`),
    );
    const given = output.assessments.map(
      (each) => `${each.disease}: ${headingOf.get(placeOf(each))}`,
    );
    expect(shown.toSorted()).toEqual(given.toSorted());
    const places = everything.map(({ heading }) => order.indexOf(heading));
    expect(places).toEqual(places.toSorted((a, b) => a - b));
    // The engine's order inside a group.
    for (const { items } of groups) {
      const positions = items.map(({ id }) =>
        output.assessments.findIndex(({ disease }) => disease === id),
      );
      expect(positions).toEqual(positions.toSorted((a, b) => a - b));
    }
  });

  test("shows a date outside the dated groups only when the user entered it", () => {
    const entered = [
      ...profile.doses.map(({ date }) => vietnamese(date.value ?? "")),
      ...profile.declarations.map(({ until }) => vietnamese(until ?? "")),
    ];
    const datedHeadings = [
      headings.overdue,
      headings.due,
      headings.upcoming,
      headings.complete,
      headings.notYetScheduled,
    ];
    const dates = everything
      .filter(({ heading }) => !datedHeadings.includes(heading))
      .flatMap(({ items }) => items.flatMap(({ lines }) => lines))
      .flatMap((line) => line.match(/[\d/]+\/\d{4}/g) ?? []);
    expect(dates.filter((date) => !entered.includes(date))).toEqual([]);
  });

  test("asks about the unclear diseases that the engine marks, unless suspended", () => {
    const asked = askedOf(everything.flatMap(({ items }) => items)).map(({ id }) => id);
    const expected = output.assessments
      .filter((each) => each.bucket === "unknown" && marked(each) && !hasCode(each, "SUSPENDED"))
      .map(({ disease }) => disease);
    expect(asked.toSorted()).toEqual(expected.toSorted());
    const inBlocks = groups.filter(({ isBlock }) => isBlock).flatMap(({ items }) => items);
    expect(askedOf(inBlocks)).toEqual([]);
  });

  test("reads Chưa nhập on an unclear disease that is not entered and has no question", () => {
    const told = everything
      .flatMap(({ items }) => items)
      .filter(({ lines }) => lines.some((line) => line.startsWith("Chưa nhập")))
      .map(({ id }) => id);
    const expected = output.assessments
      .filter((each) => each.bucket === "unknown" && hasCode(each, "NOT_ENTERED"))
      .filter((each) => !marked(each) && !hasCode(each, "SUSPENDED"))
      .map(({ disease }) => disease);
    expect(told.toSorted()).toEqual(expected.toSorted());
  });

  test("explains each unclear disease, and no other with a reason for an unclear one", () => {
    const unclear = groups.find(({ heading }) => heading === headings.unknown);
    const silent = unclear?.items.filter(({ lines, question }) => lines.length === 0 && !question);
    expect(silent ?? []).toEqual([]);
    const misplaced = output.assessments
      .filter((each) => dated.includes(placeOf(each)))
      .flatMap(({ reasons }) => reasons ?? [])
      .filter(({ code }) => unclearOnly.includes(code));
    expect(misplaced).toEqual([]);
  });

  test("has no gap in a text", () => {
    const lines = everything.flatMap(({ items }) => items.flatMap((item) => item.lines));
    expect(lines.filter((line) => /undefined|null|NaN|\[object|^\s|\s$/.test(line))).toEqual([]);
  });
});

test("the goldens hold the question of both codes", () => {
  const codes = goldens.flatMap(({ output }) =>
    output.assessments
      .filter((each) => each.bucket === "unknown" && marked(each))
      .flatMap(({ reasons }) => reasons?.map(({ code }) => code) ?? []),
  );
  expect(codes).toContain("NOT_ENTERED");
  expect(codes).toContain("FORGOT_CHILDHOOD");
});

test("no stored record stops the advice, whatever the engine gave", () => {
  const kinds: DeclarationKind[] = [
    "confirmedNotVaccinated",
    "unknown",
    "immune",
    "doctorAdvisedAgainst",
    "postponedUntil",
    "declined",
  ];
  for (const { file, output, profile, snapshot } of goldens) {
    for (const kind of kinds) {
      const declarations = [...snapshot.diseases, { id: "gone" }].map(({ id }) => ({
        disease: id,
        kind,
        createdAt: output.today,
        ...(kind === "postponedUntil" ? { until: output.today } : {}),
      }));
      const groups = groupAdvice(output, { ...profile, declarations }, snapshot);
      const items = groups.flatMap((group) => [...group.items, ...(group.askDoctor?.items ?? [])]);
      expect({ file, kind, links: items.map(({ recordLink }) => recordLink) }).toEqual({
        file,
        kind,
        links: snapshot.diseases.map(() => "change"),
      });
    }
  }
});

/** An item of a golden, by the ID of its disease. */
function itemOf(name: string, disease: string, today?: string) {
  const golden = goldens.find(({ file }) => file === `${name}.json`);
  const groups = golden!.advise(today);
  for (const { heading, items } of groups) {
    const item: AdviceItem | undefined = items.find(({ id }) => id === disease);
    if (item) return { heading, lines: item.lines };
  }
  throw new Error(`no ${disease} in ${name}`);
}

describe("the item that a golden gives", () => {
  const estimated = "⚠️ dựa trên thông tin ước lượng";

  test("a booster on an assumed basic series says so, without a number or a due date", () => {
    expect(itemOf("booster-treat-as-due-adult-not-entered", "tetanus")).toEqual({
      heading: "Đến hạn",
      lines: [
        "Mũi nhắc lại",
        "Chưa rõ lịch sử tiêm nên tạm tính như đã tiêm đủ các mũi cơ bản — kiểm tra sổ tiêm, hoặc hỏi bác sĩ có cần tiêm từ đầu không",
        estimated,
      ],
    });
  });

  test("a booster after a dose with no remembered date has no due date", () => {
    expect(itemOf("booster-treat-as-due-level-4", "tetanus")).toEqual({
      heading: "Đến hạn",
      lines: [
        "Mũi nhắc lại",
        "Có mũi tiêm không nhớ ngày nên tạm tính như đã đến hạn — nhập ngày tiêm nếu biết, hoặc hỏi bác sĩ",
        estimated,
      ],
    });
  });

  test("a finished series with a far-off booster", () => {
    expect(itemOf("f13-seasonal-booster-next-season", "flu")).toEqual({
      heading: "Đã hoàn thành",
      lines: ["Mũi nhắc lại dự kiến 09/2026"],
    });
  });

  test("any other completed item with a next dose is on series, or after delivery", () => {
    const lines = goldens.flatMap(({ output, advise }) => {
      const completed = advise().find(({ heading }) => heading === "Đã hoàn thành");
      return output.assessments
        .filter(({ bucket, nextDose }) => bucket === "complete" && nextDose)
        .filter(({ reasons }) => !reasons?.some(({ code }) => code === "BOOSTER_DUE"))
        .map(({ disease }) => completed?.items.find(({ id }) => id === disease)?.lines[0]);
    });
    expect(lines.length).toBeGreaterThan(5);
    for (const line of lines) expect(line).toMatch(/^Đang theo phác đồ — mũi tiếp/);
  });

  test("doses that are counted without a record", () => {
    expect(itemOf("implied-earlier-doses", "pertussis")).toEqual({
      heading: "Đã hoàn thành",
      lines: [
        "Tính như đã tiêm mũi 1, 2 dù chưa có trong lịch sử — kiểm tra lại số thứ tự mũi",
        "Mũi tiêm ngày 15/05/2025: không kiểm tra được khoảng cách — đối chiếu sổ tiêm",
        estimated,
      ],
    });
  });

  test("a possibly invalid dose with a full date is not asked for a more exact one", () => {
    expect(itemOf("overlap-numbered-min-interval-possibly-invalid", "single")).toEqual({
      heading: "Chưa rõ",
      lines: [
        "Mũi tiêm ngày 31/03/2026: chưa chắc đúng độ tuổi hoặc khoảng cách khuyến cáo — kiểm tra ngày của các mũi và ngày sinh, hoặc hỏi bác sĩ",
        estimated,
      ],
    });
  });

  test("a last day for only some birth dates", () => {
    expect(itemOf("no-dose-month-birth-capped-at-later-end", "rota")).toEqual({
      heading: "Chưa rõ",
      lines: [
        "Nhập ngày sinh đầy đủ — bệnh này có giới hạn tuổi tiêm, có thể sắp hết hoặc đã quá",
        estimated,
      ],
    });
  });

  test("a dose after the maximum age for only some birth dates", () => {
    expect(itemOf("hpv-year-birth-dose-1-after-last-bracket-older-end", "hpv")).toEqual({
      heading: "Chưa rõ",
      lines: [
        "Nhập ngày sinh đầy đủ",
        "Mũi tiêm ngày 01/03/2026: có thể đã tiêm sau độ tuổi khuyến cáo — hỏi bác sĩ",
        estimated,
      ],
    });
  });

  test("a pregnant profile is not told that a vaccine may be given now", () => {
    const item = (today: string) => itemOf("pregnant-no-live-alternative-plans", "flu", today);
    expect(item("2026-11-20").lines[0]).toBe("Theo lịch khuyến cáo — dự kiến 06/2028");
    expect(item("2026-11-21").lines[0]).toBe(
      "Theo lịch khuyến cáo — dự kiến 06/2028, hiện đã có thể tiêm",
    );
    expect(itemOf("start-age-gap-no-dose", "gap")).toEqual({
      heading: "Chưa tới lịch tiêm",
      lines: ["Theo lịch khuyến cáo — dự kiến 08/2027, hiện đã có thể tiêm"],
    });
  });

  test("two schedules without a product are not listed", () => {
    expect(itemOf("start-age-gap-tie-most-doses", "gap").lines).toContain(
      "Mỗi loại vaccine có thể có lịch riêng. VaxBook tính theo hướng an toàn nhất: nhiều mũi nhất, khoảng cách dài nhất.",
    );
  });
});
