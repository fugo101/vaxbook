import { type AdviceGroup, groupAdvice, toInput } from "../../advice";
import type { Engine } from "../../engine/engine";
import { EngineError, type EngineErrorKind } from "../../engine/errors";
import type { GuestProfile } from "../../guest";

/** Why there is no advice. `code`: the browser could not import the engine's code. */
export type Failure = EngineErrorKind | "code";

/**
 * The day in Vietnam that the page shows, the engine to work the advice out with,
 * and how the last load for that day failed. The engine can be that of another
 * day, while a load runs or after it failed with `retry` (spec F05.9).
 */
export interface AdviceState {
  readonly today: string;
  readonly engine?: Engine;
  readonly failure?: Failure;
}

/** Whether an engine for today has to be loaded, and nothing says that this failed. */
export const isLoading = ({ today, engine, failure }: AdviceState) =>
  !failure && engine?.day !== today;

export const onDay = (state: AdviceState, today: string): AdviceState =>
  today === state.today ? state : { today, engine: state.engine };

export const onRetry = ({ today, engine }: AdviceState): AdviceState => ({ today, engine });

/** The load for today has given its engine, or a failure. */
export function onSettled({ today, engine }: AdviceState, result: Engine | Failure): AdviceState {
  if (typeof result !== "string") return { today, engine: result };
  // After any other failure there may be a rule or a suspension that the earlier
  // engine does not have and this page cannot read (SAD §5.8).
  return result === "retry" ? { today, engine, failure: result } : { today, failure: result };
}

/** What to tell about an error, also one that no part of the app expects. */
export const failureOf = (error: unknown): Failure =>
  error instanceof EngineError ? error.kind : "bug";

/** What the page shows: one of the three, so a failure never comes with a group. */
export type AdviceView =
  | { status: "loading" }
  | { status: "failed"; failure: Failure }
  | { status: "advice"; engine: Engine; groups: AdviceGroup[]; leftOut: boolean };

export function viewOf({ today, engine, failure }: AdviceState, profile: GuestProfile): AdviceView {
  if (!engine) return failure ? { status: "failed", failure } : { status: "loading" };
  try {
    const { input, leftOut } = toInput(profile, engine, today);
    const groups = groupAdvice(engine.evaluate(input), profile, engine.snapshot);
    return { status: "advice", engine, groups, leftOut };
  } catch (error) {
    return { status: "failed", failure: failureOf(error) };
  }
}
