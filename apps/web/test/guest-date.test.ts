import { afterEach, describe, expect, test, vi } from "vitest";
import {
  type BirthDate,
  certainlyUnder10,
  checkBirthDate,
  checkDoseDate,
  checkDueDate,
  checkPostponedUntil,
} from "../src/guest/date";

type Precision = Parameters<typeof checkBirthDate>[0];

const today = "2026-12-24";
const check = (precision: Precision, day: string, month: string, year: string) =>
  checkBirthDate(precision, { day, month, year }, today);

const value = (precision: Precision, text: string) => ({ birth: { precision, value: text } });
const incomplete = { error: "INCOMPLETE" };
const invalid = { error: "INVALID_DATE" };
const outOfRange = { error: "OUT_OF_RANGE" };
const future = { error: "DATE_IN_FUTURE" };

afterEach(() => {
  vi.useRealTimers();
});

describe("a birth date from the typed parts", () => {
  test.each([
    ["pads day and month", check("day", "5", "3", "2020"), value("day", "2020-03-05")],
    ["ignores spaces", check("day", " 05 ", "03 ", " 2020"), value("day", "2020-03-05")],
    ["uses month and year only", check("month", "99", "3", "2020"), value("month", "2020-03")],
    ["uses the year only", check("year", "x", "99", "2020"), value("year", "2020")],
    [
      "sends no value when not entered",
      check("none", "31", "2", "x"),
      { birth: { precision: "none" } },
    ],
  ])("%s", (_, got, want) => {
    expect(got).toStrictEqual(want);
  });

  test.each([
    ["an empty date", check("day", "", "", ""), incomplete],
    ["spaces only", check("year", "", "", "  "), incomplete],
    ["a date without its day", check("day", "", "3", "2020"), incomplete],
    ["a date without its month", check("month", "", "", "2020"), incomplete],
    ["a date without its year", check("day", "5", "3", ""), incomplete],
    ["31 February", check("day", "31", "02", "2020"), invalid],
    ["31 April", check("day", "31", "4", "2020"), invalid],
    ["29 February of a common year", check("day", "29", "2", "2023"), invalid],
    ["29 February 1900", check("day", "29", "2", "1900"), invalid],
    ["day 0", check("day", "0", "3", "2020"), invalid],
    ["month 0", check("month", "", "0", "2020"), invalid],
    ["month 13", check("day", "1", "13", "2020"), invalid],
    ["year 0", check("year", "", "", "0000"), invalid],
    ["a letter", check("day", "1a", "3", "2020"), invalid],
    ["a sign", check("day", "1", "-1", "2020"), invalid],
    ["a point", check("year", "", "", "20.0"), invalid],
    ["a day of three digits", check("day", "005", "3", "2020"), invalid],
    ["a year of five digits", check("year", "", "", "20200"), invalid],
    ["a year with a month in it", check("year", "", "", "2020-03"), invalid],
    ["1899", check("day", "31", "12", "1899"), outOfRange],
    ["a year of two digits", check("year", "", "", "24"), outOfRange],
    ["2200", check("year", "", "", "2200"), outOfRange],
    ["31 February 1899", check("day", "31", "2", "1899"), invalid],
    ["tomorrow", check("day", "25", "12", "2026"), future],
    ["next month", check("month", "", "1", "2027"), future],
    ["next year", check("year", "", "", "2027"), future],
    ["the last year the engine takes", check("year", "", "", "2199"), future],
  ])("refuses %s", (_, got, want) => {
    expect(got).toStrictEqual(want);
  });

  test.each([
    ["1 January 1900", check("day", "1", "1", "1900"), value("day", "1900-01-01")],
    ["29 February 2000", check("day", "29", "2", "2000"), value("day", "2000-02-29")],
    ["29 February 2024", check("day", "29", "2", "2024"), value("day", "2024-02-29")],
    ["today", check("day", "24", "12", "2026"), value("day", "2026-12-24")],
    ["the current month", check("month", "", "12", "2026"), value("month", "2026-12")],
    ["the current year", check("year", "", "", "2026"), value("year", "2026")],
  ])("accepts %s", (_, got, want) => {
    expect(got).toStrictEqual(want);
  });

  test("takes today in Vietnam by default", () => {
    vi.useFakeTimers({ now: new Date("2026-02-28T18:00:00Z") });
    const march = { day: "1", month: "3", year: "2026" };
    expect(checkBirthDate("day", march)).toStrictEqual(value("day", "2026-03-01"));
    expect(checkBirthDate("day", { ...march, day: "2" })).toStrictEqual(future);
  });
});

type DosePrecision = Parameters<typeof checkDoseDate>[0];

/** A dose date as typed: `2020-05-03`, `2020-05` or `2020`. */
function checkDose(precision: DosePrecision, typedValue: string, birth: BirthDate) {
  const [year = "", month = "", day = ""] = typedValue.split("-");
  return checkDoseDate(precision, { year, month, day }, birth, today);
}

