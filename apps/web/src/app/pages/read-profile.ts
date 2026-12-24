import { data } from "react-router";
import {
  checkBirthDate,
  cleanText,
  type DateError,
  type DateParts,
  type GuestProfile,
  type NewProfile,
} from "../../guest";

/** What is wrong with a form, in the words of spec F03.1. */
export interface ProfileErrors {
  nickname?: string;
  birth?: { text: string; wrong: (keyof DateParts)[] };
  historyStatus?: string;
}

/** The levels of a birth date (F03.1). */
export const precisions: Record<GuestProfile["birth"]["precision"], string> = {
  day: "Đủ ngày, tháng, năm",
  month: "Chỉ tháng và năm",
  year: "Chỉ năm",
  none: "Không nhập",
};

/** The history statuses (F03.6). The form offers `finished` only where it is stored. */
export const historyStatuses: Record<GuestProfile["historyStatus"], string> = {
  notFinished: "Đã có mũi tiêm, tôi sẽ nhập",
  forgotChildhood: "Không nhớ lịch sử thời nhỏ",
  notVaccinated: "Chưa tiêm mũi nào",
  finished: "Tôi đã nhập xong",
};

export function textOf(form: FormData, name: string) {
  const value = form.get(name);
  return typeof value === "string" ? value : "";
}

const isKeyOf = <T extends object>(options: T, value: PropertyKey): value is keyof T =>
  Object.hasOwn(options, value);

const last = { day: 31, month: 12, year: 9999 };

/** The text for a refused birth date, and the boxes it is about. */
function birthError(error: DateError, typed: DateParts, shown: (keyof DateParts)[]) {
  if (error === "INCOMPLETE") {
    return {
      text: "Hãy nhập ngày sinh, hoặc chọn “Không nhập”.",
      wrong: shown.filter((part) => typed[part].trim() === ""),
    };
  }
  // The engine calls some of these years out of range and the others invalid.
  if (!/^\d{4}$/.test(typed.year.trim()) || Number(typed.year) < 1900) {
    return { text: "Năm cần đủ 4 chữ số, từ 1900 trở đi.", wrong: ["year" as const] };
  }
  if (error === "INVALID_DATE") {
    // A day or month that no date has is wrong by itself; else it is the whole date.
    const impossible = shown.filter(
      (part) => !(Number(typed[part]) >= 1 && Number(typed[part]) <= last[part]),
    );
    return {
      text: "Ngày này không có thật. Hãy kiểm tra lại, hoặc chọn mức ít chi tiết hơn.",
      wrong: impossible.length > 0 ? impossible : shown,
    };
  }
  // Also a year after 2199, which is out of range for the engine.
  return { text: "Ngày sinh không thể sau hôm nay.", wrong: shown };
}

/** The profile that a form holds, or what is wrong with it. */
export function readProfile(
  form: FormData,
): { profile: Omit<NewProfile, "is_self"> } | { errors: ProfileErrors } {
  const errors: ProfileErrors = {};

  const nickname = textOf(form, "nickname");
  if (cleanText(nickname) === "") errors.nickname = "Hãy nhập biệt danh.";

  const chosen = textOf(form, "precision");
  const precision = isKeyOf(precisions, chosen) ? chosen : "none";
  // A box that is not shown is disabled, so the form does not send it.
  const typed = {
    day: textOf(form, "day"),
    month: textOf(form, "month"),
    year: textOf(form, "year"),
  };
  const checked = checkBirthDate(precision, typed);
  if ("error" in checked) {
    const shown = (["day", "month", "year"] as const).filter((part) => form.has(part));
    errors.birth = birthError(checked.error, typed, shown);
  }

  const sex = textOf(form, "sex");
  const historyStatus = textOf(form, "historyStatus");
  if (!isKeyOf(historyStatuses, historyStatus)) errors.historyStatus = "Hãy chọn một mục.";

  if ("error" in checked || !isKeyOf(historyStatuses, historyStatus) || errors.nickname) {
    return { errors };
  }
  return {
    profile: {
      nickname,
      birth: checked.birth,
      ...(sex === "male" || sex === "female" ? { sex } : {}),
      historyStatus,
    },
  };
}

/** The answer of an action that saves nothing because of these errors. */
export const refused = (errors: ProfileErrors) => data({ errors }, { status: 400 });
