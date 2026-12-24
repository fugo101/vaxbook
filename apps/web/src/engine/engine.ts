import type { components } from "../contracts/openapi.gen";
import type { Input, Output, Suspension } from "../contracts/ruleset.gen";
import { download } from "./download";
import { EngineError, type InputProblem } from "./errors";

/** An input that cannot leave out the suspensions: without them the engine would advise what an admin has suspended. */
export type EngineInput = Input & Required<Pick<Input, "suspensions">>;

/** The recommendation engine with the rule set it was loaded with. */
export interface Engine {
  readonly ruleSetVersion: string;
  /** The suspensions in force, for the input of `evaluate`. */
  readonly suspensions: Suspension[];
  /** Assesses one profile, or throws an `EngineError`. */
  evaluate(input: EngineInput): Output;
}

/** The two functions of engine/wasm. Each takes and returns JSON. */
export interface Runtime {
  loadRuleSet: (snapshot: string) => string;
  evaluate: (input: string) => string;
}

interface CallError {
  kind: "decode" | "ruleset" | "input" | "notLoaded" | "internal";
  message?: string;
  problems?: InputProblem[];
}

// The rule set is small, so a dead connection shows within this time. The
// engine's own limit is long enough for a slow one (runtime.ts).
const ruleSetTimeout = 30_000;

async function currentRuleSet() {
  // Plain fetch: openapi-fetch would type this one request, but not the two
  // files beside it, which need the same time limit and errors.
  const url = "/api/v1/ruleset/current";
  const current = await download<components["schemas"]["RuleSetCurrent"]>(
    url,
    ruleSetTimeout,
    (response) => response.json(),
  );
  if (!current) throw new EngineError("retry", `GET ${url} answered 404`);
  const snapshot = await download(current.url, ruleSetTimeout, (response) => response.text());
  return { ...current, snapshot };
}

async function getRuleSet() {
  let ruleSet = await currentRuleSet();
  // A new version was published since the first answer, so ask once more.
  if (ruleSet.snapshot === undefined) ruleSet = await currentRuleSet();
  const { snapshot, url, version, suspensions } = ruleSet;
  if (snapshot === undefined) throw new EngineError("retry", `GET ${url} answered 404 twice`);
  return { snapshot, version, suspensions };
}

/** What a call into Go answers, as JSON. */
interface Answer {
  output?: Output;
  error?: CallError;
}

/** Runs one call into Go. It answers, unless the Go program has ended. */
function call(run: () => string): Answer {
  try {
    const answer: Answer = JSON.parse(run());
    return answer;
  } catch (cause) {
    throw new EngineError("bug", "the engine has stopped", { cause });
  }
}

/** The error of a call for which kind says what to do. */
const callFailed = (kind: "reload" | "bug", { kind: reason, message, problems }: CallError) =>
  new EngineError(kind, [reason, message ?? JSON.stringify(problems)].join(": "));

async function load(startRuntime: () => Promise<Runtime>, onStop: () => void): Promise<Engine> {
  const [runtime, { snapshot, version, suspensions }] = await Promise.all([
    startRuntime(),
    getRuleSet(),
  ]);
  const { error } = call(() => runtime.loadRuleSet(snapshot));
  if (error) {
    // Both mean that this page's engine is older than the rule set (SAD §5.1).
    const unreadable = error.kind === "decode" || error.kind === "ruleset";
    throw callFailed(unreadable ? "reload" : "bug", error);
  }
  return {
    ruleSetVersion: version,
    suspensions,
    evaluate(input) {
      let result;
      try {
        result = call(() => runtime.evaluate(JSON.stringify(input)));
      } catch (stopped) {
        onStop();
        throw stopped;
      }
      if (result.output) return result.output;
      const failure = result.error ?? { kind: "internal" };
      if (failure.kind !== "input") throw callFailed("bug", failure);
      const { problems } = failure;
      throw new EngineError("input", "the engine refuses this input", { problems });
    },
  };
}

/**
 * Makes `loadEngine`. Every call shares one load, and the loaded engine is kept.
 * After a failed load, or once the engine has stopped, the next call starts over.
 */
export function engineLoader(startRuntime: () => Promise<Runtime>): () => Promise<Engine> {
  let current: Promise<Engine> | undefined;
  return function loadEngine() {
    if (current) return current;
    const forget = () => {
      if (current === mine) current = undefined;
    };
    const mine = load(startRuntime, forget).catch((cause: unknown) => {
      forget();
      if (cause instanceof EngineError) throw cause;
      throw new EngineError("bug", "the engine did not start", { cause });
    });
    current = mine;
    return mine;
  };
}
