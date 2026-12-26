import { describe, expect, test } from "vitest";
import { asStored, readGoldens, readRuleSet } from "../e2e/goldens";
import { groupAdvice, newWarnings, nothingLeftToEnter } from "../src/advice";
import type { Assessment, Output, Reason, Snapshot } from "../src/contracts/ruleset.gen";
import type { EngineInput } from "../src/engine/engine";
import type { GuestDose, GuestProfile } from "../src/guest";

// What a save tells and whether it ends "Chưa nhập xong" (spec F03.6, F04.4), for
// answers of the engine built by hand or taken from its goldens.

const today = "2026-12-25";
const snapshot: Snapshot = {
  version: "v1",
  diseases: [
    { id: "pertussis", name: "Ho gà" },
    { id: "measles", name: "Sởi" },
    { id: "tetanus", name: "Uốn ván" },
  ],
  series: [],
};
const given = (id: string, value: string, ...diseases: [string, ...string[]]): GuestDose => ({
  id,
  diseases,
  date: { precision: "day", value },
});
const profile: GuestProfile = {
  id: "0198c5a0-0000-7000-8000-000000000001",
  nickname: "Bé Na",
  is_self: false,
  birth: { precision: "day", value: "2025-06-01" },
  historyStatus: "notFinished",
  historyStatusAt: "2026-12-20",
  doses: [],
  declarations: [],
};

type Result = Omit<Assessment, "disease">;
type Results = { [disease: string]: Result | undefined };
const complete: Result = { bucket: "complete" };
const unclear = (...reasons: [Reason, ...Reason[]]) => ({ bucket: "unknown" as const, reasons });
const doseReason = (
  code: "DOSE_INVALID" | "DOSE_POSSIBLY_INVALID" | "DOSE_AFTER_MAX_AGE",
  dose: string,
): Reason => ({ code, params: { checks: ["minAge"], dose, number: 1 } });
const numbering: Reason = { code: "NUMBERING_CONFLICT", params: { dose: "a", number: 1 } };
const undated: Reason = { code: "PREVIOUS_DOSE_DATE_UNKNOWN", params: { dose: "a" } };

/** An engine that gives these results, and every other disease as completed. */
function engineOf(
  resultsOf: (input: EngineInput) => Results,
  pendingOf: (input: EngineInput) => string | undefined = () => undefined,
) {
  const calls: EngineInput[] = [];
  return {
    calls,
    snapshot,
    suspensions: [{ kind: "disease" as const, id: "tetanus" }],
    evaluate(input: EngineInput): Output {
      calls.push(input);
      const results = resultsOf(input);
      const pending = pendingOf(input);
      return {
        ruleSetVersion: "v1",
        today,
        assessments: snapshot.diseases.map(({ id }) => ({
          disease: id,
          ...(results[id] ?? complete),
        })),
        ...(pending ? { historyIncompletePending: [pending] } : {}),
      };
    },
  };
}

/** What saving the dose "early" tells, when the engine finds it too early. */
function told(before: GuestDose[], after: GuestDose[]) {
  const engine = engineOf(({ doses }) =>
    Object.fromEntries(
      snapshot.diseases.flatMap(({ id }) => {
        const isEarly = doses.some((dose) => dose.id === "early" && dose.diseases.includes(id));
        return isEarly ? [[id, unclear(doseReason("DOSE_INVALID", "early"))]] : [];
      }),
    ),
  );
  return newWarnings(
    engine,
    { ...profile, doses: before },
    { ...profile, doses: after },
    "early",
    today,
  );
}

