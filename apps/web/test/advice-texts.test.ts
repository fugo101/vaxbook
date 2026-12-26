import { describe, expect, test } from "vitest";
import { type AdviceGroup, groupAdvice, nothingLeftToEnter } from "../src/advice";
import type { Assessment, Reason, SeriesRef, Snapshot } from "../src/contracts/ruleset.gen";
import type { GuestDose, GuestProfile } from "../src/guest";

// The exact texts, for assessments built by hand (spec F05.13).
// advice-goldens.test.ts reads what the engine gives.

const today = "2026-12-25";
const snapshot: Snapshot = {
  version: "v1",
  diseases: [{ id: "measles", name: "Sởi" }],
  products: [
    { id: "a", name: "Priorix", diseases: ["measles"], live: true },
    { id: "b", name: "MVVac", diseases: ["measles"], live: true },
  ],
  series: [],
  rules: [{ id: "pre", kind: "prePregnancy", disease: "measles", leadTime: "P3M" }],
};
const profile: GuestProfile = {
  id: "0198c5a0-0000-7000-8000-000000000001",
  nickname: "Lan",
  is_self: true,
  birth: { precision: "day", value: "1995-05-04" },
  historyStatus: "finished",
  historyStatusAt: today,
  doses: [
    { id: "d1", diseases: ["measles"], date: { precision: "day", value: "2020-03-15" } },
    { id: "d2", diseases: ["measles"], date: { precision: "month", value: "2020-03" } },
    { id: "d3", diseases: ["measles"], date: { precision: "year", value: "2020" } },
    { id: "d4", diseases: ["measles"], date: { precision: "unknown" } },
  ],
  declarations: [],
};
type GuestRecord = GuestProfile["declarations"][number];
/** The profile with a record about its disease, and without doses. */
const recorded = (kind: GuestRecord["kind"], until?: string): GuestProfile => ({
  ...profile,
  doses: [],
  declarations: [
    { disease: "measles", kind, createdAt: "2026-12-26", ...(until ? { until } : {}) },
  ],
});
const postponed = recorded("postponedUntil", "2027-03-01");
/** Pregnant up to and on 2027-05-01. */
const pregnant: GuestProfile = {
  ...profile,
  pregnancy: { status: "pregnant", dueDate: "2027-05-01", setAt: "2026-11-02" },
};

const next = {
  number: 2,
  earliest: "2026-12-01",
  due: "2027-01-10",
  overdue: "2027-01-17",
};
type Result = Omit<Assessment, "disease" | "reasons">;
const unknown: Result = { bucket: "unknown" };
const upcoming: Result = { bucket: "upcoming", nextDose: next };
const upcomingLines = ["Mũi 2", "Ngày đến hạn: 10/01/2027"];

interface Given {
  profile?: GuestProfile;
  snapshot?: Snapshot;
  today?: string;
}
/** The one group of an advice about one disease. */
function groupOf(result: Result, reasons: Reason[], given: Given = {}): AdviceGroup {
  const [first, ...rest] = reasons;
  const assessment: Assessment = {
    disease: "measles",
    ...result,
    ...(first ? { reasons: [first, ...rest] } : {}),
  };
  const groups = groupAdvice(
    { ruleSetVersion: "v1", today: given.today ?? today, assessments: [assessment] },
    given.profile ?? profile,
    given.snapshot ?? snapshot,
  );
  expect(groups).toHaveLength(1);
  return groups[0]!;
}
/** The lines of the one item. */
function linesOf(result: Result, reasons: Reason[], given?: Given): string[] {
  const { items, askDoctor } = groupOf(result, reasons, given);
  const all = [...items, ...(askDoctor?.items ?? [])];
  expect(all).toHaveLength(1);
  expect(all[0]).toMatchObject({ id: "measles", name: "Sởi" });
  return all[0]!.lines;
}

/** A reason about one dose. */
const invalidDose = (dose: string): Reason => ({
  code: "DOSE_INVALID",
  params: { checks: ["minAge"], dose, number: 1 },
});
/** The line of a reason about one of these doses. */
const doseLines = (doses: GuestDose[], dose: string, ruleSet = snapshot) =>
  linesOf(unknown, [{ code: "PREVIOUS_DOSE_DATE_UNKNOWN", params: { dose } }], {
    profile: { ...profile, doses },
    snapshot: ruleSet,
  });
/** The last line of an item with a lead time from these rules. */
const leadTimeLine = (rules: Snapshot["rules"]) =>
  linesOf(upcoming, [{ code: "PRE_PREGNANCY" }], { snapshot: { ...snapshot, rules } }).at(-1);
const seriesOf = (product?: string): SeriesRef => ({
  series: "s",
  ...(product ? { product } : {}),
});
/** The last line of an item whose schedules are of these products. */
const comparedLine = (a?: string, b?: string, ...others: (string | undefined)[]) =>
  linesOf(upcoming, [
    {
      code: "SAFEST_SERIES",
      params: { candidates: [seriesOf(a), seriesOf(b), ...others.map(seriesOf)] },
    },
  ]).at(-1);

const birthDateImprecise: Reason = {
  code: "BIRTH_DATE_IMPRECISE",
  params: { hint: "birthMonth" },
};
const booster: Reason = { code: "BOOSTER_DUE" };
const complete: Reason = { code: "COMPLETE" };
const live: Reason = { code: "LIVE_VACCINE_BEFORE_PREGNANCY" };
const postpartum: Reason = { code: "POSTPARTUM_ASK_DOCTOR" };
const capped: Reason = { code: "DUE_CAPPED_BY_MAX_AGE", params: { lastDay: "2026-07-23" } };
const liveLine = "Có thể đã tiêm vaccine sống gần hoặc trong thai kỳ — hỏi bác sĩ";
const suspendedLine = "Tạm ngưng tính lịch — tham khảo bác sĩ";
const askWhetherUsable = "Đang mang thai — hỏi bác sĩ vaccine này có dùng được không";

