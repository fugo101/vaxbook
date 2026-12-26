import { expect, type Locator, type Page } from "@playwright/test";
import type { GuestDeclaration, GuestDose } from "../src/guest";
import { comeBack, expectItem, headings, item, link, openAdvice, serve } from "./advice-pages";
import { open, test } from "./checks";
import { currentRuleSet } from "./engine-module";
import {
  advicePage,
  breakStore,
  button,
  editForm,
  expectArrival,
  repairStore,
  rewrite,
  stored,
} from "./guest-pages";
import {
  adult,
  answers,
  expectAnswered,
  forgot,
  given,
  goneText,
  never,
  pregnancy,
  questions,
  quick,
  savedText,
} from "./quick-pages";

// The acceptance criteria of issue #156 about double taps, a slow or failing
// store, other tabs and changes that come with an answer, through the real binary
// and the real engine. quick-buttons.spec.ts has the answers themselves.

test.use({ timezoneId: "America/Los_Angeles" });
test.beforeEach(({ page }) => page.clock.setFixedTime("2026-12-26T03:00:00Z"));

const today = "2026-12-26";
const unclear = "Chưa rõ";
const undated = "Mũi tiêm không nhớ ngày: cần kiểm tra sổ tiêm / hỏi bác sĩ";
const estimated = "⚠️ dựa trên thông tin ước lượng";
const notSaved = "Chưa lưu được. Hãy thử lại.";

const record = (
  kind: GuestDeclaration["kind"],
  createdAt = today,
  disease = "measles",
): GuestDeclaration => ({ disease, kind, createdAt });
const datedDose: GuestDose = {
  id: "0198c5a0-0000-7000-8000-000000000002",
  diseases: ["measles"],
  date: { precision: "day", value: "2026-06-01" },
};
const undatedDose = { diseases: ["measles"], date: { precision: "unknown" } };

/** Holds the profiles, as a slow device does, until the returned function runs. */
async function holdStore(page: Page) {
  await page.evaluate(
    () =>
      new Promise<void>((resolve, reject) => {
        const opening = indexedDB.open("vaxbook");
        opening.addEventListener("error", () => reject(opening.error));
        opening.addEventListener("success", () => {
          const db = opening.result;
          const holding = db.transaction("profiles", "readwrite").objectStore("profiles");
          let held = true;
          Reflect.set(globalThis, "releaseStore", () => (held = false));
          // A transaction ends once it has no request left.
          const ask = () => {
            if (held) holding.count().addEventListener("success", ask);
          };
          ask();
          db.close();
          resolve();
        });
      }),
  );
  return () => page.evaluate(() => Reflect.get(globalThis, "releaseStore")());
}

/** Changes the profile from a page that is not the one under test, which has not read it yet. */
async function elsewhere(page: Page, changes: Parameters<typeof rewrite>[1]) {
  const other = await page.context().newPage();
  await other.goto("/");
  await rewrite(other, changes);
  await other.close();
}

/** The place of a button or a link in the middle of the screen, for the mouse. */
async function middle(target: Locator) {
  await target.evaluate((element) => element.scrollIntoView({ block: "center" }));
  const bounds = await target.boundingBox();
  if (!bounds) throw new Error("nothing to press");
  return [bounds.x + bounds.width / 2, bounds.y + bounds.height / 2] as const;
}

