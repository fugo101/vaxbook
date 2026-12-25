import type { components } from "../contracts/openapi.gen";
import { todayInVietnam } from "../today";

export type BirthDate = components["schemas"]["BirthDate"];
export type DoseDate = components["schemas"]["DoseDate"];

/** The boxes of a date, as typed. */
export interface DateParts {
  day: string;
  month: string;
  year: string;
}

/** Why a date is refused. All but `INCOMPLETE`, an empty box, are codes of the engine. */
export type DateError = "INCOMPLETE" | "INVALID_DATE" | "OUT_OF_RANGE" | "DATE_IN_FUTURE";
/** A dose date can also be refused for the birth date. */
export type DoseDateError = DateError | "DATE_BEFORE_BIRTH";

// The boxes each precision reads, in the order of the stored value.
const partsOf = {
  day: ["year", "month", "day"],
  month: ["year", "month"],
  year: ["year"],
} as const;

/**
 * Whether all of the period of one stored value is before all of the period of
 * another, whatever their precisions: cut to the shorter one, they compare as text.
 */
function whollyBefore(a: string, b: string) {
  const length = Math.min(a.length, b.length);
  return a.slice(0, length) < b.slice(0, length);
}

/**
 * The stored value of a date of day, month or year precision, or why it is
 * refused. The verdicts are those of `validate` in engine/validate.go, which is
 * not downloaded yet when a form is saved (SAD §5.8).
 */
export function checkDate(
  precision: keyof typeof partsOf,
  typed: DateParts,
  today: string,
): { value: string } | { error: DateError } {
  const texts = partsOf[precision].map((part) => typed[part].trim());
  if (texts.includes("")) return { error: "INCOMPLETE" };
  // The year comes first. It has four digits, a month and a day have two.
  const padded = texts.map((text, i) => text.padStart(i === 0 ? 4 : 2, "0"));
  if (!padded.every((text, i) => (i === 0 ? /^\d{4}$/ : /^\d\d$/).test(text))) {
    return { error: "INVALID_DATE" };
  }
  const [year = 0, month = 1, day = 1] = padded.map(Number);
  // A day or a month that does not exist rolls over into another one.
  const date = new Date(0);
  date.setUTCFullYear(year, month - 1, day);
  if (year === 0 || date.getUTCMonth() !== month - 1 || date.getUTCDate() !== day) {
    return { error: "INVALID_DATE" };
  }
  if (year < 1900 || year > 2199) return { error: "OUT_OF_RANGE" };
  const value = padded.join("-");
  // A month or a year is after today only when all of it is.
  if (whollyBefore(today, value)) return { error: "DATE_IN_FUTURE" };
  return { value };
}

/** The birth date of a form, or why it is refused (F03.1). */
export function checkBirthDate(
  precision: BirthDate["precision"],
  typed: DateParts,
  today = todayInVietnam(),
): { birth: BirthDate } | { error: DateError } {
  if (precision === "none") return { birth: { precision } };
  const checked = checkDate(precision, typed, today);
  return "error" in checked ? checked : { birth: { precision, value: checked.value } };
}

/** The date of a dose form, or why it is refused (F04.4). */
export function checkDoseDate(
  precision: DoseDate["precision"],
  typed: DateParts,
  birth: BirthDate,
  today = todayInVietnam(),
): { date: DoseDate } | { error: DoseDateError } {
  if (precision === "unknown") return { date: { precision } };
  const checked = checkDate(precision, typed, today);
  if ("error" in checked) return checked;
  const born = birth.value;
  // A birth date after today is wrong itself, and the engine compares nothing with it.
  if (born && !whollyBefore(today, born) && whollyBefore(checked.value, born)) {
    return { error: "DATE_BEFORE_BIRTH" };
  }
  return { date: { precision, value: checked.value } };
}
