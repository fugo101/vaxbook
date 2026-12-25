/** One problem that the engine found in an input (`engine.Validate`, SAD §5.1). */
export interface InputProblem {
  code: string;
  /** A JSON pointer into the input. */
  path: string;
  params?: { disease?: string; id?: string; precision?: string; product?: string; value?: string };
}

/**
 * What the user can do about the failure:
 *
 * - `retry`: the network or the server failed, so call `loadEngine` again.
 * - `reload`: the server has a newer release or rule set than this page can use,
 *   so reload the page.
 * - `input`: the engine refuses this input; `problems` says why.
 * - `bug`: none of these would help. The app has a fault, or the browser has no
 *   WebAssembly.
 */
export type EngineErrorKind = "retry" | "reload" | "input" | "bug";

/** The only error of this module. A failure never comes with a result. */
export class EngineError extends Error {
  override readonly name = "EngineError";
  readonly kind: EngineErrorKind;
  /** Empty unless `kind` is `input`. */
  readonly problems: InputProblem[];

  constructor(
    kind: EngineErrorKind,
    message: string,
    { problems = [], ...options }: ErrorOptions & { problems?: InputProblem[] } = {},
  ) {
    super(message, options);
    this.kind = kind;
    this.problems = problems;
  }
}

/** Turns the failure of a download (src/ruleset) into the error of this module. */
export function downloadFailed(cause: Error): never {
  throw new EngineError("retry", cause.message, { cause });
}