test.describe("a second press", () => {
  for (const slow of [false, true]) {
    for (const press of ["tap", "Enter"]) {
      test(`of a double ${press} is not an answer${slow ? ", with a slow store" : ""}`, async ({
        page,
      }) => {
        await openAdvice(page, adult);
        await expect(questions(page)).toHaveCount(3);
        const release = slow ? await holdStore(page) : undefined;
        await page.waitForTimeout(600);
        const target = quick(page, given, "Sởi");
        if (press === "tap") {
          const [x, y] = await middle(target);
          await page.mouse.dblclick(x, y);
          if (slow) await page.mouse.click(x, y);
        } else {
          await target.focus();
          await page.keyboard.press("Enter");
          await page.keyboard.press("Enter");
        }
        if (slow) {
          await expect(target).toBeVisible();
          expect(await page.getByRole("status").textContent()).toBe("");
          if (press === "Enter") await expect(target).toBeFocused();
          await release?.();
        }
        await expectAnswered(page, "Sởi", savedText(given, "Sởi"));
        await expect(page.getByRole("alert")).toHaveCount(0);
        await page.waitForTimeout(300);
        expect(await answers(page)).toMatchObject({ doses: [undatedDose], declarations: [] });
      });
    }
  }

  test("on what moved under the finger is not an answer, and later one is", async ({ page }) => {
    await openAdvice(page, adult);
    await expect(questions(page)).toHaveCount(3);
    await page.waitForTimeout(600);
    await quick(page, never, "Ho gà").click();
    await expectAnswered(page, "Ho gà", savedText(never, "Ho gà"));
    const [x, y] = await middle(quick(page, given, "Sởi"));
    await page.mouse.click(x, y);
    await page.waitForTimeout(600);
    await expect(page.getByRole("status")).toHaveText(savedText(never, "Ho gà"));
    expect(await answers(page)).toMatchObject({ doses: [] });
    await page.mouse.click(x, y);
    await expectAnswered(page, "Sởi", savedText(given, "Sởi"));
  });

  test("on another disease while an answer is being stored is not one", async ({ page }) => {
    await openAdvice(page, adult);
    await expect(questions(page)).toHaveCount(3);
    const release = await holdStore(page);
    await quick(page, forgot, "Sởi").focus();
    await page.keyboard.press("Enter");
    await quick(page, given, "Ho gà").focus();
    await page.keyboard.press("Enter");
    await release();
    await expectAnswered(page, "Sởi", savedText(forgot, "Sởi"));
    await expect(questions(page)).toHaveCount(2);
    expect(await answers(page)).toStrictEqual({ doses: [], declarations: [record("unknown")] });
  });
});

test("a link at the top takes no tap at once after the status line has moved it", async ({
  page,
}) => {
  await openAdvice(page, adult);
  await expect(questions(page)).toHaveCount(3);
  await page.waitForTimeout(600);
  await quick(page, never, "Sởi").focus();
  await page.keyboard.press("Enter");
  await expectAnswered(page, "Sởi", savedText(never, "Sởi"));
  const [x, y] = await middle(link(page, editForm));
  await page.mouse.click(x, y);
  await page.waitForTimeout(600);
  await expect(headings(page, 1)).toHaveText(advicePage);
  await page.mouse.click(x, y);
  await expectArrival(page, editForm);
});

test.describe("with an engine that comes later", () => {
  test.use({ requestsFail: true });

  test("its questions take no tap at once", async ({ page }) => {
    await page.route(currentRuleSet, (route) => route.abort());
    await openAdvice(page, adult);
    const retry = button(page, "Thử lại");
    await expect(retry).toBeVisible();
    await page.waitForTimeout(600);
    await page.unroute(currentRuleSet);
    await retry.click();
    await expect(questions(page)).toHaveCount(3);
    const [x, y] = await middle(quick(page, given, "Sởi"));
    await page.mouse.click(x, y);
    await page.waitForTimeout(600);
    await expect(questions(page)).toHaveCount(3);
    expect(await answers(page)).toMatchObject({ doses: [] });
    await page.mouse.click(x, y);
    await expectAnswered(page, "Sởi", savedText(given, "Sởi"));
  });
});

test("the questions that arrive take no tap at once", async ({ page }) => {
  await openAdvice(page, { ...adult, historyStatus: "finished" });
  await expect(headings(page, 2)).not.toHaveCount(0);
  await page.waitForTimeout(600);
  await elsewhere(page, { historyStatus: "notFinished" });
  await comeBack(page);
  const [x, y] = await middle(quick(page, given, "Sởi"));
  await page.mouse.click(x, y);
  await page.waitForTimeout(600);
  await expect(questions(page)).toHaveCount(3);
  expect(await answers(page)).toMatchObject({ doses: [] });
});

