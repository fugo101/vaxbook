import { expect, test } from "vitest";
import { asStored, readGoldens, readRuleSet } from "../e2e/goldens";
import { toInput } from "../src/advice/input";
import type { Snapshot } from "../src/contracts/ruleset.gen";
import type { GuestDose, GuestProfile } from "../src/guest";

// What needs no engine. e2e/engine.spec.ts gives the results to the real one.

const snapshot: Snapshot = {
  version: "v1",
  diseases: [
    { id: "measles", name: "Sởi" },
    { id: "pertussis", name: "Ho gà" },
    { id: "tetanus", name: "Uốn ván" },
  ],
  series: [],
};
const engine = { snapshot, suspensions: [{ kind: "disease" as const, id: "measles" }] };
const today = "2026-12-25";

const stored: GuestProfile = {
  id: "0198c5a0-0000-7000-8000-000000000001",
  nickname: "Lan",
  is_self: true,
  birth: { precision: "month", value: "1995-05" },
  sex: "female",
  historyStatus: "notFinished",
  historyStatusAt: "2026-12-01",
  doses: [],
  declarations: [],
};
const withDoses = (...doses: GuestDose[]): GuestProfile => ({ ...stored, doses });

test("a stored profile gives the input that the engine takes, and nothing else", () => {
  const profile: GuestProfile = {
    ...stored,
    pregnancy: { status: "pregnant", dueDate: "2027-05-01", setAt: "2026-11-02" },
    doses: [
      {
        id: "a",
        diseases: ["pertussis", "tetanus"],
        date: { precision: "day", value: "2020-03-15" },
        product: "dtp-a",
        doseNumbers: { pertussis: 2, tetanus: 3 },
        place: "Trạm y tế",
        lot: "A1",
        note: "Sốt nhẹ",
      },
      {
        id: "b",
        diseases: ["measles"],
        date: { precision: "year", value: "2001" },
        freeProduct: "Sởi đơn 💉",
      },
      { id: "c", diseases: ["tetanus"], date: { precision: "unknown" } },
    ],
    declarations: [
      { disease: "measles", kind: "postponedUntil", createdAt: "2026-12-02", until: "2027-03-01" },
      { disease: "tetanus", kind: "unknown", createdAt: "2026-12-03" },
    ],
  };
  expect(toInput(profile, engine, today)).toEqual({
    leftOut: false,
    input: {
      today: "2026-12-25",
      profile: {
        birth: { precision: "month", value: "1995-05" },
        sex: "female",
        historyStatus: "notFinished",
        historyStatusAt: "2026-12-01",
        pregnancy: { status: "pregnant", dueDate: "2027-05-01", setAt: "2026-11-02" },
      },
      doses: [
        {
          id: "a",
          diseases: ["pertussis", "tetanus"],
          date: { precision: "day", value: "2020-03-15" },
          product: "dtp-a",
          doseNumbers: { pertussis: 2, tetanus: 3 },
        },
        {
          id: "b",
          diseases: ["measles"],
          date: { precision: "year", value: "2001" },
          freeProduct: "Sởi đơn 💉",
        },
        { id: "c", diseases: ["tetanus"], date: { precision: "unknown" } },
      ],
      declarations: [
        {
          disease: "measles",
          kind: "postponedUntil",
          createdAt: "2026-12-02",
          until: "2027-03-01",
        },
        { disease: "tetanus", kind: "unknown", createdAt: "2026-12-03" },
      ],
      suspensions: [{ kind: "disease", id: "measles" }],
    },
  });
});

test("every golden input comes back from its stored profile", () => {
  const goldens = readGoldens();
  expect(goldens.length).toBeGreaterThan(200);
  for (const golden of goldens) {
    const { file, ruleset } = golden;
    const { profile, filled } = asStored(golden);
    const loaded = {
      snapshot: JSON.parse(readRuleSet(ruleset)),
      suspensions: filled.suspensions,
    };
    const result = toInput(profile, loaded, filled.today);
    expect({ file, ...result }).toEqual({ file, input: filled, leftOut: false });
  }
});

test("a disease that the rule set does not have is left out of a dose, with its number", () => {
  const profile = withDoses(
    {
      id: "a",
      diseases: ["gone", "pertussis"],
      date: { precision: "day", value: "2020-03-15" },
      doseNumbers: { gone: 1, pertussis: 2 },
    },
    {
      id: "b",
      diseases: ["gone", "tetanus"],
      date: { precision: "month", value: "2021-03" },
      doseNumbers: { gone: 2 },
    },
  );
  const { input, leftOut } = toInput(profile, engine, today);
  expect(leftOut).toBe(true);
  expect(input.doses).toEqual([
    {
      id: "a",
      diseases: ["pertussis"],
      date: { precision: "day", value: "2020-03-15" },
      doseNumbers: { pertussis: 2 },
    },
    { id: "b", diseases: ["tetanus"], date: { precision: "month", value: "2021-03" } },
  ]);
});

test("a dose with no disease left is left out", () => {
  const profile = withDoses(
    { id: "a", diseases: ["gone"], date: { precision: "unknown" }, doseNumbers: { gone: 1 } },
    { id: "b", diseases: ["measles"], date: { precision: "unknown" } },
  );
  const { input, leftOut } = toInput(profile, engine, today);
  expect(leftOut).toBe(true);
  expect(input.doses).toEqual([{ id: "b", diseases: ["measles"], date: { precision: "unknown" } }]);
});

test("a record about a disease that the rule set does not have stays, and is no dose left out", () => {
  const declarations: GuestProfile["declarations"] = [
    { disease: "gone", kind: "declined", createdAt: "2026-12-02" },
  ];
  const { input, leftOut } = toInput({ ...stored, declarations }, engine, today);
  expect(leftOut).toBe(false);
  expect(input.declarations).toEqual([
    { disease: "gone", kind: "declined", createdAt: "2026-12-02" },
  ]);
});

test("half of a character in a vaccine name is replaced", () => {
  const profile = withDoses({
    id: "a",
    diseases: ["measles"],
    date: { precision: "unknown" },
    freeProduct: "Sởi \ud83d",
  });
  expect(toInput(profile, engine, today).input.doses[0]?.freeProduct).toBe("Sởi \ufffd");
});
