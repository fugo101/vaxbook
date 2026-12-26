import { expect, type Page } from "@playwright/test";
import type { GuestProfile } from "../src/guest";
import { item } from "./advice-pages";
import { button, stored } from "./guest-pages";

// The quick buttons of the recommendations page, for the tests of issue #156.

export const given = "Đã tiêm";
export const never = "Chưa tiêm";
export const forgot = "Không nhớ";

/** The text of an item's question and its three buttons, for a profile not of "Me". */
export const asked = `“Bé Na” đã từng tiêm chưa?${given}${never}${forgot}`;

/** A certain adult who has the question for every disease that is within age. */
export const adult: Partial<GuestProfile> = {
  birth: { precision: "day", value: "1995-06-01" },
  sex: "female",
  historyStatus: "notFinished",
};
export const pregnancy: GuestProfile["pregnancy"] = {
  status: "pregnant",
  dueDate: "2027-05-01",
  setAt: "2026-12-01",
};

export const quick = (page: Page, answer: string, disease: string) =>
  button(page, `${answer}, ${disease}`);

/** The groups of buttons on the page. */
export const questions = (page: Page) => page.getByRole("group", { name: /đã từng tiêm chưa\?$/ });

export const savedText = (answer: string, disease: string) =>
  ({
    [given]: `Đã lưu một mũi tiêm phòng ${disease}, không nhớ ngày. Nếu biết ngày tiêm, hãy sửa trong “Lịch sử tiêm”.`,
    [never]: `Đã ghi về ${disease}: chưa tiêm mũi nào.`,
    [forgot]: `Đã ghi về ${disease}: không nhớ đã tiêm hay chưa.`,
  })[answer] ?? "";
export const goneText = (disease: string) =>
  `Chưa lưu, vì thông tin về ${disease} vừa thay đổi ở một thẻ khác. Hãy xem lại gợi ý.`;

/** The focus is on the name of the disease, which can be seen, and the status line has this text. */
export async function expectAnswered(page: Page, disease: string, status: string) {
  const name = item(page, disease).getByText(disease, { exact: true });
  await expect(name).toBeFocused();
  await expect(name).toBeInViewport({ ratio: 1 });
  await expect(page.getByRole("status")).toHaveText(status);
}

/** What the only profile on the device records about diseases. */
export async function answers(page: Page) {
  const [profile] = await stored(page);
  return { doses: profile?.doses, declarations: profile?.declarations };
}