test.describe("another tab", () => {
  test("that recorded “Không nhớ”: the same answer is a success and keeps the day", async ({
    page,
  }) => {
    await openAdvice(page, adult);
    await expect(questions(page)).toHaveCount(3);
    await elsewhere(page, { declarations: [record("unknown", "2026-12-20")] });
    await quick(page, forgot, "Sởi").click();
    await expectAnswered(page, "Sởi", savedText(forgot, "Sởi"));
    await expect(page.getByRole("alert")).toHaveCount(0);
    expect(await answers(page)).toStrictEqual({
      doses: [],
      declarations: [record("unknown", "2026-12-20")],
    });
  });

  test("that made the question go: nothing is stored, and the item says why", async ({ page }) => {
    const address = await openAdvice(page, adult);
    for (const { changes, answer, shown, block } of [
      {
        changes: { doses: [datedDose] },
        answer: given,
        shown: "Chưa nhập mũi tiếp theo — kiểm tra sổ tiêm",
        block: undefined,
      },
      {
        changes: { doses: [], declarations: [record("doctorAdvisedAgainst")] },
        answer: never,
        shown: "Bác sĩ khuyên không tiêm",
        block: "Xem 1 bệnh, Đã ghi nhận",
      },
    ]) {
      // oxlint-disable no-await-in-loop -- one after the other
      await rewrite(page, { doses: [], declarations: [] });
      await open(page, address, advicePage);
      await expect(questions(page)).toHaveCount(3);
      await elsewhere(page, changes);
      await quick(page, answer, "Sởi").click();
      await expectAnswered(page, "Sởi", "");
      const alert = item(page, "Sởi").getByRole("alert");
      await expect(alert).toHaveText(goneText("Sởi"));
      await expect(alert).toBeInViewport({ ratio: 1 });
      await expect(page.getByRole("alert")).toHaveCount(1);
      await expect(item(page, "Sởi")).toContainText(shown);
      if (block) {
        await expect(page.getByRole("button", { expanded: true })).toHaveAccessibleName(block);
      }
      expect(await answers(page)).toStrictEqual({ declarations: [], ...changes });

      // The next answer takes the text away.
      await quick(page, forgot, "Ho gà").click();
      await expectAnswered(page, "Ho gà", savedText(forgot, "Ho gà"));
      await expect(page.getByRole("alert")).toHaveCount(0);
      // oxlint-enable no-await-in-loop
    }
  });

  test("that deleted the profile: it does not come back, and the item says so", async ({
    page,
  }) => {
    await openAdvice(page, adult);
    await expect(questions(page)).toHaveCount(3);
    await page.evaluate(
      () =>
        new Promise<void>((resolve) => {
          const opening = indexedDB.open("vaxbook");
          opening.addEventListener("success", () => {
            const change = opening.result.transaction("profiles", "readwrite");
            change.objectStore("profiles").clear();
            change.addEventListener("complete", () => resolve());
            opening.result.close();
          });
        }),
    );
    await quick(page, given, "Sởi").click();
    await expect(item(page, "Sởi").getByRole("alert")).toHaveText(
      "Chưa lưu được vì hồ sơ này đã bị xoá.",
    );
    expect(await stored(page)).toEqual([]);
  });

  test("that undid the answer: the question is a new one, and the same text is told again", async ({
    page,
  }) => {
    await openAdvice(page, adult);
    const ids: (string | undefined)[] = [];
    // A live region tells a change of its nodes.
    await page.getByRole("status").evaluate((region) => {
      Reflect.set(globalThis, "told", 0);
      new MutationObserver((changes) => {
        const added = changes.filter(({ addedNodes }) => addedNodes.length > 0);
        Reflect.set(globalThis, "told", Reflect.get(globalThis, "told") + added.length);
      }).observe(region, { childList: true, characterData: true, subtree: true });
    });
    for (const turn of [1, 2]) {
      // oxlint-disable no-await-in-loop -- one after the other
      await expect(questions(page)).toHaveCount(3);
      await quick(page, given, "Sởi").click();
      await expectAnswered(page, "Sởi", savedText(given, "Sởi"));
      expect(await page.evaluate(() => Reflect.get(globalThis, "told"))).toBe(turn);
      const [profile] = await stored(page);
      ids.push(profile?.doses[0]?.id);
      await elsewhere(page, { doses: [] });
      await comeBack(page);
      // oxlint-enable no-await-in-loop
    }
    expect(new Set(ids).size).toBe(2);
  });
});

