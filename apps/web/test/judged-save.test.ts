import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { judgedSave } from "../src/app/pages/judged-save";
import type { Reason } from "../src/contracts/ruleset.gen";
import type { Engine } from "../src/engine/engine";
import type { GuestProfile } from "../src/guest";

// What a save asks of the engine that is loaded, and what it then tells (spec
// F03.6, F04.4). test/advice-saves.test.ts has the conditions themselves.

const today = "2026-12-25";
const before: GuestProfile = {
  id: "0198c5a0-0000-7000-8000-000000000001",
  nickname: "Bé Na",
  is_self: false,
  birth: { precision: "day", value: "2025-06-01" },
  historyStatus: "notFinished",
  historyStatusAt: "2026-12-20",
  doses: [],
  declarations: [],
};
const after: GuestProfile = {
  ...before,
  doses: [
    { id: "a", diseases: ["measles"], date: { precision: "day", value: "2025-06-10" } },
    { id: "b", diseases: ["measles"], date: { precision: "day", value: "2025-07-10" } },
  ],
};
const tooEarly: Reason = {
  code: "DOSE_INVALID",
  params: { checks: ["minAge"], dose: "a", number: 1 },
};

/** A save with an engine that finds nothing pending, and the dose "a" too early if `isEarly`. */
function saveWith(
  { day = today, isEarly = false, breaksAt = 0, signal = new AbortController().signal },
  doseId?: string,
) {
  let calls = 0;
  const engine: Engine = {
    day,
    ruleSetVersion: "one",
    snapshot: { version: "one", diseases: [{ id: "measles", name: "Sởi" }], series: [] },
    suspensions: [],
    evaluate({ doses }) {
      calls += 1;
      if (calls === breaksAt) throw new Error("the engine has stopped");
      const isWrong = isEarly && doses.length > 0;
      return {
        ruleSetVersion: "one",
        today,
        assessments: [
          isWrong
            ? { disease: "measles", bucket: "unknown", reasons: [tooEarly] }
            : { disease: "measles", bucket: "complete" },
        ],
      };
    },
  };
  const { judge, tell } = judgedSave(() => engine, { signal, doseId });
  return { leaves: judge(before, after), tell, calls };
}

beforeEach(() => {
  // 1:00 of the 25th in Vietnam.
  vi.useFakeTimers({ toFake: ["Date"], now: new Date("2026-12-24T18:00:00Z") });
});
afterEach(() => {
  vi.useRealTimers();
});

const saved = "Đã lưu mũi tiêm.";

test("without an engine, or with that of another day, nothing is judged", () => {
  const { judge, tell } = judgedSave(() => undefined, {
    signal: new AbortController().signal,
    doseId: "a",
  });
  expect(judge(before, after)).toBe(false);
  expect(tell(saved, {})).toBe(saved);
  for (const day of ["2026-12-24", "2026-12-26"]) {
    const save = saveWith({ day, isEarly: true }, "a");
    expect(save).toMatchObject({ leaves: false, calls: 0 });
    expect(save.tell(saved, {})).toBe(saved);
  }
});

test("a dose that looks wrong is told, each line on its own, and holds the exit back", () => {
  const { leaves, tell } = saveWith({ isEarly: true }, "a");
  expect(leaves).toBe(false);
  expect(tell(saved, {}).split("\n")).toEqual([
    "Đã lưu mũi tiêm.",
    "Nên kiểm tra lại:",
    "Sởi — Mũi tiêm ngày 10/06/2025: có thể sớm hơn khuyến cáo — hỏi bác sĩ có cần tiêm lại không",
    "Nếu nhập nhầm, hãy chọn “Sửa” ở mũi tiêm cần sửa trong danh sách dưới đây.",
  ]);
});

test("the exit is told only when the store has made it", () => {
  const { leaves, tell } = saveWith({}, "a");
  expect(leaves).toBe(true);
  // Another tab had chosen another status.
  expect(tell(saved, {})).toBe(saved);
  expect(tell(saved, { finishedHistory: true }).split("\n")).toEqual([
    "Đã lưu mũi tiêm.",
    "VaxBook không thấy còn mũi nào cần nhập, nên hồ sơ đã chuyển sang “Tôi đã nhập xong”. Từ nay mũi còn thiếu có thể hiện là quá hạn. Nếu vẫn còn mũi chưa nhập, hãy vào “Sửa hồ sơ” và chọn lại “Đã có mũi tiêm, tôi sẽ nhập”.",
  ]);
});

test("a form that the user has left does not end the state, as nobody would read it", () => {
  const save = saveWith({ signal: AbortSignal.abort() }, "a");
  expect(save).toMatchObject({ leaves: false, calls: 0 });
});

test("a save that is not of the dose form gives no warning", () => {
  expect(saveWith({}).leaves).toBe(true);
  const { leaves, tell } = saveWith({ isEarly: true });
  expect(leaves).toBe(false);
  expect(tell(saved, {})).toBe(saved);
});

test("a call that breaks off leaves neither a warning nor the exit", () => {
  const { calls } = saveWith({}, "a");
  expect(calls).toBe(7);
  for (const [isEarly, count] of [
    [false, calls],
    [true, 2],
  ] as const) {
    for (let breaksAt = 1; breaksAt <= count; breaksAt++) {
      const { leaves, tell } = saveWith({ isEarly, breaksAt }, "a");
      expect(leaves).toBe(false);
      expect(tell(saved, {})).toBe(saved);
    }
  }
});

test("a warning holds the exit back also when nothing is left to enter", () => {
  // An engine whose warned dose is no longer unclear without the suspensions.
  const { judge } = judgedSave(
    () => ({
      day: today,
      ruleSetVersion: "one",
      snapshot: { version: "one", diseases: [{ id: "measles", name: "Sởi" }], series: [] },
      suspensions: [{ kind: "disease", id: "other" }],
      evaluate: ({ doses, suspensions }) => ({
        ruleSetVersion: "one",
        today,
        assessments: [
          suspensions.length > 0 && doses.length > 0
            ? { disease: "measles", bucket: "unknown", reasons: [tooEarly] }
            : { disease: "measles", bucket: "complete" },
        ],
      }),
    }),
    { signal: new AbortController().signal, doseId: "a" },
  );
  expect(judge(before, after)).toBe(false);
});
