import { expect, type Page } from "@playwright/test";
import type { Snapshot } from "../src/contracts/ruleset.gen";
import type { GuestProfile } from "../src/guest";
import { open } from "./checks";
import { serveRuleSet } from "./engine-module";
import { readRuleSet } from "./goldens";
import { addFamily, advicePage, rewrite, stored } from "./guest-pages";

// The page with the recommendations, and how a test brings it into a state.

export const standardLine = "Tham khảo · Hỏi bác sĩ trước khi tiêm";
export const loadingLine = "Đang tính gợi ý… Lần đầu có thể mất một lúc.";
export const earlierRules = (day: string) =>
  `Gợi ý này dùng bộ quy tắc tải ngày ${day}, chưa cập nhật cho hôm nay.`;

/** The device is behind Vietnam, where this is 10:00 on 25 December 2026. */
export const christmas = "2026-12-25T03:00:00Z";

export const link = (page: Page, name: string) => page.getByRole("link", { name, exact: true });
export const headings = (page: Page, level: number) => page.getByRole("heading", { level });
/** The item of a disease, once its group is open. */
export const item = (page: Page, disease: string) =>
  page.getByRole("listitem").filter({ has: page.getByText(disease, { exact: true }) });

/** The accepted version of the disclaimer. Only for a page that has opened the store already. */
export const storeAcceptance = (page: Page, version: string) =>
  page.evaluate(
    (accepted) =>
      new Promise<void>((resolve, reject) => {
        const opening = indexedDB.open("vaxbook");
        opening.addEventListener("error", () => reject(opening.error));
        opening.addEventListener("success", () => {
          const db = opening.result;
          const change = db.transaction("meta", "readwrite");
          change.objectStore("meta").put(accepted, "disclaimerVersionAccepted");
          change.addEventListener("complete", () => resolve());
          db.close();
        });
      }),
    version,
  );

/** Stores one profile, "Bé Na" with these members. Gives the address of its page. */
export async function storeProfile(page: Page, members: Partial<GuestProfile> = {}) {
  await addFamily(page, "Bé Na");
  await rewrite(page, members);
  const [profile] = await stored(page);
  return `/ho-so/${profile?.id}`;
}

/** Opens the advice for one profile with these members, on a device that has accepted the disclaimer. */
export async function openAdvice(page: Page, members?: Partial<GuestProfile>) {
  const address = await storeProfile(page, members);
  await storeAcceptance(page, "1");
  await open(page, address, advicePage);
  return address;
}

export async function expectAdvice(page: Page, day: string) {
  await expect(page.getByText(`Tính cho ngày ${day}, theo bộ quy tắc `)).toBeVisible();
}

export async function expectNoAdvice(page: Page) {
  await expect(headings(page, 1)).toHaveText(advicePage);
  await expect(headings(page, 2)).toHaveCount(0);
  await expect(page.getByText(standardLine)).toHaveCount(0);
  await expect(page.getByText(/^(Tính cho ngày|Gợi ý này)/)).toHaveCount(0);
}

export async function expectLinks(page: Page) {
  for (const name of ["Lịch sử tiêm", "Sửa hồ sơ", "Về danh sách hồ sơ"]) {
    // oxlint-disable-next-line no-await-in-loop
    await expect(link(page, name)).toBeVisible();
  }
}

export async function openBlocks(page: Page) {
  await expect(headings(page, 2)).not.toHaveCount(0);
  const closed = page.getByRole("button", { name: /^Xem /, expanded: false });
  while ((await closed.count()) > 0) {
    // oxlint-disable-next-line no-await-in-loop -- one after the other
    await closed.first().click();
  }
}

/** The item of a disease, in the group with this heading and with these lines only. */
export async function expectItem(
  page: Page,
  disease: string,
  group: string,
  lines: string[],
  action = "Sửa ghi nhận",
) {
  await openBlocks(page);
  const section = page.locator("section").filter({
    has: page.getByRole("heading", { name: group, exact: true }),
  });
  const own = section
    .getByRole("listitem")
    .filter({ has: page.getByText(disease, { exact: true }) });
  await expect(own).toHaveText([disease, ...lines, standardLine, action].join(""));
}

/** Serves a snapshot of engine/testdata/rulesets, and gives it. */
export async function serve(page: Page, name: string, suspensions: unknown[] = []) {
  const text = readRuleSet(name);
  const snapshot: Snapshot = JSON.parse(text);
  await serveRuleSet(page, snapshot.version, text, suspensions);
  return snapshot;
}

/** What the browser tells a page that the user comes back to. */
export const comeBack = (page: Page) =>
  page.evaluate(() => document.dispatchEvent(new Event("visibilitychange")));
