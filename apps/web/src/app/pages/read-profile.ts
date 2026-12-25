import { checkBirthDate, cleanText, type GuestProfile, type NewProfile } from "../../guest";
import { precisionOf, textOf, typedDate, wrongDate, type WrongDate } from "./read-form";

/** What is wrong with a form, in the words of spec F03.1. */
export interface ProfileErrors {
  nickname?: string;
  birth?: WrongDate;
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

const isStatus = (value: string): value is keyof typeof historyStatuses =>
  Object.hasOwn(historyStatuses, value);

/** The profile that a form holds, or what is wrong with it. */
export function readProfile(
  form: FormData,
): { profile: Omit<NewProfile, "is_self"> } | { errors: ProfileErrors } {
  const errors: ProfileErrors = {};

  const nickname = textOf(form, "nickname");
  if (cleanText(nickname) === "") errors.nickname = "Hãy nhập biệt danh.";

  const checked = checkBirthDate(precisionOf(form, precisions, "none"), typedDate(form));
  if ("error" in checked) {
    errors.birth = wrongDate(checked.error, form, {
      incomplete: "Hãy nhập ngày sinh, hoặc chọn “Không nhập”.",
      outOfRange: "Ngày sinh không thể sau hôm nay.",
    });
  }

  const sex = textOf(form, "sex");
  const historyStatus = textOf(form, "historyStatus");
  if (!isStatus(historyStatus)) errors.historyStatus = "Hãy chọn một mục.";

  if ("error" in checked || !isStatus(historyStatus) || errors.nickname) {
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