describe("each reason code", () => {
  /** Every code with the result it shows on and all the lines of that item. */
  const cases: { [C in Reason["code"]]: [Result, Reason, string[]] } = {
    BIRTH_DATE_IMPRECISE: [unknown, birthDateImprecise, ["Nhập tháng sinh để gợi ý chính xác hơn"]],
    NO_BIRTH_DATE: [
      unknown,
      { code: "NO_BIRTH_DATE" },
      ["Chưa có ngày sinh nên chưa tính được lịch — nhập ngày sinh trong hồ sơ"],
    ],
    INVALID_DATE: [
      unknown,
      { code: "INVALID_DATE", params: { dose: "d1" } },
      ["Mũi tiêm ngày 15/03/2020: ngày tiêm không hợp lệ — sửa lại ngày tiêm"],
    ],
    OUT_OF_RANGE: [
      unknown,
      { code: "OUT_OF_RANGE", params: { dose: "d1" } },
      ["Mũi tiêm ngày 15/03/2020: ngày tiêm không hợp lệ — sửa lại ngày tiêm"],
    ],
    UNEXPECTED_VALUE: [
      unknown,
      { code: "UNEXPECTED_VALUE", params: { dose: "d4" } },
      ["Mũi tiêm không nhớ ngày: ngày tiêm không hợp lệ — sửa lại ngày tiêm"],
    ],
    DATE_IN_FUTURE: [
      unknown,
      { code: "DATE_IN_FUTURE", params: { dose: "d1" } },
      ["Mũi tiêm ngày 15/03/2020: ngày tiêm sau hôm nay — kiểm tra lại ngày tiêm"],
    ],
    DATE_BEFORE_BIRTH: [
      unknown,
      { code: "DATE_BEFORE_BIRTH", params: { dose: "d1" } },
      [
        "Mũi tiêm ngày 15/03/2020: ngày tiêm sớm hơn ngày sinh — kiểm tra lại ngày tiêm hoặc ngày sinh",
      ],
    ],
    UNKNOWN_PRODUCT: [
      unknown,
      { code: "UNKNOWN_PRODUCT", params: { dose: "d1" } },
      [
        "Mũi tiêm ngày 15/03/2020: vaccine đã ghi không có trong danh mục hiện tại — nhập lại tên vaccine theo sổ tiêm",
      ],
    ],
    OVERLAPPING_ESTIMATED_DATES: [
      unknown,
      { code: "OVERLAPPING_ESTIMATED_DATES", params: { doses: ["d1", "d2"] } },
      ["Không rõ mũi nào tiêm trước — nhập ngày chính xác hơn hoặc số thứ tự của các mũi"],
    ],
    NUMBERING_CONFLICT: [
      unknown,
      { code: "NUMBERING_CONFLICT", params: { dose: "d1", number: 2 } },
      [
        "Số thứ tự mũi bị trùng hoặc không khớp với ngày tiêm — kiểm tra lại số thứ tự và ngày tiêm",
      ],
    ],
    DOSE_INVALID: [
      unknown,
      { code: "DOSE_INVALID", params: { checks: ["minAge"], dose: "d1", number: 1 } },
      ["Mũi tiêm ngày 15/03/2020: có thể sớm hơn khuyến cáo — hỏi bác sĩ có cần tiêm lại không"],
    ],
    DOSE_AFTER_MAX_AGE: [
      unknown,
      { code: "DOSE_AFTER_MAX_AGE", params: { checks: ["maxAgeStart"], dose: "d1", number: 1 } },
      ["Mũi tiêm ngày 15/03/2020: tiêm sau độ tuổi khuyến cáo — hỏi bác sĩ"],
    ],
    DOSE_POSSIBLY_INVALID: [
      unknown,
      { code: "DOSE_POSSIBLY_INVALID", params: { checks: ["minAge"], dose: "d2", number: 1 } },
      [
        "Mũi tiêm tháng 03/2020: chưa chắc đúng độ tuổi hoặc khoảng cách khuyến cáo — kiểm tra ngày của các mũi và ngày sinh, hoặc hỏi bác sĩ",
      ],
    ],
    DOSE_POSSIBLY_EXTRA: [
      unknown,
      { code: "DOSE_POSSIBLY_EXTRA", params: { dose: "d3" } },
      ["Mũi tiêm năm 2020: bổ sung ngày tiêm, tên vaccine của mũi này hoặc ngày sinh để tính lịch"],
    ],
    PREVIOUS_DOSE_DATE_UNKNOWN: [
      unknown,
      { code: "PREVIOUS_DOSE_DATE_UNKNOWN", params: { dose: "d4" } },
      ["Mũi tiêm không nhớ ngày: cần kiểm tra sổ tiêm / hỏi bác sĩ"],
    ],
    CHECK_PRODUCT_NAME: [
      unknown,
      { code: "CHECK_PRODUCT_NAME" },
      ["Kiểm tra tên vaccine trong sổ tiêm"],
    ],
    MIXED_PRODUCTS: [
      unknown,
      { code: "MIXED_PRODUCTS" },
      ["Chưa rõ áp dụng lịch của loại vaccine nào cho các mũi đã tiêm — hỏi bác sĩ"],
    ],
    OUT_OF_AGE_UNCERTAIN: [
      unknown,
      { code: "OUT_OF_AGE_UNCERTAIN", params: { numbers: [1, 2] } },
      ["Có thể đã quá tuổi tiêm mũi tiếp theo — nhập ngày tiêm chính xác của mũi 1, 2 để biết"],
    ],
    NO_SERIES_IN_EFFECT: [
      unknown,
      { code: "NO_SERIES_IN_EFFECT" },
      ["VaxBook hiện không có lịch tiêm cho bệnh này"],
    ],
    CATCH_UP_ASK_DOCTOR: [unknown, { code: "CATCH_UP_ASK_DOCTOR" }, ["Lịch tiêm bù — hỏi bác sĩ"]],
    RULE_CHANGE_PENDING: [
      unknown,
      { code: "RULE_CHANGE_PENDING" },
      ["Khuyến cáo sắp thay đổi — hỏi bác sĩ"],
    ],
    NOT_ENTERED: [unknown, { code: "NOT_ENTERED" }, ["Chưa nhập mũi tiếp theo — kiểm tra sổ tiêm"]],
    FORGOT_CHILDHOOD: [unknown, { code: "FORGOT_CHILDHOOD" }, []],
    DECLARED_UNKNOWN: [
      unknown,
      { code: "DECLARED_UNKNOWN" },
      ["Chưa rõ đã tiêm hay chưa — bác sĩ có thể chỉ định xét nghiệm kháng thể hoặc tiêm bù"],
    ],
    SUSPENDED: [unknown, { code: "SUSPENDED" }, [suspendedLine]],
    DUE_CAPPED_BY_MAX_AGE: [upcoming, capped, [...upcomingLines, "Hạn chót 23/07/2026"]],
    SERIES_MAY_NOT_COMPLETE: [
      upcoming,
      { code: "SERIES_MAY_NOT_COMPLETE", params: { lastDay: "2026-08-12" } },
      [
        ...upcomingLines,
        "Có thể không kịp đủ phác đồ — hỏi bác sĩ sớm. Mũi này chỉ còn tiêm được đến hết ngày 12/08/2026",
      ],
    ],
    BOOSTER_DUE: [
      upcoming,
      booster,
      [
        "Mũi nhắc lại",
        "Ngày đến hạn: 10/01/2027",
        "Chưa rõ lịch sử tiêm nên tạm tính như đã tiêm đủ các mũi cơ bản — kiểm tra sổ tiêm, hoặc hỏi bác sĩ có cần tiêm từ đầu không",
      ],
    ],
    ALTERNATIVE_PLANS: [
      upcoming,
      { code: "ALTERNATIVE_PLANS", params: { series: "s" } },
      [...upcomingLines, "Có nhiều lịch tiêm cho mũi này — hỏi bác sĩ"],
    ],
    SAFEST_SERIES: [
      upcoming,
      {
        code: "SAFEST_SERIES",
        params: {
          candidates: [
            { product: "a", series: "s1" },
            { product: "b", series: "s2" },
            { series: "s3" },
          ],
        },
      },
      [
        ...upcomingLines,
        "Mỗi loại vaccine có thể có lịch riêng. VaxBook tính theo hướng an toàn nhất: nhiều mũi nhất, khoảng cách dài nhất. Đã so các lịch: Priorix, MVVac, lịch chung",
      ],
    ],
    AGE_AT_START_UNCERTAIN: [
      upcoming,
      {
        code: "AGE_AT_START_UNCERTAIN",
        params: { candidates: [{ series: "s1" }, { series: "s2" }] },
      },
      [...upcomingLines, "Chưa chắc phác đồ nào đúng với tuổi lúc tiêm mũi đầu — hỏi bác sĩ"],
    ],
    INTERVAL_UNVERIFIABLE: [
      upcoming,
      { code: "INTERVAL_UNVERIFIABLE", params: { dose: "d1", number: 2 } },
      [
        ...upcomingLines,
        "Mũi tiêm ngày 15/03/2020: không kiểm tra được khoảng cách — đối chiếu sổ tiêm",
      ],
    ],
    PRODUCT_NOT_IN_CATALOG: [
      { bucket: "complete" },
      { code: "PRODUCT_NOT_IN_CATALOG", params: { doses: ["d1"] } },
      ["Chưa đối chiếu được tên vaccine đã nhập với danh mục — hỏi bác sĩ đã đủ mũi chưa"],
    ],
    PRE_PREGNANCY: [
      upcoming,
      { code: "PRE_PREGNANCY" },
      [...upcomingLines, "Nên tiêm xong ít nhất 3 tháng trước khi mang thai"],
    ],
    POSTPARTUM_ASK_DOCTOR: [upcoming, postpartum, [...upcomingLines, "Sau sinh — hỏi bác sĩ"]],
    IMPLIED_EARLIER_DOSES: [
      unknown,
      { code: "IMPLIED_EARLIER_DOSES", params: { numbers: [1, 2] } },
      ["Tính như đã tiêm mũi 1, 2 dù chưa có trong lịch sử — kiểm tra lại số thứ tự mũi"],
    ],
    SWITCHED_PRODUCT: [
      unknown,
      { code: "SWITCHED_PRODUCT" },
      ["Đổi loại vaccine giữa chừng — hỏi bác sĩ"],
    ],
    LIVE_VACCINE_BEFORE_PREGNANCY: [{ bucket: "complete" }, live, [liveLine]],
    IN_PREGNANCY: [
      { block: "infoOnly" },
      { code: "IN_PREGNANCY" },
      ["Trong thai kỳ — hỏi bác sĩ về thời điểm"],
    ],
    DECLARED_IMMUNE: [
      { block: "acknowledged" },
      { code: "DECLARED_IMMUNE" },
      ["Đã có miễn dịch (xét nghiệm / đã mắc)"],
    ],
    DECLARED_DOCTOR_ADVISED_AGAINST: [
      { block: "acknowledged" },
      { code: "DECLARED_DOCTOR_ADVISED_AGAINST" },
      ["Bác sĩ khuyên không tiêm"],
    ],
    DECLARED_POSTPONED_UNTIL: [
      { block: "acknowledged" },
      { code: "DECLARED_POSTPONED_UNTIL" },
      ["Hoãn đến 01/03/2027"],
    ],
    DECLARED_DECLINED: [
      { block: "acknowledged" },
      { code: "DECLARED_DECLINED" },
      ["Tôi chọn không tiêm lúc này"],
    ],
    COMPLETE: [{ bucket: "complete" }, complete, []],
    ON_TRACK: [
      { bucket: "complete", nextDose: next },
      { code: "ON_TRACK" },
      ["Đang theo phác đồ — mũi tiếp dự kiến 01/2027"],
    ],
    OUT_OF_AGE: [{ block: "outOfAge" }, { code: "OUT_OF_AGE" }, []],
    INFO_ONLY: [{ block: "infoOnly" }, { code: "INFO_ONLY" }, []],
    PREGNANCY_DEFERRED: [{ block: "pregnancyDeferred" }, { code: "PREGNANCY_DEFERRED" }, []],
    FIRST_DOSE_DATE_ASSUMED: [
      { ...upcoming, estimated: true },
      { code: "FIRST_DOSE_DATE_ASSUMED", params: { dose: "d1" } },
      [...upcomingLines, "⚠️ dựa trên thông tin ước lượng"],
    ],
  };

  test("there are 49", () => {
    expect(Object.keys(cases)).toHaveLength(49);
  });
  test.each(Object.entries(cases))("%s", (code, [result, reason, lines]) => {
    expect(reason.code).toBe(code);
    // The day of a postponement is in the profile, not in the reason.
    const given = code === "DECLARED_POSTPONED_UNTIL" ? { profile: postponed } : {};
    expect(linesOf(result, [reason], given)).toEqual(lines);
  });

  test("is told only where it belongs", () => {
    const dated = ["overdue", "due", "upcoming", "complete", "notYetScheduled"];
    const either = ["unknown", ...dated];
    const others = ["outOfAge", "infoOnly", "acknowledged", "pregnancyDeferred", "inPregnancy"];
    const places: { [C in Reason["code"]]: string[] } = {
      BIRTH_DATE_IMPRECISE: ["unknown"],
      NO_BIRTH_DATE: ["unknown"],
      INVALID_DATE: ["unknown"],
      OUT_OF_RANGE: ["unknown"],
      UNEXPECTED_VALUE: ["unknown"],
      DATE_IN_FUTURE: ["unknown"],
      DATE_BEFORE_BIRTH: ["unknown"],
      UNKNOWN_PRODUCT: ["unknown"],
      OVERLAPPING_ESTIMATED_DATES: ["unknown"],
      NUMBERING_CONFLICT: ["unknown"],
      DOSE_INVALID: ["unknown"],
      DOSE_AFTER_MAX_AGE: ["unknown"],
      DOSE_POSSIBLY_INVALID: ["unknown"],
      DOSE_POSSIBLY_EXTRA: ["unknown"],
      PREVIOUS_DOSE_DATE_UNKNOWN: ["unknown"],
      CHECK_PRODUCT_NAME: ["unknown"],
      MIXED_PRODUCTS: ["unknown"],
      OUT_OF_AGE_UNCERTAIN: ["unknown"],
      NO_SERIES_IN_EFFECT: ["unknown"],
      CATCH_UP_ASK_DOCTOR: ["unknown"],
      RULE_CHANGE_PENDING: ["unknown"],
      NOT_ENTERED: ["unknown"],
      FORGOT_CHILDHOOD: [],
      DECLARED_UNKNOWN: ["unknown"],
      SUSPENDED: ["unknown"],
      DUE_CAPPED_BY_MAX_AGE: either,
      SERIES_MAY_NOT_COMPLETE: either,
      BOOSTER_DUE: dated,
      ALTERNATIVE_PLANS: dated,
      SAFEST_SERIES: dated,
      AGE_AT_START_UNCERTAIN: dated,
      INTERVAL_UNVERIFIABLE: dated,
      PRODUCT_NOT_IN_CATALOG: dated,
      PRE_PREGNANCY: dated,
      POSTPARTUM_ASK_DOCTOR: dated,
      IMPLIED_EARLIER_DOSES: either,
      SWITCHED_PRODUCT: either,
      LIVE_VACCINE_BEFORE_PREGNANCY: [...either, ...others],
      IN_PREGNANCY: ["infoOnly", "acknowledged"],
      DECLARED_IMMUNE: ["acknowledged"],
      DECLARED_DOCTOR_ADVISED_AGAINST: ["acknowledged"],
      DECLARED_POSTPONED_UNTIL: ["acknowledged"],
      DECLARED_DECLINED: ["acknowledged"],
      COMPLETE: [],
      ON_TRACK: [],
      OUT_OF_AGE: [],
      INFO_ONLY: [],
      PREGNANCY_DEFERRED: [],
      FIRST_DOSE_DATE_ASSUMED: [],
    };
    const results: Record<string, Result> = {
      unknown,
      overdue: { bucket: "overdue", nextDose: next },
      due: { bucket: "due", nextDose: next },
      upcoming,
      complete: { bucket: "complete", nextDose: next },
      notYetScheduled: { block: "notYetScheduled", nextDose: next },
      outOfAge: { block: "outOfAge" },
      infoOnly: { block: "infoOnly" },
      acknowledged: { block: "acknowledged" },
      pregnancyDeferred: { block: "pregnancyDeferred" },
      inPregnancy: { block: "inPregnancy" },
    };
    const told = Object.entries(cases).map(([code, [, reason]]) => [
      code,
      Object.entries(results)
        // The first line is that of the next dose, which a booster changes.
        .filter(([, result]) => linesOf(result, [reason]).length > linesOf(result, []).length)
        .map(([place]) => place),
    ]);
    expect(Object.fromEntries(told)).toEqual(places);
  });

  test("keeps the profile in Chưa nhập xong where spec F05.13 has it on ⚪ alone", () => {
    const stays: { [C in Reason["code"]]: boolean } = {
      BIRTH_DATE_IMPRECISE: true,
      NO_BIRTH_DATE: true,
      INVALID_DATE: true,
      OUT_OF_RANGE: true,
      UNEXPECTED_VALUE: true,
      DATE_IN_FUTURE: true,
      DATE_BEFORE_BIRTH: true,
      UNKNOWN_PRODUCT: true,
      OVERLAPPING_ESTIMATED_DATES: true,
      NUMBERING_CONFLICT: true,
      DOSE_INVALID: true,
      DOSE_AFTER_MAX_AGE: true,
      DOSE_POSSIBLY_INVALID: true,
      DOSE_POSSIBLY_EXTRA: true,
      // A dose without a remembered date counts as entered (spec F03.6).
      PREVIOUS_DOSE_DATE_UNKNOWN: false,
      CHECK_PRODUCT_NAME: true,
      MIXED_PRODUCTS: true,
      OUT_OF_AGE_UNCERTAIN: true,
      NO_SERIES_IN_EFFECT: true,
      CATCH_UP_ASK_DOCTOR: true,
      RULE_CHANGE_PENDING: true,
      NOT_ENTERED: true,
      FORGOT_CHILDHOOD: true,
      DECLARED_UNKNOWN: true,
      SUSPENDED: true,
      DUE_CAPPED_BY_MAX_AGE: false,
      SERIES_MAY_NOT_COMPLETE: false,
      BOOSTER_DUE: false,
      ALTERNATIVE_PLANS: false,
      SAFEST_SERIES: false,
      AGE_AT_START_UNCERTAIN: false,
      INTERVAL_UNVERIFIABLE: false,
      PRODUCT_NOT_IN_CATALOG: false,
      PRE_PREGNANCY: false,
      POSTPARTUM_ASK_DOCTOR: false,
      // On both, and yet likely to be corrected.
      IMPLIED_EARLIER_DOSES: true,
      SWITCHED_PRODUCT: false,
      LIVE_VACCINE_BEFORE_PREGNANCY: false,
      IN_PREGNANCY: false,
      DECLARED_IMMUNE: false,
      DECLARED_DOCTOR_ADVISED_AGAINST: false,
      DECLARED_POSTPONED_UNTIL: false,
      DECLARED_DECLINED: false,
      COMPLETE: false,
      ON_TRACK: false,
      OUT_OF_AGE: false,
      INFO_ONLY: false,
      PREGNANCY_DEFERRED: false,
      FIRST_DOSE_DATE_ASSUMED: false,
    };
    /** Whether it stays, with this reason beside a dose without a remembered date. */
    const staysWith = (reason: Reason) =>
      !nothingLeftToEnter(
        {
          snapshot,
          suspensions: [],
          evaluate: () => ({
            ruleSetVersion: "v1",
            today,
            assessments: [
              {
                disease: "measles",
                bucket: "unknown",
                reasons: [cases.PREVIOUS_DOSE_DATE_UNKNOWN[1], reason],
              },
            ],
          }),
        },
        { ...profile, historyStatus: "notFinished" },
        today,
      );
    const found = Object.entries(cases).map(([code, [, reason]]) => [code, staysWith(reason)]);
    expect(Object.fromEntries(found)).toEqual(stays);
    // With the question of an adult, which has no line.
    for (const code of ["NOT_ENTERED", "FORGOT_CHILDHOOD"] as const) {
      expect(staysWith({ code, params: { variant: "everVaccinated" } })).toBe(true);
    }
  });

  test("keeps what a user declared on a disease that is also suspended", () => {
    const reasons = [cases.DECLARED_POSTPONED_UNTIL[1], cases.SUSPENDED[1]];
    expect(linesOf({ block: "acknowledged" }, reasons, { profile: postponed })).toEqual([
      "Hoãn đến 01/03/2027",
    ]);
  });

  test("shows no next dose and no last day in the blocks that have no dates", () => {
    const places: Result[] = [
      { block: "outOfAge" },
      { block: "infoOnly" },
      { block: "acknowledged" },
      { block: "pregnancyDeferred" },
      { block: "inPregnancy" },
    ];
    for (const place of places) {
      expect(
        linesOf({ ...place, nextDose: next }, [capped, cases.SERIES_MAY_NOT_COMPLETE[1]]),
      ).toEqual([]);
    }
  });
});

