import { describe, expect, test } from "vitest";
import { groupAdvice, recordChoices, recordsNotInCatalog, recordText } from "../src/advice";
import type { Assessment, Reason, Snapshot } from "../src/contracts/ruleset.gen";
import type { DeclarationKind, GuestProfile } from "../src/guest";

// What a stored record about a disease changes on its item, for assessments built
// by hand (spec F05.13), and which records a disease can have (spec F04.6).

const today = "2027-02-10";
const plans: Snapshot["series"][number]["plans"] = [
  { id: "main", doses: [{ recommended: { from: "birth", offset: "P9M" } }] },
];
const measlesSeries = { id: "s", disease: "measles", stage: "childhood" as const, plans };
const snapshot: Snapshot = {
  version: "v1",
  diseases: [{ id: "measles", name: "Sởi" }],
  series: [measlesSeries],
};
const profile: GuestProfile = {
  id: "0198c5a0-0000-7000-8000-000000000001",
  nickname: "Lan",
  is_self: true,
  birth: { precision: "day", value: "1995-05-04" },
  historyStatus: "finished",
  historyStatusAt: "2026-12-26",
  doses: [],
  declarations: [],
};
const pregnancy = { status: "pregnant" as const, dueDate: "2027-05-01", setAt: "2026-11-02" };
const doses = [
  { id: "d1", diseases: ["measles"], date: { precision: "day" as const, value: "2020-03-15" } },
];

const kinds: DeclarationKind[] = [
  "confirmedNotVaccinated",
  "unknown",
  "immune",
  "doctorAdvisedAgainst",
  "postponedUntil",
  "declined",
];
const record = (kind: DeclarationKind, disease = "measles", createdAt = "2026-12-26") => ({
  disease,
  kind,
  createdAt,
  ...(kind === "postponedUntil" ? { until: "2027-03-01" } : {}),
});

type Code = Reason["code"];
interface Given {
  kind?: DeclarationKind;
  profile?: Partial<GuestProfile>;
  snapshot?: Partial<Snapshot>;
}
/** The one item of an advice about measles. */
function itemOf(place: Partial<Assessment>, codes: Code[], { kind, ...given }: Given) {
  // Those used here have no params.
  const reasons: Reason[] = JSON.parse(JSON.stringify(codes.map((code) => ({ code }))));
  const [first, ...rest] = reasons;
  const assessment: Assessment = {
    disease: "measles",
    ...place,
    ...(first ? { reasons: [first, ...rest] } : {}),
  };
  const [group] = groupAdvice(
    { ruleSetVersion: "v1", today, assessments: [assessment] },
    { ...profile, declarations: kind ? [record(kind)] : [], ...given.profile },
    { ...snapshot, ...given.snapshot },
  );
  return [...group!.items, ...(group!.askDoctor?.items ?? [])][0]!;
}
const linesOf = (place: Partial<Assessment>, codes: Code[], given: Given) =>
  itemOf(place, codes, given).lines;

const unknown = { bucket: "unknown" as const };
const complete = { bucket: "complete" as const };
const acknowledged = { block: "acknowledged" as const };
const infoOnly = { block: "infoOnly" as const };

/** The lines beside more series with these limits. */
const linesWith = (...series: object[]) =>
  linesOf(acknowledged, ["DECLARED_DECLINED"], {
    kind: "declined",
    snapshot: {
      series: [
        measlesSeries,
        ...series.map((limits, i) => ({ ...measlesSeries, id: `s${i + 2}`, ...limits })),
      ],
    },
  });