const bornOn: BirthDate = { precision: "day", value: "2020-05-03" };
const bornIn: BirthDate = { precision: "month", value: "2020-05" };
const bornInYear: BirthDate = { precision: "year", value: "2020" };
const notEntered: BirthDate = { precision: "none" };

describe("a dose date from the typed parts", () => {
  // Refused only when all of the dose's period is before all of the birth's.
  test.each([
    [bornOn, "day", "2020-05-02", true],
    [bornOn, "day", "2020-05-03", false],
    [bornOn, "month", "2020-04", true],
    [bornOn, "month", "2020-05", false],
    [bornOn, "year", "2019", true],
    [bornOn, "year", "2020", false],
    [bornIn, "day", "2020-04-30", true],
    [bornIn, "day", "2020-05-01", false],
    [bornIn, "month", "2020-04", true],
    [bornIn, "month", "2020-05", false],
    [bornIn, "year", "2019", true],
    [bornIn, "year", "2020", false],
    [bornInYear, "day", "2019-12-31", true],
    [bornInYear, "day", "2020-01-01", false],
    [bornInYear, "month", "2019-12", true],
    [bornInYear, "month", "2020-01", false],
    [bornInYear, "year", "2019", true],
    [bornInYear, "year", "2020", false],
    [notEntered, "day", "1900-01-01", false],
  ] as const)("born %o, a %s of %s is before birth: %s", (birth, precision, typedValue, before) => {
    expect(checkDose(precision, typedValue, birth)).toStrictEqual(
      before ? { error: "DATE_BEFORE_BIRTH" } : { date: { precision, value: typedValue } },
    );
  });

  test("pads day and month", () => {
    expect(checkDose("day", "2021-3-5", bornOn)).toStrictEqual({
      date: { precision: "day", value: "2021-03-05" },
    });
  });

  test("has no value when the date is not remembered", () => {
    expect(checkDose("unknown", "1800-99-99", bornOn)).toStrictEqual({
      date: { precision: "unknown" },
    });
  });

  test.each([
    ["an empty date", "day", "", "INCOMPLETE"],
    ["a month without its year", "month", "-3", "INCOMPLETE"],
    ["31 February", "day", "2021-02-31", "INVALID_DATE"],
    ["31 February before birth", "day", "2019-02-31", "INVALID_DATE"],
    ["1899", "year", "1899", "OUT_OF_RANGE"],
    ["2200", "year", "2200", "OUT_OF_RANGE"],
    ["tomorrow", "day", "2026-12-25", "DATE_IN_FUTURE"],
    ["next month", "month", "2027-01", "DATE_IN_FUTURE"],
    ["next year", "year", "2027", "DATE_IN_FUTURE"],
  ] as const)("refuses %s", (_, precision, typedValue, error) => {
    expect(checkDose(precision, typedValue, bornOn)).toStrictEqual({ error });
  });

  // As the engine does: it reports the birth date then, and compares nothing with it.
  test("compares nothing with a birth date after today", () => {
    const born: BirthDate = { precision: "day", value: "2027-01-01" };
    expect(checkDose("day", "2026-01-01", born)).toStrictEqual({
      date: { precision: "day", value: "2026-01-01" },
    });
  });

  test("takes today in Vietnam by default", () => {
    vi.useFakeTimers({ now: new Date("2026-02-28T18:00:00Z") });
    const march = { day: "1", month: "3", year: "2026" };
    expect(checkDoseDate("day", march, bornOn)).toStrictEqual({
      date: { precision: "day", value: "2026-03-01" },
    });
    expect(checkDoseDate("day", { ...march, day: "2" }, bornOn)).toStrictEqual(future);
  });
});

/** A due date written as `2027-05-03`, checked as typed on \`day\`. */
function checkDue(typedValue: string, day = today) {
  const [year = "", month = "", date = ""] = typedValue.split("-");
  return checkDueDate({ year, month, day: date }, day);
}

const due = (dueDate: string) => ({ dueDate });