describe("an unclear item with a last day", () => {
  const ageLimit = "Bệnh này có giới hạn tuổi tiêm, có thể sắp hết — hỏi bác sĩ sớm";
  const mayNotComplete: Reason = {
    code: "SERIES_MAY_NOT_COMPLETE",
    params: { lastDay: "2027-01-08" },
  };

  test.each([capped, mayNotComplete])("tells the limit and no date: $code", (reason) => {
    const lines = linesOf({ ...unknown, nextDose: next }, [reason, { code: "NOT_ENTERED" }]);
    expect(lines).toEqual([ageLimit, "Chưa nhập mũi tiếp theo — kiểm tra sổ tiêm"]);
  });

  test("tells it once: not beside the birth date, nor when suspended", () => {
    expect(linesOf(unknown, [birthDateImprecise, capped])).toEqual([
      "Nhập tháng sinh để gợi ý chính xác hơn — bệnh này có giới hạn tuổi tiêm, có thể sắp hết hoặc đã quá",
    ]);
    expect(linesOf(unknown, [mayNotComplete, { code: "SUSPENDED" }])).toEqual([suspendedLine]);
  });
});

test("a disease without a recorded dose is not entered at all", () => {
  const other: GuestDose = {
    id: "x",
    diseases: ["hpv"],
    date: { precision: "day", value: "2020-03-15" },
  };
  expect(
    linesOf(unknown, [{ code: "NOT_ENTERED" }], { profile: { ...profile, doses: [other] } }),
  ).toEqual(["Chưa nhập — kiểm tra sổ tiêm"]);
});