describe("a record in force", () => {
  const agePassed = "Có thể đã quá độ tuổi tiêm — hỏi bác sĩ";
  const ageLimit = "Bệnh này có giới hạn tuổi tiêm — hỏi bác sĩ sớm";
  const timing = "Trong thai kỳ — hỏi bác sĩ về thời điểm";
  const limited = {
    series: [{ ...measlesSeries, maxAgeStart: "P1Y" }],
  } satisfies Partial<Snapshot>;

  test.each([
    ["immune", "DECLARED_IMMUNE", "Đã có miễn dịch (xét nghiệm / đã mắc)"],
    ["doctorAdvisedAgainst", "DECLARED_DOCTOR_ADVISED_AGAINST", "Bác sĩ khuyên không tiêm"],
  ] as const)("%s says nothing about the age", (kind, code, text) => {
    expect(linesOf(acknowledged, ["OUT_OF_AGE", code], { kind, snapshot: limited })).toEqual([
      text,
    ]);
    expect(linesOf(acknowledged, [code], { kind, snapshot: limited })).toEqual([text]);
    expect(linesOf(acknowledged, ["IN_PREGNANCY", code], { kind })).toEqual([text, timing]);
  });

  test.each([
    ["postponedUntil", "DECLARED_POSTPONED_UNTIL", "Hoãn đến 01/03/2027"],
    ["declined", "DECLARED_DECLINED", "Tôi chọn không tiêm lúc này"],
  ] as const)(
    "%s says that the age may have passed, or that there is a limit",
    (kind, code, text) => {
      expect(linesOf(acknowledged, [code], { kind })).toEqual([text]);
      expect(linesOf(acknowledged, [code], { kind, snapshot: limited })).toEqual([text, ageLimit]);
      expect(linesOf(acknowledged, ["OUT_OF_AGE", code], { kind, snapshot: limited })).toEqual([
        text,
        agePassed,
      ]);
      expect(
        linesOf(acknowledged, ["OUT_OF_AGE", "IN_PREGNANCY", "SUSPENDED", code], { kind }),
      ).toEqual([text, agePassed, timing]);
    },
  );

  test("the limit can be on the first dose, the last one or the age at the first one", () => {
    expect(linesWith({ maxAgeStart: "P1Y" })).toContain(ageLimit);
    expect(linesWith({ maxAgeComplete: "P1Y" })).toContain(ageLimit);
    expect(linesWith({ product: "a", startAge: { min: "P9Y", max: "P15Y" } })).toContain(ageLimit);
    expect(linesWith({ product: "a", startAge: { min: "P9Y" } })).not.toContain(ageLimit);
    expect(linesWith({ disease: "rota", maxAgeStart: "P1Y" })).not.toContain(ageLimit);
  });

  test("the end of a start-age bracket is no limit when the product has one without an end", () => {
    const first = { product: "a", startAge: { min: "P2M", max: "P1Y" } };
    const second = { product: "a", startAge: { min: "P1Y", max: "P2Y" } };
    const last = { product: "a", startAge: { min: "P2Y" } };
    expect(linesWith(first, second)).toContain(ageLimit);
    expect(linesWith(first, second, last)).not.toContain(ageLimit);
    // One of today: neither one that has ended nor one still to come, but their edges count.
    expect(linesWith(first, { ...last, validTo: today })).toContain(ageLimit);
    expect(linesWith(first, { ...last, validFrom: "2027-02-11" })).toContain(ageLimit);
    expect(linesWith(first, { ...last, validFrom: today, validTo: "2027-02-11" })).not.toContain(
      ageLimit,
    );
    // Of the same product and disease.
    expect(linesWith(first, { ...last, product: "b" })).toContain(ageLimit);
    expect(linesWith(first, { ...last, disease: "rota" })).toContain(ageLimit);
    // The other two limits stay.
    expect(linesWith(first, { ...last, maxAgeComplete: "P5Y" })).toContain(ageLimit);
  });

  test.each([
    ["postponedUntil", "DECLARED_POSTPONED_UNTIL", "Hoãn đến 01/03/2027"],
    ["declined", "DECLARED_DECLINED", "Tôi chọn không tiêm lúc này"],
  ] as const)("%s says nothing about a limit once every dose is given", (kind, code, text) => {
    expect(linesOf(acknowledged, ["COMPLETE", code], { kind, snapshot: limited })).toEqual([text]);
  });

  test("a planned pregnancy shows with the two that the user chose", () => {
    const rule = { id: "p", kind: "prePregnancy" as const, disease: "measles", leadTime: "P3M" };
    const lines = (kind: DeclarationKind, code: Code) =>
      linesOf(acknowledged, ["PRE_PREGNANCY", code], { kind, snapshot: { rules: [rule] } });
    const before = "Nên tiêm xong ít nhất 3 tháng trước khi mang thai";
    expect(lines("postponedUntil", "DECLARED_POSTPONED_UNTIL")).toEqual([
      "Hoãn đến 01/03/2027",
      before,
    ]);
    expect(lines("declined", "DECLARED_DECLINED")).toEqual(["Tôi chọn không tiêm lúc này", before]);
    expect(lines("immune", "DECLARED_IMMUNE")).not.toContain(before);
    expect(lines("doctorAdvisedAgainst", "DECLARED_DOCTOR_ADVISED_AGAINST")).not.toContain(before);
  });
});

