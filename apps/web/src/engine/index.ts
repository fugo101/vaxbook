import { engineLoader } from "./engine";
import { startRuntime } from "./runtime";

export type { Engine, EngineInput } from "./engine";
export { EngineError, type EngineErrorKind, type InputProblem } from "./errors";
export { todayInVietnam } from "./today";

/**
 * Downloads and starts the engine with the current rule set. Nothing is
 * downloaded before the first call, which comes after the user has ticked the
 * disclaimer (F02.2). Rejects with an `EngineError`.
 *
 * Import this module dynamically: it brings Go's support code with it.
 */
export const loadEngine = engineLoader(startRuntime);
