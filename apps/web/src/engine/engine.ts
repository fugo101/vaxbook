import type { Input, Output, Snapshot, Suspension } from "../contracts/ruleset.gen";
import { getRuleSet } from "../ruleset";
import { downloadFailed, EngineError, type InputProblem } from "./errors";

/** An input that cannot leave out the suspensions: without them the engine would advise what an admin has suspended. */
export type EngineInput = Input & Required<Pick<Input, "suspensions">>;

/** The recommendation engine with the rule set it was loaded with. */
export interface Engine {
  /** The day of the `loadEngine` call that downloaded its rule set and suspensions. */
  readonly day: string;
  readonly ruleSetVersion: string;
  /** The rule set itself, for the names that go with an output (SAD §5.8). */
  readonly snapshot: Snapshot;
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

/**
 * The error of a call while the engine loads. An engine that cannot read what
 * the server sent is older than the server (SAD §5.1).
 */
const loadFailed = (error: CallError) =>
  callFailed(["decode", "ruleset", "input"].includes(error.kind) ? "reload" : "bug", error);

/** A profile with nothing in it, which every engine accepts. */
const emptyInput: Input = {
  today: "2026-01-01",
  profile: { birth: { precision: "none" } },
  doses: [],
};

async function load(
  day: string,
  startRuntime: () => Promise<Runtime>,
  onStop: () => void,
): Promise<Engine> {
  const [runtime, { snapshot, version, suspensions }] = await Promise.all([
    startRuntime(),
    getRuleSet().catch(downloadFailed),
  ]);
  const loaded = call(() => runtime.loadRuleSet(snapshot));
  if (loaded.error) throw loadFailed(loaded.error);

  let stopped = false;
  function evaluate(input: EngineInput): Answer {
    // Go's memory can be in any state after a call that broke off, and Go could
    // still answer the next one.
    if (stopped) throw new EngineError("bug", "the engine has stopped");
    try {
      return call(() => runtime.evaluate(JSON.stringify(input)));
    } catch (cause) {
      stopped = true;
      onStop();
      throw cause;
    }
  }

  // The engine takes a missing list as no suspensions, so check that there is
  // one. Then it reads the list itself, once, before any profile needs it.
  if (!Array.isArray(suspensions)) throw new EngineError("reload", "no list of suspensions");
  const { error } = evaluate({ ...emptyInput, suspensions });
  if (error) throw loadFailed(error);

  // The engine has checked it.
  const parsed: Snapshot = JSON.parse(snapshot);
  return {
    day,
    ruleSetVersion: version,
    snapshot: parsed,
    suspensions,
    evaluate(input) {
      const result = evaluate(input);
      if (result.output) return result.output;
      const failure = result.error ?? { kind: "internal" };
      if (failure.kind !== "input") throw callFailed("bug", failure);
      const { problems } = failure;
      throw new EngineError("input", "the engine refuses this input", { problems });
    },
  };
}

/** Makes the two functions of this module, which index.ts describes. */
export function engineLoader(startRuntime: () => Promise<Runtime>) {
  let latest: { day: string; engine: Promise<Engine> } | undefined;
  let kept: Engine | undefined;
  let started = 0;
  /** The number of the load that decided what is kept. */
  let decidedBy = 0;

  function loadEngine(day: string): Promise<Engine> {
    if (latest?.day === day) return latest.engine;
    started += 1;
    const number = started;
    // Loads can end in another order than they started: the newest one counts.
    const keep = (engine?: Engine) => {
      if (number < decidedBy) return;
      decidedBy = number;
      kept = engine;
    };
    const drop = () => {
      if (latest === mine) latest = undefined;
      keep(undefined);
    };
    async function run() {
      try {
        const engine = await load(day, startRuntime, drop);
        keep(engine);
        return engine;
      } catch (cause) {
        const error =
          cause instanceof EngineError
            ? cause
            : new EngineError("bug", "the engine did not start", { cause });
        // Only a failed download says nothing about the rules of the earlier engine.
        if (error.kind !== "retry") drop();
        else if (latest === mine) latest = undefined;
        throw error;
      }
    }
    const mine = { day, engine: run() };
    latest = mine;
    return mine.engine;
  }

  return { loadEngine, keptEngine: () => kept };
}