describe("a record that is not in force", () => {
  test("a suspended item shows the suspension only", () => {
    for (const kind of kinds) {
      expect(
        linesOf(unknown, ["DECLARED_UNKNOWN", "SUSPENDED"], { kind, profile: { pregnancy } }),
      ).toEqual(["Tạm ngưng tính lịch — tham khảo bác sĩ"]);
    }
  });

  test.each([
    ["confirmedNotVaccinated", "Chưa tiêm mũi nào"],
    ["unknown", "Không nhớ đã tiêm hay chưa"],
    ["immune", "Đã có miễn dịch (xét nghiệm / đã mắc)"],
    ["doctorAdvisedAgainst", "Bác sĩ khuyên không tiêm"],
    ["postponedUntil", "Hoãn đến 01/03/2027"],
    ["declined", "Tôi chọn không tiêm lúc này"],
  ] as const)("%s is not used for a disease without a schedule", (kind, name) => {
    const line = `Ghi nhận “${name}” không được dùng cho bệnh này.`;
    // Also when it is suspended, and when the engine names the record.
    expect(linesOf(infoOnly, ["SUSPENDED", "DECLARED_DECLINED", "INFO_ONLY"], { kind })).toEqual([
      line,
    ]);
    expect(linesOf(infoOnly, ["INFO_ONLY"], { kind, profile: { doses } })).toEqual([line]);
  });

  test("immune is not used when the engine ignores it", () => {
    const line = "Ghi nhận “Đã có miễn dịch (xét nghiệm / đã mắc)” không được dùng cho bệnh này.";
    expect(linesOf(complete, ["COMPLETE"], { kind: "immune" })).toEqual([line]);
    expect(linesOf({ block: "inPregnancy" }, ["IN_PREGNANCY"], { kind: "immune" })).toEqual([line]);
  });

  test("a postponement has ended when the engine no longer uses it, whatever its date", () => {
    // The date is after `today` here, so only the block can say it.
    const line =
      "Ghi nhận “Hoãn đến 01/03/2027” đã hết hạn. Gợi ý cho bệnh này tính như khi chưa ghi nhận gì.";
    expect(linesOf(complete, ["COMPLETE"], { kind: "postponedUntil" })).toEqual([line]);
    expect(linesOf(unknown, ["FORGOT_CHILDHOOD"], { kind: "postponedUntil" })).toEqual([line]);
  });
});