describe("the new warnings of a save", () => {
  const early = given("early", "2025-06-10", "pertussis");

  test("the disease, then the line of the page", () => {
    expect(told([], [early])).toEqual([
      "Ho gà — Mũi tiêm ngày 10/06/2025: có thể sớm hơn khuyến cáo — hỏi bác sĩ có cần tiêm lại không",
    ]);
  });

  test("the same line of several diseases once, in the order of the rule set", () => {
    const both = given("early", "2025-06-10", "tetanus", "pertussis");
    expect(told([], [both])).toEqual([
      "Ho gà, Uốn ván — Mũi tiêm ngày 10/06/2025: có thể sớm hơn khuyến cáo — hỏi bác sĩ có cần tiêm lại không",
    ]);
  });

  test("nothing again after an edit of the note, the new date after another wrong one", () => {
    expect(told([early], [{ ...early, note: "Sốt nhẹ" }])).toEqual([]);
    expect(told([early], [given("early", "2025-06-12", "pertussis")])).toEqual([
      "Ho gà — Mũi tiêm ngày 12/06/2025: có thể sớm hơn khuyến cáo — hỏi bác sĩ có cần tiêm lại không",
    ]);
  });

  test("a line that another disease had already", () => {
    const stored = given("stored", "2025-06-10", "pertussis");
    const engine = engineOf(({ doses }) =>
      Object.fromEntries(
        doses.map(({ id, diseases }) => [diseases[0], unclear(doseReason("DOSE_INVALID", id))]),
      ),
    );
    const saved = given("saved", "2025-06-10", "measles");
    expect(
      newWarnings(
        engine,
        { ...profile, doses: [stored] },
        { ...profile, doses: [stored, saved] },
        "saved",
        today,
      ),
    ).toEqual([
      "Sởi — Mũi tiêm ngày 10/06/2025: có thể sớm hơn khuyến cáo — hỏi bác sĩ có cần tiêm lại không",
    ]);
  });

  test("a line about another dose than the saved one", () => {
    const later = given("later", "2025-08-10", "pertussis");
    const saved = given("saved", "2025-08-01", "pertussis");
    const engine = engineOf(({ doses }) =>
      doses.length > 1 ? { pertussis: unclear(doseReason("DOSE_INVALID", "later")) } : {},
    );
    expect(
      newWarnings(
        engine,
        { ...profile, doses: [later] },
        { ...profile, doses: [later, saved] },
        "saved",
        today,
      ),
    ).toEqual([
      "Ho gà — Mũi tiêm ngày 10/08/2025: có thể sớm hơn khuyến cáo — hỏi bác sĩ có cần tiêm lại không",
    ]);
  });

  test("a line in the group of what to ask a doctor", () => {
    const forgot: Reason = { code: "FORGOT_CHILDHOOD" };
    const engine = engineOf(({ doses }) => ({
      pertussis: doses.length > 0 ? unclear(numbering, forgot) : unclear(forgot),
    }));
    const after = { ...profile, doses: [given("a", "2025-08-01", "pertussis")] };
    expect(newWarnings(engine, profile, after, "a", today)).toEqual([
      "Ho gà — Số thứ tự mũi bị trùng hoặc không khớp với ngày tiêm — kiểm tra lại số thứ tự và ngày tiêm",
    ]);
  });

  test("only of the diseases of the saved dose, before the edit or after it", () => {
    const engine = engineOf(({ doses }) =>
      doses.some(({ diseases }) => diseases.includes("measles"))
        ? { pertussis: unclear(numbering), measles: unclear(numbering), tetanus: complete }
        : {},
    );
    const warningsOf = (before: GuestDose[], after: GuestDose[]) =>
      newWarnings(engine, { ...profile, doses: before }, { ...profile, doses: after }, "a", today);
    const line =
      "Số thứ tự mũi bị trùng hoặc không khớp với ngày tiêm — kiểm tra lại số thứ tự và ngày tiêm";
    const measles = given("a", "2026-03-15", "measles");
    expect(warningsOf([], [measles])).toEqual([`Sởi — ${line}`]);
    expect(warningsOf([given("a", "2026-03-15", "pertussis")], [measles])).toEqual([
      `Ho gà, Sởi — ${line}`,
    ]);
  });
});

/** The marked lines of an item, when measles has this result. Each is one of its lines. */
const warningsOf = (result: Result, doses = [given("a", "2025-06-10", "measles")]) =>
  groupAdvice(
    {
      ruleSetVersion: "v1",
      today,
      assessments: snapshot.diseases.map(({ id }) => ({
        disease: id,
        ...(id === "measles" ? result : complete),
      })),
    },
    { ...profile, doses },
    snapshot,
  )
    .flatMap(({ items, askDoctor }) => [...items, ...(askDoctor?.items ?? [])])
    .flatMap(({ id, lines, warnings = [] }) => {
      for (const warning of warnings) expect(lines).toContain(warning);
      return warnings.map((warning) => `${id}: ${warning}`);
    });