/** A profile whose one dose is for these diseases and has a typed vaccine name. */
const typed = (diseases: [string]): Given => ({
  profile: {
    ...profile,
    doses: [{ id: "x", diseases, date: { precision: "unknown" }, freeProduct: "Rotarix" }],
  },
});
describe("a next dose on compared schedules", () => {
  const compared: Reason = {
    code: "SAFEST_SERIES",
    params: { candidates: [seriesOf("a"), seriesOf("a")] },
  };
  const explanation =
    "Mỗi loại vaccine có thể có lịch riêng. VaxBook tính theo hướng an toàn nhất: nhiều mũi nhất, khoảng cách dài nhất.";
  const unmatched =
    "Chưa đối chiếu được tên vaccine đã nhập với danh mục — hỏi bác sĩ có cần thêm mũi này không";
  test("may not be needed when the name of a dose was typed", () => {
    expect(linesOf(upcoming, [compared], typed(["measles"]))).toEqual([
      ...upcomingLines,
      unmatched,
      explanation,
    ]);
  });

  test("is told as it is otherwise", () => {
    expect(linesOf(upcoming, [compared])).toEqual([...upcomingLines, explanation]);
    expect(linesOf(upcoming, [compared], typed(["hpv"]))).toEqual([...upcomingLines, explanation]);
    expect(linesOf(upcoming, [], typed(["measles"]))).toEqual(upcomingLines);
    expect(linesOf({ bucket: "complete" }, [compared], typed(["measles"]))).toEqual([explanation]);
    expect(linesOf(unknown, [compared], typed(["measles"]))).toEqual([]);
  });
});