describe("a due date from the typed parts", () => {
  // After today, and at most 10 calendar months ahead, the month end clamped.
  test.each([
    // The window table of TestCheckPregnancyDueDateWindow in apps/api.
    ["2027-01-31", "2027-01-31", false],
    ["2027-01-31", "2027-02-01", true],
    ["2027-01-31", "2027-11-30", true],
    ["2027-01-31", "2027-12-01", false],
    ["2026-12-24", "2026-12-23", false],
    ["2026-12-24", "2026-12-24", false],
    ["2026-12-24", "2026-12-25", true],
    ["2026-12-24", "2027-10-24", true],
    ["2026-12-24", "2027-10-25", false],
    // The end lands in a February.
    ["2027-04-29", "2028-02-29", true],
    ["2027-04-29", "2028-03-01", false],
    ["2027-04-30", "2028-02-29", true],
    ["2027-04-30", "2028-03-01", false],
    ["2026-04-30", "2027-02-28", true],
    ["2026-04-30", "2027-03-01", false],
    // Today is 29 February.
    ["2028-02-29", "2028-02-29", false],
    ["2028-02-29", "2028-03-01", true],
    ["2028-02-29", "2028-12-29", true],
    ["2028-02-29", "2028-12-30", false],
  ])("on %s, %s is in the window: %s", (day, dueDate, inside) => {
    expect(checkDue(dueDate, day)).toStrictEqual(inside ? due(dueDate) : { error: "OUT_OF_RANGE" });
  });

  test("pads day and month", () => {
    expect(checkDue("2027-3-5")).toStrictEqual(due("2027-03-05"));
  });

  test.each([
    ["an empty date", "", "INCOMPLETE"],
    ["a date without its day", "2027-03", "INCOMPLETE"],
    ["31 April", "2027-04-31", "INVALID_DATE"],
    ["29 February of a common year", "2027-02-29", "INVALID_DATE"],
    ["a year of two digits", "27-03-05", "OUT_OF_RANGE"],
    ["2200", "2200-01-01", "OUT_OF_RANGE"],
  ])("refuses %s", (_, typedValue, error) => {
    expect(checkDue(typedValue)).toStrictEqual({ error });
  });

  test("takes today in Vietnam by default", () => {
    vi.useFakeTimers({ now: new Date("2026-02-28T18:00:00Z") });
    const march = { day: "2", month: "3", year: "2026" };
    expect(checkDueDate(march)).toStrictEqual(due("2026-03-02"));
    expect(checkDueDate({ ...march, day: "1" })).toStrictEqual({ error: "OUT_OF_RANGE" });
  });
});

const checkUntil = (day: string, month: string, year: string) =>
  checkPostponedUntil({ day, month, year }, today);

describe("the date of a postponement", () => {
  test.each([
    ["tomorrow", checkUntil("25", "12", "2026"), { until: "2026-12-25" }],
    ["a padded date far ahead", checkUntil("1", "3", "2090"), { until: "2090-03-01" }],
    ["31 December 2199", checkUntil("31", "12", "2199"), { until: "2199-12-31" }],
  ])("takes %s", (_, got, want) => {
    expect(got).toStrictEqual(want);
  });

  test.each([
    ["an empty box", checkUntil("", "3", "2027"), incomplete],
    ["31 April", checkUntil("31", "4", "2027"), invalid],
    ["a year of two digits", checkUntil("1", "3", "27"), outOfRange],
    ["today", checkUntil("24", "12", "2026"), outOfRange],
    ["yesterday", checkUntil("23", "12", "2026"), outOfRange],
    ["2200", checkUntil("1", "1", "2200"), outOfRange],
  ])("refuses %s", (_, got, want) => {
    expect(got).toStrictEqual(want);
  });

  test("takes today in Vietnam by default", () => {
    vi.useFakeTimers({ now: new Date("2026-02-28T18:00:00Z") });
    const march = { day: "2", month: "3", year: "2026" };
    expect(checkPostponedUntil(march)).toStrictEqual({ until: "2026-03-02" });
    expect(checkPostponedUntil({ ...march, day: "1" })).toStrictEqual(outOfRange);
  });
});

describe("certainly under 10 years old", () => {
  // The stored birth date, today, and whether even the earliest birth date it
  // allows is under 10 then.
  test.each([
    ["day", "2016-12-24", "2026-12-23", true],
    ["day", "2016-12-24", "2026-12-24", false],
    ["day", "2016-12-24", "2026-12-25", false],
    ["month", "2016-12", "2026-11-30", true],
    ["month", "2016-12", "2026-12-01", false],
    ["year", "2016", "2025-12-31", true],
    ["year", "2016", "2026-01-01", false],
    ["year", "2017", "2026-12-31", true],
    // Born on 29 February: 10 on 28 February, as the engine adds months.
    ["day", "2016-02-29", "2026-02-27", true],
    ["day", "2016-02-29", "2026-02-28", false],
    // Today is 29 February.
    ["day", "2018-02-28", "2028-02-28", false],
    ["day", "2018-03-01", "2028-02-29", true],
    ["month", "2018-03", "2028-02-29", true],
    ["month", "2018-02", "2028-02-29", false],
  ] as const)("born at %s precision in %s, on %s: %s", (precision, born, day, under) => {
    expect(certainlyUnder10({ precision, value: born }, day)).toBe(under);
  });

  test("is not known without a birth date", () => {
    expect(certainlyUnder10({ precision: "none" }, today)).toBe(false);
  });

  test("takes today in Vietnam by default", () => {
    vi.useFakeTimers({ now: new Date("2026-02-28T18:00:00Z") });
    expect(certainlyUnder10({ precision: "day", value: "2016-03-01" })).toBe(false);
    expect(certainlyUnder10({ precision: "day", value: "2016-03-02" })).toBe(true);
  });
});