describe("a record about the history", () => {
  const forgotten = "Đã ghi ngày 26/12/2026: không nhớ đã tiêm hay chưa.";
  const none = "Đã ghi ngày 26/12/2026: chưa tiêm mũi nào.";
  const dosesCount = "Bệnh này đã có mũi tiêm, nên gợi ý tính theo các mũi đã nhập.";

  test("unknown gives the sentence of level 5, with another one during a pregnancy", () => {
    const usual =
      "Chưa rõ đã tiêm hay chưa — bác sĩ có thể chỉ định xét nghiệm kháng thể hoặc tiêm bù";
    const kind = "unknown";
    expect(linesOf(unknown, ["DECLARED_UNKNOWN"], { kind })).toEqual([usual]);
    expect(linesOf(unknown, ["DECLARED_UNKNOWN"], { kind, profile: { pregnancy } })).toEqual([
      "Chưa rõ đã tiêm hay chưa — đang mang thai, hãy hỏi bác sĩ trước khi tiêm",
    ]);
    const delivered = { pregnancy: { ...pregnancy, dueDate: "2027-02-09" } };
    expect(linesOf(unknown, ["DECLARED_UNKNOWN"], { kind, profile: delivered })).toEqual([usual]);
  });

  test("says what was recorded and when, otherwise", () => {
    expect(linesOf(unknown, ["NO_BIRTH_DATE"], { kind: "unknown" }).at(-1)).toBe(forgotten);
    expect(linesOf({ block: "outOfAge" }, ["OUT_OF_AGE"], { kind: "unknown" })).toEqual([
      forgotten,
    ]);
    // The code is of a result that another state has replaced.
    expect(
      linesOf({ block: "inPregnancy" }, ["DECLARED_UNKNOWN", "IN_PREGNANCY"], { kind: "unknown" }),
    ).toEqual([forgotten]);
    expect(
      linesOf({ block: "pregnancyDeferred" }, ["PREGNANCY_DEFERRED"], {
        kind: "confirmedNotVaccinated",
      }),
    ).toEqual([none]);
  });

  test("the doses count, and the record may hide a missing one", () => {
    const notFinished = { doses, historyStatus: "notFinished" as const };
    for (const [kind, line] of [
      ["unknown", forgotten],
      ["confirmedNotVaccinated", none],
    ] as const) {
      expect(linesOf(complete, ["COMPLETE"], { kind, profile: { doses } })).toEqual([
        line,
        dosesCount,
      ]);
      expect(linesOf(complete, ["COMPLETE"], { kind, profile: notFinished })).toEqual([
        line,
        dosesCount,
        "Nếu còn mũi chưa nhập, hãy xoá ghi nhận này.",
      ]);
    }
    const combined = [{ ...doses[0]!, diseases: ["hib", "measles"] }];
    expect(
      linesOf(complete, ["COMPLETE"], { kind: "unknown", profile: { doses: combined } }),
    ).toEqual([forgotten, dosesCount]);
    expect(
      linesOf(complete, ["COMPLETE"], {
        kind: "unknown",
        profile: { historyStatus: "notFinished" },
      }),
    ).toEqual([forgotten]);
  });
});

test("a record stands before the note that the advice is estimated", () => {
  expect(
    linesOf({ ...unknown, estimated: true }, ["DECLARED_UNKNOWN"], { kind: "declined" }),
  ).toEqual([
    "Chưa rõ đã tiêm hay chưa — bác sĩ có thể chỉ định xét nghiệm kháng thể hoặc tiêm bù",
    "Ghi nhận “Tôi chọn không tiêm lúc này” không được dùng cho bệnh này.",
    "⚠️ dựa trên thông tin ước lượng",
  ]);
});

const withScheduling = (value: "infoOnly" | "pregnancyInfoOnly") =>
  ({ diseases: [{ id: "measles", name: "Sởi", scheduling: value }] }) satisfies Partial<Snapshot>;
const linkOf = (place: Partial<Assessment>, given: Given) => itemOf(place, [], given).recordLink;

test("an item has a link for a record that it can have or has", () => {
  expect(linkOf(unknown, {})).toBe("add");
  expect(linkOf(complete, { profile: { doses } })).toBe("add");
  expect(linkOf(acknowledged, { kind: "immune" })).toBe("change");
  expect(linkOf(infoOnly, { kind: "immune", snapshot: withScheduling("infoOnly") })).toBe("change");
  for (const value of ["infoOnly", "pregnancyInfoOnly"] as const) {
    expect(itemOf(infoOnly, [], { snapshot: withScheduling(value) })).toEqual({
      id: "measles",
      name: "Sởi",
      lines: [],
    });
  }
});

const choicesOf = (given: Partial<Snapshot> = {}, profileDoses: GuestProfile["doses"] = []) =>
  recordChoices("measles", { doses: profileDoses }, { ...snapshot, ...given });