test("an unclear item tells every reason in the engine's order, and the same text once", () => {
  const catchUp: Reason = { code: "CATCH_UP_ASK_DOCTOR" };
  expect(
    linesOf(unknown, [invalidDose("d2"), invalidDose("d1"), invalidDose("d2"), catchUp]),
  ).toEqual([
    "Mũi tiêm tháng 03/2020: có thể sớm hơn khuyến cáo — hỏi bác sĩ có cần tiêm lại không",
    "Mũi tiêm ngày 15/03/2020: có thể sớm hơn khuyến cáo — hỏi bác sĩ có cần tiêm lại không",
    "Lịch tiêm bù — hỏi bác sĩ",
  ]);
});

describe("the dose of a reason", () => {
  const sameDay = { precision: "day" as const, value: "2020-03-15" };

  test("catalog names tell two doses on the same day apart, with no label for a retired product", () => {
    const doses: GuestDose[] = [
      { id: "x", diseases: ["measles"], date: sameDay, product: "a" },
      { id: "y", diseases: ["measles"], date: sameDay, product: "old" },
    ];
    const ruleSet: Snapshot = {
      ...snapshot,
      products: [
        ...(snapshot.products ?? []),
        { id: "old", name: "Rouvax", diseases: ["measles"], live: true, retired: true },
      ],
    };
    expect(doseLines(doses, "x", ruleSet)).toEqual([
      "Mũi tiêm ngày 15/03/2020 (Priorix): cần kiểm tra sổ tiêm / hỏi bác sĩ",
    ]);
    expect(doseLines(doses, "y", ruleSet)).toEqual([
      "Mũi tiêm ngày 15/03/2020 (Rouvax): cần kiểm tra sổ tiêm / hỏi bác sĩ",
    ]);
  });

  test("a product missing from the catalog has no name in brackets", () => {
    const doses: GuestDose[] = [
      { id: "x", diseases: ["measles"], date: sameDay, product: "missing" },
      { id: "y", diseases: ["measles"], date: sameDay, product: "a" },
    ];
    expect(doseLines(doses, "x")).toEqual([
      "Mũi tiêm ngày 15/03/2020: cần kiểm tra sổ tiêm / hỏi bác sĩ",
    ]);
  });

  test("has its vaccine name when another dose of the disease has the same date", () => {
    const doses: GuestDose[] = [
      { id: "x", diseases: ["measles"], date: sameDay, freeProduct: "MMR II" },
      { id: "y", diseases: ["measles"], date: sameDay },
    ];
    expect(doseLines(doses, "x")).toEqual([
      "Mũi tiêm ngày 15/03/2020 (MMR II): cần kiểm tra sổ tiêm / hỏi bác sĩ",
    ]);
    expect(doseLines(doses, "y")).toEqual([
      "Mũi tiêm ngày 15/03/2020: cần kiểm tra sổ tiêm / hỏi bác sĩ",
    ]);
  });

  test("has no vaccine name when the other dose is for another disease or on another date", () => {
    const doses: GuestDose[] = [
      { id: "x", diseases: ["measles"], date: sameDay, freeProduct: "MMR II" },
      { id: "y", diseases: ["hpv"], date: sameDay },
      { id: "z", diseases: ["measles"], date: { precision: "month", value: "2020-03" } },
    ];
    expect(doseLines(doses, "x")).toEqual([
      "Mũi tiêm ngày 15/03/2020: cần kiểm tra sổ tiêm / hỏi bác sĩ",
    ]);
  });

  test("has its vaccine name when neither date is remembered", () => {
    const date = { precision: "unknown" as const };
    const doses: GuestDose[] = [
      { id: "x", diseases: ["measles"], date, freeProduct: "MMR II" },
      { id: "y", diseases: ["measles"], date, freeProduct: "Priorix" },
    ];
    expect(doseLines(doses, "y")).toEqual([
      "Mũi tiêm không nhớ ngày (Priorix): cần kiểm tra sổ tiêm / hỏi bác sĩ",
    ]);
  });

  test("must be in the profile", () => {
    expect(() => doseLines([], "x")).toThrow("dose");
  });
});