test("a store that fails says so at the item, keeps the question, and a second try works", async ({
  page,
}) => {
  await openAdvice(page, adult);
  await breakStore(page, "put");
  const target = quick(page, never, "Sởi");
  await expect(questions(page)).toHaveCount(3);
  await page.waitForTimeout(600);
  await target.focus();
  await page.keyboard.press("Enter");
  const alert = page.getByRole("alert");
  await expect(item(page, "Sởi").getByRole("alert")).toHaveText(notSaved);
  await expect(alert).toBeInViewport({ ratio: 1 });
  await expect(target).toBeFocused();
  await expect(page.getByRole("status")).toHaveText("");
  await expect(questions(page)).toHaveCount(3);
  expect(await answers(page)).toEqual({ doses: [], declarations: [] });

  // The error has moved the items, so no tap counts yet.
  const [x, y] = await middle(quick(page, never, "Ho gà"));
  await page.mouse.click(x, y);
  await page.waitForTimeout(600);
  await expect(item(page, "Sởi").getByRole("alert")).toBeVisible();
  // The error of one item does not stay for another.
  await page.mouse.click(x, y);
  await expect(item(page, "Ho gà").getByRole("alert")).toHaveText(notSaved);
  await expect(alert).toHaveCount(1);

  await repairStore(page);
  await target.click();
  await expectAnswered(page, "Sởi", savedText(never, "Sởi"));
  await expect(alert).toHaveCount(0);
  expect(await answers(page)).toStrictEqual({
    doses: [],
    declarations: [record("confirmedNotVaccinated")],
  });

  // What was stored before is no news beside an answer that is not.
  await breakStore(page, "put");
  await quick(page, never, "Ho gà").click();
  await expect(item(page, "Ho gà").getByRole("alert")).toHaveText(notSaved);
  await expect(page.getByRole("status")).toHaveText("");
});

test("an error under the buttons at the edge of a small screen is scrolled to", async ({
  page,
}) => {
  await page.setViewportSize({ width: 320, height: 256 });
  await openAdvice(page, adult);
  await breakStore(page, "put");
  const target = quick(page, forgot, "Sởi");
  await target.focus();
  await target.evaluate((element) => element.scrollIntoView({ block: "end" }));
  await page.keyboard.press("Enter");
  const alert = item(page, "Sởi").getByRole("alert");
  await expect(alert).toHaveText(notSaved);
  // Not 1: the browser scrolls by whole pixels.
  await expect(alert).toBeInViewport({ ratio: 0.95 });
});

test("the whole item can be seen, although the status line moves it down", async ({ page }) => {
  await openAdvice(page, adult);
  const target = quick(page, given, "Sởi");
  await expect(target).toBeVisible();
  const own = item(page, "Sởi");
  const bottom = await own.evaluate((element) => element.getBoundingClientRect().bottom);
  // The item ends at the edge of a page that is not scrolled.
  await page.setViewportSize({ width: page.viewportSize()?.width ?? 0, height: Math.ceil(bottom) });
  // As in Safari 16.4, which does not keep what is seen in its place.
  await page.evaluate(() => document.documentElement.style.setProperty("overflow-anchor", "none"));
  await target.evaluate((element: HTMLElement) => element.focus({ preventScroll: true }));
  expect(await page.evaluate(() => window.scrollY)).toBe(0);
  await page.keyboard.press("Enter");
  await expectAnswered(page, "Sởi", savedText(given, "Sởi"));
  await expect(own).toBeInViewport({ ratio: 0.99 });
});

