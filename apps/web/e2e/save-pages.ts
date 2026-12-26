import { expect, type Page } from "@playwright/test";
import type { GuestDeclaration, GuestDose, GuestProfile } from "../src/guest";
import { storeAcceptance, storeProfile } from "./advice-pages";
import { open } from "./checks";
import { type EngineModule, engineModule } from "./engine-module";
import {
  advicePage,
  box,
  expectArrival,
  history,
  newDoseForm,
  radio,
  rewrite,
  save,
  stored,
} from "./guest-pages";

// Saves with the real engine, for the tests of issue #157.

export const saved = "Đã lưu mũi tiêm.";
export const finish = "Tôi đã nhập xong";
export const notFinished = "Đã có mũi tiêm, tôi sẽ nhập";
export const leftState =
  "VaxBook không thấy còn mũi nào cần nhập, nên hồ sơ đã chuyển sang “Tôi đã nhập xong”. Từ nay mũi còn thiếu có thể hiện là quá hạn. Nếu vẫn còn mũi chưa nhập, hãy vào “Sửa hồ sơ” và chọn lại “Đã có mũi tiêm, tôi sẽ nhập”.";
const checkAgain = "Nên kiểm tra lại:";
const howToCorrect = "Nếu nhập nhầm, hãy chọn “Sửa” ở mũi tiêm cần sửa trong danh sách dưới đây.";
/** The status line after a dose is saved, with these warnings. */
export const warned = (...warnings: string[]) => [saved, checkAgain, ...warnings, howToCorrect];

/** Warnings of the recommendations page, for a dose given on this day. */
export const early = (day: string) =>
  `Mũi tiêm ngày ${day}: có thể sớm hơn khuyến cáo — hỏi bác sĩ có cần tiêm lại không`;
export const numbersConflict =
  "Số thứ tự mũi bị trùng hoặc không khớp với ngày tiêm — kiểm tra lại số thứ tự và ngày tiêm";

export const child: Partial<GuestProfile> = {
  birth: { precision: "day", value: "2025-06-01" },
  historyStatus: "notFinished",
  historyStatusAt: "2026-12-20",
};

/** A stored dose. `value` is a day, a month, a year or, when nobody remembers, nothing. */
export const dose = (
  n: number,
  diseases: string | [string, ...string[]],
  value?: string,
  doseNumber?: number,
): GuestDose => {
  const own: [string, ...string[]] = typeof diseases === "string" ? [diseases] : diseases;
  const precision = ({ 10: "day", 7: "month", 4: "year" } as const)[value?.length ?? 0];
  return {
    id: `019b0000-0000-7000-8000-${String(n).padStart(12, "0")}`,
    diseases: own,
    date: precision ? { precision, value } : { precision: "unknown" },
    ...(doseNumber ? { doseNumbers: { [own[0]]: doseNumber } } : {}),
  };
};
export const record = (
  disease: string,
  kind: GuestDeclaration["kind"],
  until?: string,
): GuestDeclaration => ({
  disease,
  kind,
  createdAt: "2026-12-02",
  ...(until ? { until } : {}),
});

/** The doses of a child for whom nothing is left to enter once `lastDose` is there too. */
export const pertussis = [
  dose(1, "pertussis", "2025-08-01"),
  dose(2, "pertussis", "2025-09-01"),
  dose(3, "pertussis", "2025-10-01"),
];
export const allButOne = [...pertussis, dose(4, "measles", "2026-03-05")];
export const lastDose: Entry = { diseases: ["Sởi"], date: "05/12/2026" };

/** Opens a page of the app without loading the app again, so that a loaded engine stays. */
export async function goTo(page: Page, path: string, heading: string) {
  await page.evaluate((address) => {
    const { idx } = window.history.state;
    const state = { usr: null, key: String(Math.random()), idx: idx + 1 };
    window.history.pushState(state, "", address);
    dispatchEvent(new PopStateEvent("popstate", { state }));
  }, path);
  await expectArrival(page, heading);
}

/** The day of the engine that the pages have, if any. The import gives their own module. */
export const engineDay = (page: Page) =>
  page.evaluate(async (path) => {
    const { keptEngine }: EngineModule = await import(path);
    return keptEngine()?.day;
  }, engineModule);
export const engineReady = (page: Page, day = "2026-12-25") =>
  expect.poll(() => engineDay(page)).toBe(day);

/** Opens the form for a new dose of a profile, once its engine is there. Gives the address of the profile. */
export async function openSaving(page: Page, members: Partial<GuestProfile> = {}) {
  const address = await storeProfile(page, { ...child, ...members });
  await storeAcceptance(page, "1");
  await open(page, `${address}/mui-tiem/moi`, newDoseForm);
  await engineReady(page);
  return address;
}

/** A dose as typed: the date as 05/12/2026, 12/2026, 2026 or nothing. */
export interface Entry {
  diseases: string[];
  date?: string;
  doseNumber?: number;
}

/** Fills in the form of a dose. */
export async function fillDose(page: Page, { diseases, date = "", doseNumber }: Entry) {
  for (const name of diseases) {
    // oxlint-disable-next-line no-await-in-loop -- one after the other
    await page.getByRole("checkbox", { name, exact: true }).check();
  }
  const parts = date === "" ? [] : date.split("/").toReversed();
  const levels = [
    "Không nhớ ngày, nhưng chắc chắn đã tiêm",
    "Chỉ năm",
    "Chỉ tháng và năm",
    "Đủ ngày, tháng, năm",
  ];
  await radio(page, levels[parts.length] ?? "").check();
  for (const [i, part] of parts.entries()) {
    // oxlint-disable-next-line no-await-in-loop
    await box(page, ["Năm", "Tháng", "Ngày"][i] ?? "").fill(part);
  }
  if (doseNumber) {
    await box(page, `Mũi thứ mấy, ${diseases[0]}`).fill(String(doseNumber));
  }
}

/** Saves a new dose of the profile, which has these members and doses before it. */
export async function addTo(
  page: Page,
  address: string,
  members: Partial<GuestProfile>,
  entry: Entry,
) {
  await rewrite(page, { ...child, declarations: [], ...members });
  await goTo(page, `${address}/mui-tiem/moi`, newDoseForm);
  await engineReady(page);
  await fillDose(page, entry);
  await save(page);
}

/** The page after a save: focus on its heading, and each of these lines on its own. */
export async function expectTold(page: Page, heading: string, lines: string[]) {
  await expectArrival(page, heading, lines.join(""));
  await expect(page.getByRole("status").locator("> * > *")).toHaveText(lines);
}
/** The recommendations after an answer that led to the exit: its message can be seen. */
export async function expectLeft(page: Page, answer: string) {
  await expectTold(page, advicePage, [answer, leftState]);
  await expect(page.getByRole("status")).toBeInViewport({ ratio: 1 });
}
export const expectSaved = (page: Page, ...lines: string[]) =>
  expectTold(page, history, lines.length > 0 ? lines : [saved]);

/** The status of the only profile, and its day. */
export async function status(page: Page) {
  const [profile] = await stored(page);
  return [profile?.historyStatus, profile?.historyStatusAt];
}
export const stays = ["notFinished", "2026-12-20"];
export const left = ["finished", "2026-12-25"];
