import { engineLoader } from "./engine";
import { startRuntime } from "./runtime";

export type { Engine, EngineInput } from "./engine";
export { EngineError, type EngineErrorKind, type InputProblem } from "./errors";

const loader = engineLoader(startRuntime);

/**
 * The engine with the rule set and the suspensions downloaded for `day`, the day
 * in Vietnam that the caller shows. Nothing is downloaded before the first call,
 * which comes after the user has ticked the disclaimer (F02.2). Rejects with an
 * `EngineError`.
 *
 * Calls for the same day share one load. A call for any other day downloads again
 * and starts a new Go program, so the engine of the day before keeps working. After
 * a failed load, or once the engine has stopped, the next call starts over.
 *
 * Import this module dynamically: it brings Go's support code with it.
 */
export const loadEngine = loader.loadEngine;

/**
 * The engine to go on with while a load runs or after it failed with `retry`; its
 * `day` can be another one than today. Undefined before the first load, once the
 * engine has stopped, and after a load that failed with anything but `retry`: there
 * may be a rule or a suspension that this page cannot read (SAD §5.8).
 */
export const keptEngine = loader.keptEngine;