describe("the marked lines of an item", () => {
  test("are those of the four reasons, each once", () => {
    const result = unclear(
      numbering,
      { code: "CHECK_PRODUCT_NAME" },
      doseReason("DOSE_INVALID", "a"),
      undated,
      doseReason("DOSE_POSSIBLY_INVALID", "a"),
      { code: "MIXED_PRODUCTS" },
      doseReason("DOSE_AFTER_MAX_AGE", "a"),
      numbering,
    );
    expect(warningsOf(result)).toEqual([
      "measles: Số thứ tự mũi bị trùng hoặc không khớp với ngày tiêm — kiểm tra lại số thứ tự và ngày tiêm",
      "measles: Mũi tiêm ngày 10/06/2025: có thể sớm hơn khuyến cáo — hỏi bác sĩ có cần tiêm lại không",
      "measles: Mũi tiêm ngày 10/06/2025: chưa chắc đúng độ tuổi hoặc khoảng cách khuyến cáo — kiểm tra ngày của các mũi và ngày sinh, hoặc hỏi bác sĩ",
      "measles: Mũi tiêm ngày 10/06/2025: tiêm sau độ tuổi khuyến cáo — hỏi bác sĩ",
    ]);
  });

  test("are none where the page does not show them", () => {
    const wrong = doseReason("DOSE_INVALID", "a");
    expect(warningsOf(unclear(wrong, { code: "SUSPENDED" }))).toEqual([]);
    for (const block of ["acknowledged", "outOfAge", "inPregnancy", "infoOnly"] as const) {
      expect(warningsOf({ block, reasons: [wrong, numbering] })).toEqual([]);
    }
  });
});

const stored: GuestProfile = { ...profile, doses: [given("a", "2026-03-15", "measles")] };
const allComplete = () => engineOf(() => ({}));
const isStripped = ({ profile: { pregnancy }, suspensions }: EngineInput) =>
  !pregnancy && suspensions.length === 0;

/** Whether nothing is left when one disease has this result in every call. */
const leftWith = (result: Result, disease = "measles") =>
  nothingLeftToEnter(
    engineOf(() => ({ [disease]: result })),
    stored,
    today,
  );
/** Whether nothing is left when a result differs with the status. */
const leftWhen = (now: Result, afterwards: Result) =>
  nothingLeftToEnter(
    engineOf(({ profile: { historyStatus } }) => ({
      tetanus: historyStatus === "finished" ? afterwards : now,
    })),
    stored,
    today,
  );

