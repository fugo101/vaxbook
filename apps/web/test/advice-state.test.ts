import { expect, test } from "vitest";
import {
  type AdviceState,
  failureOf,
  isLoading,
  onDay,
  onRetry,
  onSettled,
  viewOf,
} from "../src/app/pages/advice-state";
import type { Output } from "../src/contracts/ruleset.gen";
import type { Engine, EngineInput } from "../src/engine/engine";
import { EngineError } from "../src/engine/errors";
import type { GuestProfile } from "../src/guest";

const profile: GuestProfile = {
  id: "0198c5a0-0000-7000-8000-000000000001",
  nickname: "Bé Na",
  is_self: false,
  birth: { precision: "none" },
  historyStatus: "finished",
  historyStatusAt: "2026-12-24",
  doses: [],
  declarations: [],
};

/** An engine loaded on `day` that knows one disease, which it calls complete. */
function engineOf(day: string, answer?: (input: EngineInput) => Output): Engine {
  return {
    day,
    ruleSetVersion: "one",
    snapshot: { version: "one", diseases: [{ id: "measles", name: "Sởi" }], series: [] },
    suspensions: [],
    evaluate:
      answer ??
      (({ today }) => ({
        ruleSetVersion: "one",
        today,
        assessments: [{ disease: "measles", bucket: "complete" }],
      })),
  };
}
const old = engineOf("2026-12-24");
const fresh = engineOf("2026-12-25");
const today = "2026-12-25";

test("the first load shows no advice until it ends", () => {
  const first: AdviceState = { today };
  expect(isLoading(first)).toBe(true);
  expect(viewOf(first, profile)).toEqual({ status: "loading" });
  const loaded = onSettled(first, fresh);
  expect(isLoading(loaded)).toBe(false);
  expect(viewOf(loaded, profile)).toMatchObject({
    status: "advice",
    engine: fresh,
    leftOut: false,
    groups: [{ heading: "Đã hoàn thành", items: [{ name: "Sởi" }] }],
  });
});

test("the same day changes nothing, and another one, also an earlier one, loads again", () => {
  const loaded: AdviceState = { today, engine: fresh };
  expect(onDay(loaded, today)).toBe(loaded);
  for (const day of ["2026-12-26", "2026-12-24"]) {
    const next = onDay(loaded, day);
    expect(next).toEqual({ today: day, engine: fresh });
    expect(isLoading(next)).toBe(true);
  }
});

test("the engine of the day before works the advice out for today while the load runs", () => {
  const days: string[] = [];
  const engine = engineOf("2026-12-24", (input) => {
    days.push(input.today);
    return old.evaluate(input);
  });
  const view = viewOf(onDay({ today: "2026-12-24", engine }, today), profile);
  expect(view).toMatchObject({ status: "advice", engine: { day: "2026-12-24" } });
  expect(days).toEqual(["2026-12-25"]);
});

test("a failed download keeps the earlier engine, and another try loads again", () => {
  const failed = onSettled({ today, engine: old }, "retry");
  expect(failed).toEqual({ today, engine: old, failure: "retry" });
  expect(isLoading(failed)).toBe(false);
  expect(viewOf(failed, profile)).toMatchObject({ status: "advice", engine: old });
  expect(isLoading(onRetry(failed))).toBe(true);
  expect(onSettled(onRetry(failed), fresh)).toEqual({ today, engine: fresh });
});

test("a failed download without an earlier engine is a failure", () => {
  const failed = onSettled({ today }, "retry");
  expect(viewOf(failed, profile)).toEqual({ status: "failed", failure: "retry" });
  expect(viewOf(onRetry(failed), profile)).toEqual({ status: "loading" });
});

test.each(["reload", "bug", "code"] as const)("%s shows no older advice", (failure) => {
  const failed = onSettled({ today, engine: old }, failure);
  expect(isLoading(failed)).toBe(false);
  expect(viewOf(failed, profile)).toEqual({ status: "failed", failure });
  // The next day starts over.
  expect(isLoading(onDay(failed, "2026-12-26"))).toBe(true);
});

test("a failure while the advice is worked out shows no advice", () => {
  const throwing = (error: Error) =>
    engineOf(today, () => {
      throw error;
    });
  expect(viewOf({ today, engine: throwing(new EngineError("input", "refused")) }, profile)).toEqual(
    { status: "failed", failure: "input" },
  );
  expect(viewOf({ today, engine: throwing(new TypeError("other")) }, profile)).toEqual({
    status: "failed",
    failure: "bug",
  });
  // groupAdvice refuses an answer that leaves a disease out.
  const silent = engineOf(today, () => ({ ruleSetVersion: "one", today, assessments: [] }));
  expect(viewOf({ today, engine: silent }, profile)).toEqual({ status: "failed", failure: "bug" });
});

test("an error that is not the engine's own is a bug", () => {
  expect(failureOf(new EngineError("reload", "newer"))).toBe("reload");
  expect(failureOf(new Error("other"))).toBe("bug");
});