test("the name with the focus can be seen on an item taller than the screen", async ({ page }) => {
  await page.setViewportSize({ width: 320, height: 256 });
  await openAdvice(page, { ...adult, nickname: "x".repeat(200) });
  await quick(page, never, "HPV").focus();
  await page.keyboard.press("Enter");
  await expectAnswered(page, "HPV", savedText(never, "HPV"));
});

/** The engine is given its input as JSON, and from now on nothing readable. */
const breakEngine = (page: Page) =>
  page.evaluate(() => {
    const real = JSON.stringify;
    JSON.stringify = (value: unknown, ...rest: never[]) =>
      typeof value === "object" && value && "doses" in value ? "{" : real(value, ...rest);
  });

test("an answer that is not stored is told also when the engine then fails", async ({ page }) => {
  await openAdvice(page, adult);
  await expect(questions(page)).toHaveCount(3);
  await elsewhere(page, { doses: [datedDose] });
  await breakEngine(page);
  await quick(page, given, "Sởi").click();
  await expect(page.getByRole("alert")).toHaveCount(2);
  await expect(page.getByRole("alert").last()).toHaveText(goneText("Sởi"));
  await expect(headings(page, 2)).toHaveCount(0);
  expect(await answers(page)).toStrictEqual({ doses: [datedDose], declarations: [] });
});

test("an answer is told as stored also when the engine then fails", async ({ page }) => {
  await openAdvice(page, adult);
  await expect(questions(page)).toHaveCount(3);
  await breakEngine(page);
  await quick(page, forgot, "Sởi").click();
  await expect(page.getByRole("status")).toHaveText(savedText(forgot, "Sởi"));
  await expect(page.getByRole("alert")).toBeVisible();
  await expect(headings(page, 2)).toHaveCount(0);
  expect(
    await page.evaluate(() =>
      document.activeElement?.contains(document.querySelector("[role=alert]")),
    ),
  ).toBe(true);
  expect(await page.evaluate(() => document.activeElement?.tagName)).toBe("DIV");
  expect(await answers(page)).toStrictEqual({ doses: [], declarations: [record("unknown")] });
});

test("a page that becomes visible on a new day during an answer shows both", async ({ page }) => {
  await openAdvice(page, adult);
  await expect(questions(page)).toHaveCount(3);
  for (const [answer, disease] of [
    [given, "Sởi"],
    [forgot, "Ho gà"],
  ] as const) {
    // oxlint-disable no-await-in-loop -- one after the other
    const release = await holdStore(page);
    await quick(page, answer, disease).click();
    if (answer === given) await page.clock.setFixedTime("2026-12-27T03:00:00Z");
    await comeBack(page);
    await release();
    await expectAnswered(page, disease, savedText(answer, disease));
    // oxlint-enable no-await-in-loop
  }
  await expect(page.getByText("Tính cho ngày 27/12/2026")).toBeVisible();
  await expectItem(page, "Sởi", unclear, [undated, estimated], "Ghi nhận");
  await expect(questions(page)).toHaveCount(1);
  expect(await answers(page)).toMatchObject({
    doses: [undatedDose],
    declarations: [record("unknown", "2026-12-27", "pertussis")],
  });
});

test("while pregnant a question that went into a closed block says why there", async ({ page }) => {
  await serve(page, "illustrative-pregnancy");
  await openAdvice(page, { ...adult, pregnancy });
  await expect(quick(page, given, "Sởi")).toBeVisible();
  await expect(page.getByRole("button", { expanded: true })).toHaveCount(0);
  const dose: GuestDose = { ...datedDose, date: { precision: "day", value: "2026-01-20" } };
  await elsewhere(page, { doses: [dose], historyStatus: "finished" });
  await quick(page, given, "Sởi").click();
  await expectAnswered(page, "Sởi", "");
  await expect(item(page, "Sởi").getByRole("alert")).toHaveText(goneText("Sởi"));
  await expect(page.getByRole("button", { expanded: true })).toHaveAccessibleName(
    "Xem 1 bệnh, Hoãn trong thai kỳ — hỏi bác sĩ",
  );
  expect(await answers(page)).toStrictEqual({ doses: [dose], declarations: [] });
});