describe("the choices of a disease", () => {
  const booster = { id: "b", kind: "booster" as const, disease: "measles" };

  test("are all six, in the order of the form", () => {
    expect(choicesOf()).toEqual({ name: "Sởi", offered: kinds, missing: [] });
  });

  test("are none for a disease without a schedule, or that the rule set lacks", () => {
    for (const scheduling of ["infoOnly", "pregnancyInfoOnly"] as const) {
      const diseases: Snapshot["diseases"] = [{ id: "measles", name: "Sởi", scheduling }];
      expect(choicesOf({ diseases, rules: [booster] }, doses)).toEqual({
        name: "Sởi",
        offered: [],
        missing: ["infoOnly"],
      });
    }
    expect(choicesOf({ diseases: [{ id: "rota", name: "Rota" }] }, doses)).toEqual({
      offered: [],
      missing: ["notInCatalog"],
    });
  });

  test("lack immune with a booster rule of the disease, also one that has ended or not started", () => {
    for (const window of [{}, { validTo: "2020-01-01" }, { validFrom: "2099-01-01" }]) {
      expect(choicesOf({ rules: [{ ...booster, ...window }] })).toEqual({
        name: "Sởi",
        offered: [
          "confirmedNotVaccinated",
          "unknown",
          "doctorAdvisedAgainst",
          "postponedUntil",
          "declined",
        ],
        missing: ["boosterRule"],
      });
    }
    const others = [
      { ...booster, disease: "rota" },
      { ...booster, kind: "sameProduct" as const },
    ];
    expect(choicesOf({ rules: others }).offered).toEqual(kinds);
  });

  test("lack the two about the history with a dose of the disease", () => {
    expect(choicesOf({}, doses)).toEqual({
      name: "Sởi",
      offered: ["immune", "doctorAdvisedAgainst", "postponedUntil", "declined"],
      missing: ["doseRecord"],
    });
    expect(choicesOf({ rules: [booster] }, doses)).toEqual({
      name: "Sởi",
      offered: ["doctorAdvisedAgainst", "postponedUntil", "declined"],
      missing: ["boosterRule", "doseRecord"],
    });
    expect(choicesOf({}, [{ ...doses[0]!, diseases: ["rota"] }]).offered).toEqual(kinds);
    // Also with one of a combined vaccine, and one without a date.
    for (const dose of [
      { ...doses[0]!, diseases: ["hib", "measles"] },
      { ...doses[0]!, date: { precision: "unknown" as const } },
    ]) {
      expect(choicesOf({}, [dose]).missing).toEqual(["doseRecord"]);
    }
  });
});

test("a postponement without its date still has a text", () => {
  expect(recordText({ kind: "postponedUntil" })).toBe("Hoãn đến một ngày");
});

const listed = (...declarations: GuestProfile["declarations"]) =>
  recordsNotInCatalog({ declarations }, snapshot);

describe("records of diseases that the rule set lacks", () => {
  test("have one link each, numbered when there are several", () => {
    expect(listed(record("immune"))).toEqual([]);
    expect(listed(record("doctorAdvisedAgainst", "gone"), record("immune"))).toEqual([
      { disease: "gone", text: "Xem ghi nhận “Bác sĩ khuyên không tiêm”, ghi ngày 26/12/2026" },
    ]);
    // The same kind and day twice: the number keeps the links apart.
    expect(
      listed(
        record("postponedUntil", "gone"),
        record("immune"),
        record("postponedUntil", "lost"),
        record("unknown", "past", "2025-01-02"),
      ),
    ).toEqual([
      { disease: "gone", text: "Xem ghi nhận 1: “Hoãn đến 01/03/2027”, ghi ngày 26/12/2026" },
      { disease: "lost", text: "Xem ghi nhận 2: “Hoãn đến 01/03/2027”, ghi ngày 26/12/2026" },
      {
        disease: "past",
        text: "Xem ghi nhận 3: “Không nhớ đã tiêm hay chưa”, ghi ngày 02/01/2025",
      },
    ]);
  });
});