describe("nothing is left to enter", () => {
  test("with a birth date, in Chưa nhập xong", () => {
    for (const birth of [
      stored.birth,
      { precision: "month", value: "2025-06" },
      { precision: "year", value: "2025" },
    ] as const) {
      expect(nothingLeftToEnter(allComplete(), { ...stored, birth }, today)).toBe(true);
    }
    const noBirth: GuestProfile = { ...stored, birth: { precision: "none" } };
    expect(nothingLeftToEnter(allComplete(), noBirth, today)).toBe(false);
    for (const historyStatus of ["finished", "forgotChildhood"] as const) {
      expect(nothingLeftToEnter(allComplete(), { ...stored, historyStatus }, today)).toBe(false);
    }
  });

  test("not while a disease is pending, as stored or without what can hide it", () => {
    const asStoredOnly = engineOf(
      () => ({}),
      (input) => (isStripped(input) ? undefined : "pertussis"),
    );
    expect(nothingLeftToEnter(asStoredOnly, stored, today)).toBe(false);
    const strippedOnly = engineOf(
      () => ({}),
      (input) => (isStripped(input) ? "pertussis" : undefined),
    );
    expect(nothingLeftToEnter(strippedOnly, stored, today)).toBe(false);
  });

  test("asks the engine without the suspensions, the pregnancy and the records that can hide a dose", () => {
    const engine = allComplete();
    const createdAt = "2026-12-21";
    nothingLeftToEnter(
      engine,
      {
        ...stored,
        pregnancy: { status: "planning", setAt: "2026-12-01" },
        declarations: [
          { disease: "measles", kind: "unknown", createdAt },
          { disease: "pertussis", kind: "confirmedNotVaccinated", createdAt },
          { disease: "tetanus", kind: "postponedUntil", until: "2027-01-15", createdAt },
        ],
      },
      today,
    );
    const [asIs, ...stripped] = engine.calls;
    expect(asIs?.suspensions).toEqual([{ kind: "disease", id: "tetanus" }]);
    expect(asIs?.declarations).toHaveLength(3);
    const statuses = stripped.map((input) => [
      input.profile.historyStatus,
      input.profile.pregnancy?.status,
    ]);
    expect(statuses).toEqual([
      ["notFinished", undefined],
      ["finished", undefined],
      // One that can be recorded later.
      ["notFinished", "pregnant"],
      ["finished", "pregnant"],
    ]);
    for (const input of stripped) {
      expect(input.suspensions).toEqual([]);
      expect(input.declarations).toEqual([
        { disease: "pertussis", kind: "confirmedNotVaccinated", createdAt: "2026-12-21" },
      ]);
    }
  });

  test("not when a dose of a disease is likely to be corrected", () => {
    expect(leftWith(unclear(numbering))).toBe(false);
    expect(leftWith(unclear(undated, numbering))).toBe(false);
    expect(leftWith(unclear({ code: "SWITCHED_PRODUCT" }))).toBe(false);
    expect(leftWith(unclear(undated))).toBe(true);
    // Nothing is entered for this one, so there is nothing to correct.
    expect(leftWith(unclear({ code: "NO_SERIES_IN_EFFECT" }), "pertussis")).toBe(true);
    const implied: Reason = { code: "IMPLIED_EARLIER_DOSES", params: { numbers: [1, 2] } };
    expect(leftWith({ ...complete, reasons: [implied] })).toBe(false);
    expect(leftWith(unclear(undated, implied))).toBe(false);
  });

  test("not when Tôi đã nhập xong would change a bucket, a block or a next dose", () => {
    const next = {
      number: 4,
      earliest: "2026-12-25",
      due: "2026-12-25",
      overdue: "2027-01-01",
    };
    const due: Result = { bucket: "due", nextDose: next };
    expect(leftWhen(due, due)).toBe(true);
    expect(leftWhen(due, { bucket: "overdue", nextDose: next })).toBe(false);
    expect(leftWhen(due, { bucket: "due", nextDose: { ...next, number: 1 } })).toBe(false);
    expect(leftWhen(complete, { block: "outOfAge" })).toBe(false);
    expect(leftWhen({ block: "notYetScheduled" }, { block: "outOfAge" })).toBe(false);
  });

  test("not when it would change a result in a pregnancy that is recorded later", () => {
    // Without the live vaccines another schedule can count, one that is overdue.
    const engine = engineOf(({ profile: { historyStatus, pregnancy } }) => ({
      tetanus: pregnancy && historyStatus === "finished" ? { bucket: "overdue" } : complete,
    }));
    expect(nothingLeftToEnter(engine, stored, today)).toBe(false);
    expect(nothingLeftToEnter(engine, { ...stored, sex: "female" }, today)).toBe(false);
    expect(nothingLeftToEnter(engine, { ...stored, sex: "male" }, today)).toBe(true);
  });

  test("not while a dose names a disease that the rule set does not have", () => {
    const doses = [given("a", "2026-03-15", "measles", "gone")];
    expect(nothingLeftToEnter(allComplete(), { ...stored, doses }, today)).toBe(false);
  });
});

test("the wrong entries of the engine's goldens hold the exit back, a dose without a date does not", () => {
  const goldens = new Map(readGoldens().map((golden) => [golden.file, golden]));
  const judged = (name: string) => {
    const golden = goldens.get(`${name}.json`);
    if (!golden) throw new Error(`no golden ${name}`);
    const { profile: entered, filled } = asStored(golden);
    const output: Output = JSON.parse(JSON.stringify(golden.output));
    const engine = {
      snapshot: JSON.parse(readRuleSet(golden.ruleset)),
      suspensions: filled.suspensions,
      evaluate: () => output,
    };
    const unfinished: GuestProfile = { ...entered, historyStatus: "notFinished" };
    return nothingLeftToEnter(engine, unfinished, filled.today);
  };
  for (const name of [
    "numbering-duplicate",
    "numbering-contradicts-time-order",
    "record-dose-before-birth",
    "f13-overlapping-estimated-dates",
    "f13-dose-before-min-interval",
    "implied-earlier-doses",
    "f13-not-entered-pertussis-one-of-three",
  ]) {
    expect({ name, left: judged(name) }).toEqual({ name, left: false });
  }
  for (const name of ["complete", "booster-treat-as-due-level-4"]) {
    expect({ name, left: judged(name) }).toEqual({ name, left: true });
  }
});
