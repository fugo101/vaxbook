import { checkDoseDate, type DoseDate, type DoseInput, type GuestProfile } from "../../guest";
import { precisionOf, shownBoxes, textOf, typedDate, wrongDate, type WrongDate } from "./read-form";
import { vaccineChoiceOf } from "./vaccine-choice";

/** What is wrong with a form, in the words of spec F04.4. */
export interface DoseErrors {
  diseases?: string;
  date?: WrongDate;
  /** By disease. */
  doseNumbers?: Record<string, string>;
}

/** The levels of a dose date (F04.2). */
export const precisions: Record<DoseDate["precision"], string> = {
  day: "Đủ ngày, tháng, năm",
  month: "Chỉ tháng và năm",
  year: "Chỉ năm",
  unknown: "Không nhớ ngày, nhưng chắc chắn đã tiêm",
};

/** The name of the box for the dose number of a disease. */
export const numberBox = (disease: string) => `doseNumber-${disease}`;

/** The dose that a form holds, or what is wrong with it. */
export function readDose(
  form: FormData,
  birth: GuestProfile["birth"],
): { dose: DoseInput } | { errors: DoseErrors } {
  const errors: DoseErrors = {};

  const diseases = form.getAll("disease").filter((id) => typeof id === "string");
  if (diseases.length === 0) errors.diseases = "Hãy chọn ít nhất một bệnh.";

  const checked = checkDoseDate(precisionOf(form, precisions, "day"), typedDate(form), birth);
  if ("error" in checked) {
    errors.date =
      checked.error === "DATE_BEFORE_BIRTH"
        ? {
            text: "Ngày tiêm sớm hơn ngày sinh. Hãy kiểm tra lại ngày tiêm hoặc ngày sinh trong hồ sơ.",
            wrong: shownBoxes(form),
          }
        : wrongDate(checked.error, form, {
            incomplete: "Hãy nhập ngày tiêm, hoặc chọn mức ít chi tiết hơn.",
            outOfRange: "Ngày tiêm không thể sau hôm nay.",
          });
  }

  const doseNumbers: Record<string, number> = {};
  for (const disease of diseases) {
    const typed = textOf(form, numberBox(disease)).trim();
    if (typed === "") continue;
    const number = Number(typed);
    if (/^\d+$/.test(typed) && number >= 1 && number <= 999) doseNumbers[disease] = number;
    else (errors.doseNumbers ??= {})[disease] = "Số thứ tự mũi là số từ 1 đến 999.";
  }

  if ("error" in checked || errors.diseases || errors.doseNumbers) return { errors };
  const choice = vaccineChoiceOf(form.get("vaccine"));
  const vaccine =
    choice?.kind === "typed" ? { ...choice, name: textOf(form, "freeProduct") } : choice;
  return {
    dose: {
      diseases,
      date: checked.date,
      doseNumbers,
      ...(vaccine === undefined ? {} : { vaccine }),
      place: textOf(form, "place"),
      lot: textOf(form, "lot"),
      note: textOf(form, "note"),
    },
  };
}
