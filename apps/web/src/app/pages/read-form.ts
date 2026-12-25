import { data } from "react-router";
import type { DateError, DateParts } from "../../guest";

/** The text of a form's field, or "" for one that is not there. */
export function textOf(form: FormData, name: string) {
  const value = form.get(name);
  return typeof value === "string" ? value : "";
}

/** The level chosen in a `DateField`, or `otherwise` for one that it does not offer. */
export function precisionOf<Precision extends string>(
  form: FormData,
  precisions: Record<Precision, string>,
  otherwise: Precision,
) {
  const chosen = textOf(form, "precision");
  const offered = (value: string): value is Precision => Object.hasOwn(precisions, value);
  return offered(chosen) ? chosen : otherwise;
}

/** The boxes of a `DateField`. One that is not shown is disabled, so the form does not send it. */
export const typedDate = (form: FormData): DateParts => ({
  day: textOf(form, "day"),
  month: textOf(form, "month"),
  year: textOf(form, "year"),
});
export const shownBoxes = (form: FormData) =>
  (["day", "month", "year"] as const).filter((part) => form.has(part));

/** The text for a refused date, and the boxes it is about. */
export interface WrongDate {
  text: string;
  wrong: (keyof DateParts)[];
}

const last = { day: 31, month: 12, year: 9999 };

/** What is wrong with a refused date, in the words of spec F03.1, F04.4 and F05.7. */
export function wrongDate(
  error: DateError,
  form: FormData,
  texts: { incomplete: string; notReal?: string; outOfRange: string },
): WrongDate {
  const typed = typedDate(form);
  const shown = shownBoxes(form);
  if (error === "INCOMPLETE") {
    return { text: texts.incomplete, wrong: shown.filter((part) => typed[part].trim() === "") };
  }
  // The engine calls some of these years out of range and the others invalid.
  if (!/^\d{4}$/.test(typed.year.trim()) || Number(typed.year) < 1900) {
    return { text: "Năm cần đủ 4 chữ số, từ 1900 trở đi.", wrong: ["year"] };
  }
  if (error === "INVALID_DATE") {
    // A day or month that no date has is wrong by itself; else it is the whole date.
    const impossible = shown.filter(
      (part) => !(Number(typed[part]) >= 1 && Number(typed[part]) <= last[part]),
    );
    return {
      text:
        texts.notReal ?? "Ngày này không có thật. Hãy kiểm tra lại, hoặc chọn mức ít chi tiết hơn.",
      wrong: impossible.length > 0 ? impossible : shown,
    };
  }
  // Also a year after 2199, which is out of range for the engine.
  return { text: texts.outOfRange, wrong: shown };
}

/** The answer of an action that saves nothing because of these errors. */
export const refused = <Errors extends object>(errors: Errors) => data({ errors }, { status: 400 });
