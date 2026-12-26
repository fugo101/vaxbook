import { replace } from "react-router";
import {
  checkDoseDate,
  type DoseDate,
  type DoseInput,
  type GuestDose,
  getProfile,
  type GuestProfile,
  type Judge,
  type Judged,
} from "../../guest";
import { announce } from "../status";
import { failed, saveFailure } from "../store-failure";
import { judgedSave } from "./judged-save";
import { keptEngine } from "./load-engine";
import {
  precisionOf,
  refused,
  shownBoxes,
  textOf,
  typedDate,
  wrongDate,
  type WrongDate,
} from "./read-form";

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

export const historyOf = (profileId: string) => `/ho-so/${profileId}/mui-tiem`;

/** The dose that a form holds, or what is wrong with it. */
function readDose(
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
  return {
    dose: {
      diseases,
      date: checked.date,
      doseNumbers,
      freeProduct: textOf(form, "freeProduct"),
      place: textOf(form, "place"),
      lot: textOf(form, "lot"),
      note: textOf(form, "note"),
    },
  };
}

/** Saves what a form holds with `store`, and goes back to the history; or says why not. */
export async function saveDose(
  form: FormData,
  { profileId, doseId, signal }: { profileId: string; doseId: string; signal: AbortSignal },
  store: (dose: DoseInput, judge: Judge) => Promise<GuestDose & Judged>,
) {
  try {
    // The birth date of now, which another tab can have changed since the form opened.
    const { birth } = await getProfile(profileId);
    const read = readDose(form, birth);
    if ("errors" in read) return refused(read.errors);
    const { judge, tell } = judgedSave(keptEngine, { signal, doseId });
    const saved = await store(read.dose, judge);
    // Else a later page would show it.
    if (!signal.aborted) announce(tell("Đã lưu mũi tiêm.", saved));
  } catch (error) {
    return failed(error, saveFailure);
  }
  return replace(historyOf(profileId));
}