describe("an imprecise birth date", () => {
  const fullBirthDate: Reason = {
    code: "BIRTH_DATE_IMPRECISE",
    params: { hint: "fullBirthDate" },
  };
  const limit = " — bệnh này có giới hạn tuổi tiêm, có thể sắp hết hoặc đã quá";

  test("asks for the full date", () => {
    expect(linesOf(unknown, [fullBirthDate])).toEqual(["Nhập ngày sinh đầy đủ"]);
  });

  test("names the age limit beside a last day or out of age, without a date", () => {
    const mayNotComplete: Reason = {
      code: "SERIES_MAY_NOT_COMPLETE",
      params: { lastDay: "2027-01-05" },
    };
    for (const beside of [capped, mayNotComplete, { code: "OUT_OF_AGE" } as const]) {
      expect(linesOf(unknown, [fullBirthDate, beside])).toEqual([`Nhập ngày sinh đầy đủ${limit}`]);
      expect(linesOf(unknown, [birthDateImprecise, beside])).toEqual([
        `Nhập tháng sinh để gợi ý chính xác hơn${limit}`,
      ]);
    }
  });

  test("weakens what can hold for only some birth dates", () => {
    expect(
      linesOf(unknown, [
        fullBirthDate,
        { code: "DOSE_AFTER_MAX_AGE", params: { checks: ["maxAgeStart"], dose: "d1", number: 1 } },
        { code: "CATCH_UP_ASK_DOCTOR" },
        { code: "RULE_CHANGE_PENDING" },
      ]),
    ).toEqual([
      "Nhập ngày sinh đầy đủ",
      "Mũi tiêm ngày 15/03/2020: có thể đã tiêm sau độ tuổi khuyến cáo — hỏi bác sĩ",
      "Có thể cần lịch tiêm bù — hỏi bác sĩ",
      "Khuyến cáo có thể sắp thay đổi — hỏi bác sĩ",
    ]);
  });
});

describe("the question whether a person was ever vaccinated", () => {
  const variant = { variant: "everVaccinated" as const };
  const notEntered: Reason = { code: "NOT_ENTERED", params: variant };
  const forgot: Reason = { code: "FORGOT_CHILDHOOD", params: variant };
  // The engine marks no disease that has a dose or a history record.
  const empty: GuestProfile = { ...profile, doses: [] };
  const ended = recorded("postponedUntil", "2026-12-01");
  /** The one item of the advice. */
  function itemOf(result: Result, reasons: Reason[], given: Given = { profile: empty }) {
    const { items, askDoctor } = groupOf(result, reasons, given);
    return [...items, ...(askDoctor?.items ?? [])][0]!;
  }

  test.each([notEntered, forgot])("is asked, and replaces no other line: $code", (reason) => {
    expect(itemOf(unknown, [reason])).toEqual({
      id: "measles",
      name: "Sởi",
      lines: [],
      recordLink: "add",
      question: {},
    });
  });

  test("leaves every line but Chưa nhập", () => {
    const item = itemOf(
      { ...unknown, estimated: true },
      [birthDateImprecise, notEntered, live, { code: "CATCH_UP_ASK_DOCTOR" }],
      { profile: empty },
    );
    expect(item.question).toEqual({});
    expect(item.lines).toEqual([
      "Nhập tháng sinh để gợi ý chính xác hơn",
      liveLine,
      "Có thể cần lịch tiêm bù — hỏi bác sĩ",
      "⚠️ dựa trên thông tin ước lượng",
    ]);
  });

  test("keeps the group of the forgotten childhood", () => {
    const group = groupOf(unknown, [forgot], { profile: empty });
    expect(group.items).toEqual([]);
    expect(group.askDoctor?.items.map(({ question }) => question)).toEqual([{}]);
  });

  test("has the record that the item shows, so that an answer can be checked against it", () => {
    const item = itemOf(unknown, [notEntered], { profile: ended });
    expect(item.question).toEqual({
      record: {
        disease: "measles",
        kind: "postponedUntil",
        until: "2026-12-01",
        createdAt: "2026-12-26",
      },
    });
    expect(item.lines).toEqual([
      "Ghi nhận “Hoãn đến 01/12/2026” đã hết hạn. Gợi ý cho bệnh này tính như khi chưa ghi nhận gì.",
    ]);
  });

  test("is not asked without the mark, and Chưa nhập stays", () => {
    const item = itemOf(unknown, [{ code: "NOT_ENTERED" }]);
    expect(item).not.toHaveProperty("question");
    expect(item.lines).toEqual(["Chưa nhập — kiểm tra sổ tiêm"]);
    expect(itemOf(unknown, [{ code: "FORGOT_CHILDHOOD" }])).not.toHaveProperty("question");
  });

  test.each<Result>([
    { block: "inPregnancy" },
    { block: "acknowledged" },
    { block: "pregnancyDeferred" },
    { block: "outOfAge" },
    { block: "infoOnly" },
  ])("is not asked in the block $block", (result) => {
    expect(itemOf(result, [notEntered])).not.toHaveProperty("question");
  });
});

describe("a suspended disease", () => {
  const suspended: Reason = { code: "SUSPENDED" };

  test.each<Reason>([
    { code: "NOT_ENTERED", params: { variant: "everVaccinated" } },
    { code: "FORGOT_CHILDHOOD", params: { variant: "everVaccinated" } },
    { code: "ALTERNATIVE_PLANS", params: { series: "s" } },
    { code: "IMPLIED_EARLIER_DOSES", params: { numbers: [1] } },
  ])("shows only the suspension beside $code", (masked) => {
    const group = groupOf({ ...unknown, estimated: true }, [masked, suspended]);
    expect(group.items).toEqual([
      { id: "measles", name: "Sởi", lines: [suspendedLine], recordLink: "add" },
    ]);
    expect(group.askDoctor).toBeUndefined();
  });

  test("keeps the note about a live vaccine", () => {
    expect(linesOf(unknown, [{ code: "NOT_ENTERED" }, live, suspended])).toEqual([
      liveLine,
      suspendedLine,
    ]);
  });
});

describe("the groups", () => {
  test("have their headings, in order", () => {
    const results: Result[] = [
      { block: "inPregnancy" },
      { block: "pregnancyDeferred" },
      { block: "acknowledged" },
      { block: "infoOnly" },
      { block: "outOfAge" },
      { block: "notYetScheduled", nextDose: next },
      { bucket: "complete" },
      unknown,
      { bucket: "upcoming", nextDose: next },
      { bucket: "due", nextDose: next },
      { bucket: "overdue", nextDose: next },
    ];
    const diseases = results.map((_, i) => ({ id: `d${i}`, name: `Bệnh ${i}` }));
    const [first, ...rest] = diseases;
    const groups = groupAdvice(
      {
        ruleSetVersion: "v1",
        today,
        assessments: results.map((result, i) => ({ disease: `d${i}`, ...result })),
      },
      profile,
      { ...snapshot, diseases: [first!, ...rest] },
    );
    expect(groups.map(({ emoji, heading, isBlock }) => [emoji, heading, isBlock])).toEqual([
      ["🔴", "Quá hạn / cần tiêm bù", false],
      ["🟠", "Đến hạn", false],
      ["🟡", "Sắp tới", false],
      ["⚪", "Chưa rõ", false],
      ["✅", "Đã hoàn thành", false],
      [undefined, "Chưa tới lịch tiêm", true],
      [undefined, "Không còn trong độ tuổi tiêm — hỏi bác sĩ", true],
      [undefined, "Chỉ lưu trữ — không nhắc lịch", true],
      [undefined, "Đã ghi nhận", true],
      [undefined, "Hoãn trong thai kỳ — hỏi bác sĩ", true],
      [undefined, "Trong thai kỳ — hỏi bác sĩ về thời điểm", true],
    ]);
  });

  test("a forgotten childhood is in a group inside the unclear one", () => {
    const forgotten: Reason = { code: "FORGOT_CHILDHOOD" };
    expect(groupOf({ block: "acknowledged" }, [forgotten]).askDoctor).toBeUndefined();
    const group = groupOf(unknown, [forgotten]);
    expect(group).toEqual({
      emoji: "⚪",
      heading: "Chưa rõ",
      isBlock: false,
      hasLiveVaccineNote: false,
      items: [],
      askDoctor: {
        heading: "Nên hỏi bác sĩ hoặc xét nghiệm",
        items: [{ id: "measles", name: "Sởi", lines: [], recordLink: "add" }],
      },
    });
  });

  test("an assessment without a bucket or a block, or a disease without an assessment, throws", () => {
    expect(() => groupOf({}, [complete])).toThrow("measles");
    const none = { ruleSetVersion: "v1", today, assessments: [] };
    expect(() => groupAdvice(none, profile, snapshot)).toThrow("measles");
    const one = { ...none, assessments: [{ disease: "measles", ...unknown }] };
    const [measles] = snapshot.diseases;
    const two: Snapshot = { ...snapshot, diseases: [measles, { id: "hpv", name: "HPV" }] };
    expect(() => groupAdvice(one, profile, two)).toThrow("hpv");
  });

  test.each(["pregnancyDeferred", "acknowledged", "outOfAge", "infoOnly"] as const)(
    "%s shows the note about a live vaccine and is marked for it",
    (block) => {
      expect(groupOf({ block }, [live])).toMatchObject({
        hasLiveVaccineNote: true,
        items: [{ lines: [liveLine] }],
      });
      expect(groupOf({ block }, []).hasLiveVaccineNote).toBe(false);
    },
  );
});

describe("a booster", () => {
  const noDate = { number: 4, earliest: today, due: today, overdue: "2027-01-01" };
  const assumed =
    "Chưa rõ lịch sử tiêm nên tạm tính như đã tiêm đủ các mũi cơ bản — kiểm tra sổ tiêm, hoặc hỏi bác sĩ có cần tiêm từ đầu không";
  const estimated = "⚠️ dựa trên thông tin ước lượng";

  test("has no due date when the engine only knows that it is due", () => {
    const due: Result = { bucket: "due", nextDose: noDate, estimated: true };
    expect(linesOf(due, [booster])).toEqual(["Mũi nhắc lại", assumed, estimated]);
    expect(linesOf(due, [complete, booster])).toEqual([
      "Mũi nhắc lại",
      "Có mũi tiêm không nhớ ngày nên tạm tính như đã đến hạn — nhập ngày tiêm nếu biết, hoặc hỏi bác sĩ",
      estimated,
    ]);
    const dated = { ...profile, doses: profile.doses.slice(0, 3) };
    expect(linesOf(due, [complete, booster], { profile: dated })).toEqual([
      "Mũi nhắc lại",
      estimated,
    ]);
    // Any other dose that is estimated and due today has its date.
    expect(linesOf(due, [])).toEqual(["Mũi 4", "Ngày đến hạn: 25/12/2026", estimated]);
  });

  test("has its due date otherwise, also today", () => {
    expect(linesOf({ bucket: "due", nextDose: noDate }, [complete, booster])).toEqual([
      "Mũi nhắc lại",
      "Ngày đến hạn: 25/12/2026",
    ]);
    const earlier = { ...noDate, earliest: "2026-06-25" };
    expect(
      linesOf({ bucket: "due", nextDose: earlier, estimated: true }, [complete, booster]),
    ).toEqual(["Mũi nhắc lại", "Ngày đến hạn: 25/12/2026", estimated]);
  });

  test("that is far off is expected by its month", () => {
    const far = { number: 4, earliest: "2027-03-01", due: "2027-09-01", overdue: "2028-01-01" };
    expect(linesOf({ bucket: "complete", nextDose: far }, [complete, booster])).toEqual([
      "Mũi nhắc lại dự kiến 09/2027",
    ]);
  });
});

describe("a disease not yet scheduled", () => {
  const nextDose = { number: 1, earliest: "2025-08-01", due: "2027-08-01", overdue: "2027-08-08" };
  const result: Result = { block: "notYetScheduled", nextDose };

  test("before the age, and once it can be given", () => {
    const later = { ...nextDose, earliest: "2026-12-26" };
    expect(linesOf({ block: "notYetScheduled", nextDose: later }, [])).toEqual([
      "Chưa tới tuổi tiêm — dự kiến 08/2027",
    ]);
    const now = { ...nextDose, earliest: today };
    expect(linesOf({ block: "notYetScheduled", nextDose: now }, [])).toEqual([
      "Theo lịch khuyến cáo — dự kiến 08/2027, hiện đã có thể tiêm",
    ]);
  });

  test("while pregnant does not say that it may be given now", () => {
    expect(linesOf(result, [], { profile: pregnant, today: "2027-05-01" })).toEqual([
      "Theo lịch khuyến cáo — dự kiến 08/2027",
    ]);
    expect(linesOf(result, [], { profile: pregnant, today: "2027-05-02" })).toEqual([
      "Theo lịch khuyến cáo — dự kiến 08/2027, hiện đã có thể tiêm",
    ]);
  });

  test("after delivery: no date up to the due date, then the month and the note", () => {
    expect(
      linesOf(result, [postpartum, capped], { profile: pregnant, today: "2027-05-01" }),
    ).toEqual(["Sau sinh — hỏi bác sĩ"]);
    expect(linesOf(result, [postpartum], { profile: pregnant, today: "2027-05-02" })).toEqual([
      "Theo lịch khuyến cáo — dự kiến 08/2027, hiện đã có thể tiêm",
      "Sau sinh — hỏi bác sĩ",
    ]);
  });
});

describe("a pregnant profile", () => {
  const nextDose = { number: 2, earliest: "2027-08-01", due: "2027-08-01", overdue: "2027-08-08" };
  const onTrack: Reason = { code: "ON_TRACK" };

  test.each(["overdue", "due", "upcoming"] as const)(
    "asks whether a vaccine that is not listed may be used: %s",
    (bucket) => {
      const result: Result = { bucket, nextDose: next };
      expect(linesOf(result, [], { profile: pregnant })).toEqual([
        ...upcomingLines,
        askWhetherUsable,
      ]);
      expect(linesOf({ ...result, products: ["a", "b"] }, [], { profile: pregnant })).toEqual([
        ...upcomingLines,
        "Vaccine: Priorix, MVVac",
      ]);
      expect(linesOf(result, [])).toEqual(upcomingLines);
      expect(linesOf(result, [], { profile: pregnant, today: "2027-05-02" })).toEqual(
        upcomingLines,
      );
    },
  );

  test("on series: no date up to the due date, then the month and the note", () => {
    const result: Result = { bucket: "complete", nextDose };
    const reasons = [capped, onTrack, live, postpartum];
    expect(linesOf(result, reasons, { profile: pregnant, today: "2027-05-01" })).toEqual([
      "Đang theo phác đồ — mũi tiếp: sau sinh, hỏi bác sĩ",
      liveLine,
    ]);
    expect(
      linesOf(result, [onTrack, postpartum], { profile: pregnant, today: "2027-05-02" }),
    ).toEqual(["Đang theo phác đồ — mũi tiếp dự kiến 08/2027", "Sau sinh — hỏi bác sĩ"]);
  });

  test("still reads that the series may not be completed, without the day", () => {
    const mayNotComplete: Reason = {
      code: "SERIES_MAY_NOT_COMPLETE",
      params: { lastDay: "2027-08-01" },
    };
    expect(
      linesOf({ bucket: "complete", nextDose }, [mayNotComplete, onTrack, postpartum], {
        profile: pregnant,
      }),
    ).toEqual([
      "Đang theo phác đồ — mũi tiếp: sau sinh, hỏi bác sĩ",
      "Có thể không kịp đủ phác đồ — hỏi bác sĩ sớm.",
    ]);
  });

  test("overdue after the due date: the date and the note", () => {
    expect(
      linesOf({ bucket: "overdue", nextDose: next, products: ["a"] }, [postpartum], {
        profile: pregnant,
        today: "2027-05-02",
      }),
    ).toEqual([...upcomingLines, "Vaccine: Priorix", "Sau sinh — hỏi bác sĩ"]);
  });
});

describe("the time before a pregnancy", () => {
  const rule = { id: "pre", kind: "prePregnancy" as const, disease: "measles" };

  test("comes from the rule of the disease that is in effect", () => {
    expect(
      leadTimeLine([
        { ...rule, disease: "rubella", leadTime: "P1Y" },
        { ...rule, kind: "booster", leadTime: "P9M" },
        { ...rule, leadTime: "P1M", validTo: today },
        { ...rule, leadTime: "P4W", validFrom: today, validTo: "2026-12-26" },
        { ...rule, leadTime: "P2M", validFrom: "2026-12-26" },
      ]),
    ).toBe("Nên tiêm xong ít nhất 4 tuần trước khi mang thai");
  });

  test.each([
    ["P10D", "10 ngày"],
    ["P3M", "3 tháng"],
    ["P1Y", "1 năm"],
  ])("%s reads %s", (leadTime, text) => {
    expect(leadTimeLine([{ ...rule, leadTime }])).toBe(
      `Nên tiêm xong ít nhất ${text} trước khi mang thai`,
    );
  });

  test("must be known", () => {
    expect(() => leadTimeLine([])).toThrow("measles");
  });
});

test("compared schedules are named once, and not at all when there is only one name", () => {
  const explanation =
    "Mỗi loại vaccine có thể có lịch riêng. VaxBook tính theo hướng an toàn nhất: nhiều mũi nhất, khoảng cách dài nhất.";
  expect(comparedLine(undefined, "a", undefined, "a")).toBe(
    `${explanation} Đã so các lịch: lịch chung, Priorix`,
  );
  expect(comparedLine(undefined, undefined)).toBe(explanation);
});
