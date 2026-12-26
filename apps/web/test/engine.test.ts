import { afterEach, beforeEach, describe, expect, test, vi } from "vitest";
import { type EngineInput, engineLoader, type Runtime } from "../src/engine/engine";
import { EngineError } from "../src/engine/errors";

// The logic that needs no browser. e2e/engine.spec.ts runs the built module with
// the real engine.

const monday = "2026-12-28";
const tuesday = "2026-12-29";

const suspensions = [{ kind: "disease" as const, id: "measles" }];
const output = { ruleSetVersion: "v1", today: "2026-01-01", assessments: [] };
const input: EngineInput = {
  today: "2026-01-01",
  profile: { birth: { precision: "none" } },
  doses: [],
  suspensions,
};

/** What each path answers, by turn. The last answer repeats. */
let answers: Record<string, (() => Response | Promise<Response>)[]>;
let requested: string[];

const published = (version: string, list?: unknown) => () =>
  Response.json({ version, checksum: "", url: `/rules/${version}.json`, suspensions: list });
const current = (version: string) => published(version, suspensions);
const snapshot = (text: string) => () => new Response(text);
/** An empty snapshot of this version, as text. */
const ruleSet = (version: string) => JSON.stringify({ version, diseases: [], series: [] });
const status = (code: number) => () => new Response("", { status: code });
const offline = () => {
  throw new TypeError("Failed to fetch");
};
const brokenBody = () =>
  new Response(new ReadableStream({ pull: (body) => body.error(new Error("connection lost")) }));

beforeEach(() => {
  requested = [];
  answers = {
    "/api/v1/ruleset/current": [current("v1")],
    "/rules/v1.json": [snapshot(ruleSet("v1"))],
  };
  vi.stubGlobal("fetch", async (url: string) => {
    requested.push(url);
    const turns = answers[url] ?? [status(404)];
    const answer = turns.length > 1 ? turns.shift() : turns[0];
    return answer?.();
  });
});
afterEach(() => {
  vi.unstubAllGlobals();
});

const working: Runtime = {
  loadRuleSet: () => `{"ok":true}`,
  evaluate: () => JSON.stringify({ output }),
};
const runtime = (changes: Partial<Runtime> = {}) =>
  vi.fn<() => Promise<Runtime>>(async () => ({ ...working, ...changes }));

/** A start of the engine that waits for the test, and then works or fails. */
function waiting() {
  const { promise, resolve, reject } = Promise.withResolvers<Runtime>();
  return {
    promise,
    succeed: () => resolve(working),
    fail: (kind: "retry" | "reload") => reject(new EngineError(kind, "told to")),
  };
}

/** A program that sets its two functions, which answer its name. */
const program = (name: string) => () => {
  vi.stubGlobal("vaxbookLoadRuleSet", () => name);
  vi.stubGlobal("vaxbookEvaluate", () => name);
};

/** An evaluate that works while the engine loads, which calls it once, and then does as told. */
const onceLoaded = (evaluate: Runtime["evaluate"]) =>
  vi.fn<Runtime["evaluate"]>(evaluate).mockImplementationOnce(working.evaluate);

/** The engine of a first load. */
const load = (start: () => Promise<Runtime>) => engineLoader(start).loadEngine(monday);

/** The EngineError that run throws or rejects with. */
async function failure(run: () => unknown) {
  const error = await (async () => run())().catch((cause: unknown) => cause);
  if (error instanceof EngineError) return error;
  throw new Error("no EngineError", { cause: error });
}

describe("a load", () => {
  test("gives the rule set to the engine and to the caller, who also gets its suspensions", async () => {
    const loadRuleSet = vi.fn<Runtime["loadRuleSet"]>(working.loadRuleSet);
    const engine = await load(runtime({ loadRuleSet }));
    expect(loadRuleSet).toHaveBeenCalledExactlyOnceWith(ruleSet("v1"));
    expect(engine.ruleSetVersion).toBe("v1");
    expect(engine.snapshot).toEqual({ version: "v1", diseases: [], series: [] });
    expect(engine.suspensions).toEqual(suspensions);
  });

  test("is shared by calls at the same time and by later ones", async () => {
    const start = runtime();
    const { loadEngine } = engineLoader(start);
    const [a, b] = await Promise.all([loadEngine(monday), loadEngine(monday)]);
    expect(b).toBe(a);
    expect(await loadEngine(monday)).toBe(a);
    expect(start).toHaveBeenCalledOnce();
    expect(requested).toEqual(["/api/v1/ruleset/current", "/rules/v1.json"]);
  });

  test("starts over after a failure, which every waiting call gets", async () => {
    answers["/api/v1/ruleset/current"] = [status(503), current("v1")];
    const { loadEngine } = engineLoader(runtime());
    const [a, b] = await Promise.all([
      failure(() => loadEngine(monday)),
      failure(() => loadEngine(monday)),
    ]);
    expect(a.kind).toBe("retry");
    expect(b).toBe(a);
    expect((await loadEngine(monday)).ruleSetVersion).toBe("v1");
  });

  test("asks for the current version once more when the snapshot is gone", async () => {
    answers["/api/v1/ruleset/current"] = [current("v0"), current("v1")];
    const engine = await load(runtime());
    expect(engine.ruleSetVersion).toBe("v1");
    expect(engine.snapshot.version).toBe("v1");
    expect(requested).toEqual([
      "/api/v1/ruleset/current",
      "/rules/v0.json",
      "/api/v1/ruleset/current",
      "/rules/v1.json",
    ]);
  });
});

describe("a new day", () => {
  const added = [...suspensions, { kind: "product" as const, id: "a" }];

  test("no engine is kept before the first load", () => {
    expect(engineLoader(runtime()).keptEngine()).toBeUndefined();
  });

  test("downloads the rule set and its suspensions again, for a new Go program", async () => {
    answers["/api/v1/ruleset/current"] = [current("v1"), published("v2", added)];
    answers["/rules/v2.json"] = [snapshot(ruleSet("v2"))];
    const first = { ...working, loadRuleSet: vi.fn<Runtime["loadRuleSet"]>(working.loadRuleSet) };
    const second = { ...working, loadRuleSet: vi.fn<Runtime["loadRuleSet"]>(working.loadRuleSet) };
    const start = runtime().mockResolvedValueOnce(first).mockResolvedValueOnce(second);
    const { loadEngine, keptEngine } = engineLoader(start);

    const earlier = await loadEngine(monday);
    expect(earlier.day).toBe("2026-12-28");
    const loading = loadEngine(tuesday);
    expect(keptEngine()).toBe(earlier);
    const engine = await loading;

    expect(engine.day).toBe("2026-12-29");
    expect(engine.ruleSetVersion).toBe("v2");
    expect(engine.suspensions).toEqual([
      { kind: "disease", id: "measles" },
      { kind: "product", id: "a" },
    ]);
    expect(keptEngine()).toBe(engine);
    expect(await loadEngine(tuesday)).toBe(engine);
    expect(start).toHaveBeenCalledTimes(2);
    // The engine that a page still shows keeps its own rule set.
    expect(first.loadRuleSet).toHaveBeenCalledExactlyOnceWith(ruleSet("v1"));
    expect(second.loadRuleSet).toHaveBeenCalledExactlyOnceWith(ruleSet("v2"));
    expect(earlier.day).toBe("2026-12-28");
    expect(earlier.evaluate(input)).toEqual(output);
  });

  test("without a network keeps the earlier engine, and the next call tries again", async () => {
    answers["/api/v1/ruleset/current"] = [current("v1"), offline, current("v1")];
    const { loadEngine, keptEngine } = engineLoader(runtime());
    const earlier = await loadEngine(monday);
    expect((await failure(() => loadEngine(tuesday))).kind).toBe("retry");
    expect(keptEngine()).toBe(earlier);
    expect(earlier.evaluate(input)).toEqual(output);
    const engine = await loadEngine(tuesday);
    expect(engine.day).toBe("2026-12-29");
    expect(keptEngine()).toBe(engine);
  });

  // There may be a rule or a suspension that this page cannot read, so a later
  // call without a network must not bring the earlier engine back.
  test.each([
    ["is newer than the page", "decode", "reload"],
    ["breaks the engine", "internal", "bug"],
  ])("whose rule set %s keeps no earlier engine", async (_, reason, kind) => {
    const loadRuleSet = () => JSON.stringify({ error: { kind: reason } });
    const start = runtime().mockResolvedValueOnce(working);
    start.mockResolvedValueOnce({ ...working, loadRuleSet });
    const { loadEngine, keptEngine } = engineLoader(start);
    await loadEngine(monday);
    expect((await failure(() => loadEngine(tuesday))).kind).toBe(kind);
    expect(keptEngine()).toBeUndefined();
    answers["/api/v1/ruleset/current"] = [offline];
    expect((await failure(() => loadEngine(tuesday))).kind).toBe("retry");
    expect(keptEngine()).toBeUndefined();
  });

  test("does not wait for the load of the day before, which ends without replacing it", async () => {
    const [first, second] = [waiting(), waiting()];
    const start = runtime();
    start.mockReturnValueOnce(first.promise).mockReturnValueOnce(second.promise);
    const { loadEngine, keptEngine } = engineLoader(start);
    const before = loadEngine(monday);
    const after = loadEngine(tuesday);
    second.succeed();
    const engine = await after;
    first.succeed();
    expect((await before).day).toBe("2026-12-28");
    expect(engine.day).toBe("2026-12-29");
    expect(keptEngine()).toBe(engine);
    expect(await loadEngine(tuesday)).toBe(engine);
  });

  test("keeps what the load of the day before gives, until its own ends", async () => {
    const [first, second] = [waiting(), waiting()];
    const start = runtime();
    start.mockReturnValueOnce(first.promise).mockReturnValueOnce(second.promise);
    const { loadEngine, keptEngine } = engineLoader(start);
    const before = loadEngine(monday);
    const after = failure(() => loadEngine(tuesday));
    first.succeed();
    const earlier = await before;
    expect(keptEngine()).toBe(earlier);
    second.fail("retry");
    expect((await after).kind).toBe("retry");
    expect(keptEngine()).toBe(earlier);
  });

  test("that asks for a reload is not undone by the load of the day before", async () => {
    const [first, second] = [waiting(), waiting()];
    const start = runtime();
    start.mockReturnValueOnce(first.promise).mockReturnValueOnce(second.promise);
    const { loadEngine, keptEngine } = engineLoader(start);
    const before = loadEngine(monday);
    const after = failure(() => loadEngine(tuesday));
    second.fail("reload");
    expect((await after).kind).toBe("reload");
    first.succeed();
    await before;
    expect(keptEngine()).toBeUndefined();
  });

  test.each(["retry", "reload"] as const)(
    "is not undone by a late %s of the day before",
    async (kind) => {
      const [first, second] = [waiting(), waiting()];
      const start = runtime();
      start.mockReturnValueOnce(first.promise).mockReturnValueOnce(second.promise);
      const { loadEngine, keptEngine } = engineLoader(start);
      const before = failure(() => loadEngine(monday));
      const after = loadEngine(tuesday);
      second.succeed();
      const engine = await after;
      first.fail(kind);
      expect((await before).kind).toBe(kind);
      expect(keptEngine()).toBe(engine);
      expect(await loadEngine(tuesday)).toBe(engine);
    },
  );

  // A clock that was ahead must not keep its suspensions until that day comes.
  test("before the last one, as the clock went back, downloads again too", async () => {
    answers["/api/v1/ruleset/current"] = [current("v1"), offline, published("v1", added)];
    const { loadEngine, keptEngine } = engineLoader(runtime());
    const ahead = await loadEngine("2027-12-28");
    expect((await failure(() => loadEngine(monday))).kind).toBe("retry");
    expect(keptEngine()).toBe(ahead);
    const engine = await loadEngine(monday);
    expect(engine.day).toBe("2026-12-28");
    expect(engine.suspensions).toHaveLength(2);
    expect(keptEngine()).toBe(engine);
  });

  test("after the engine has stopped has no earlier engine", async () => {
    answers["/api/v1/ruleset/current"] = [current("v1"), offline];
    const evaluate = onceLoaded((): any => undefined);
    const { loadEngine, keptEngine } = engineLoader(runtime({ evaluate }));
    const earlier = await loadEngine(monday);
    expect((await failure(() => earlier.evaluate(input))).kind).toBe("bug");
    expect(keptEngine()).toBeUndefined();
    expect((await failure(() => loadEngine(tuesday))).kind).toBe("retry");
    expect(keptEngine()).toBeUndefined();
  });

  test("keeps its engine when the earlier one stops", async () => {
    const evaluate = onceLoaded((): any => undefined);
    const start = runtime().mockResolvedValueOnce({ ...working, evaluate });
    const { loadEngine, keptEngine } = engineLoader(start);
    const earlier = await loadEngine(monday);
    const engine = await loadEngine(tuesday);
    expect((await failure(() => earlier.evaluate(input))).kind).toBe("bug");
    expect(keptEngine()).toBe(engine);
    expect(await loadEngine(tuesday)).toBe(engine);
  });
});

describe("a failed load says what to do", () => {
  test.each([
    ["no network", { "/api/v1/ruleset/current": [offline] }],
    ["a server error", { "/api/v1/ruleset/current": [status(500)] }],
    ["no such endpoint", { "/api/v1/ruleset/current": [status(404)] }],
    ["an answer that is not JSON", { "/api/v1/ruleset/current": [snapshot("<html>")] }],
    ["a server error for the snapshot", { "/rules/v1.json": [status(502)] }],
    ["a snapshot that stops half-way", { "/rules/v1.json": [brokenBody] }],
    ["a snapshot that is gone twice", { "/rules/v1.json": [status(404)] }],
  ])("%s: try again", async (_, changes) => {
    Object.assign(answers, changes);
    expect((await failure(() => load(runtime()))).kind).toBe("retry");
    // Two rounds at most.
    expect(requested.length).toBeLessThanOrEqual(4);
  });

  test.each([
    ["decode", "reload"],
    ["ruleset", "reload"],
    ["internal", "bug"],
  ])("the engine answers %s to the snapshot: %s", async (reason, kind) => {
    const loadRuleSet = () => JSON.stringify({ error: { kind: reason, message: "because" } });
    const error = await failure(() => load(runtime({ loadRuleSet })));
    expect(error.kind).toBe(kind);
    expect(error.message).toContain("because");
  });

  test.each([
    ["no list", undefined],
    ["null", null],
  ])("%s of suspensions: reload, and no engine without them", async (_, other) => {
    answers["/api/v1/ruleset/current"] = [published("v1", other)];
    expect((await failure(() => load(runtime()))).kind).toBe("reload");
  });

  test.each([
    ["decode", "reload"],
    ["input", "reload"],
    ["internal", "bug"],
  ])("the engine answers %s to the suspensions: %s", async (reason, kind) => {
    const newer = [{ kind: "product", id: "a" }];
    answers["/api/v1/ruleset/current"] = [published("v1", newer)];
    const evaluate = vi.fn<Runtime["evaluate"]>(() => JSON.stringify({ error: { kind: reason } }));
    expect((await failure(() => load(runtime({ evaluate })))).kind).toBe(kind);
    expect(JSON.parse(evaluate.mock.calls[0]?.[0] ?? "")).toMatchObject({ suspensions: newer });
  });

  test("the engine's own error is kept, and any other is a bug", async () => {
    const known = new EngineError("reload", "gone");
    expect(await failure(() => load(() => Promise.reject(known)))).toBe(known);
    const unknown = await failure(() => load(() => Promise.reject(new Error("trap"))));
    expect(unknown.kind).toBe("bug");
    expect(unknown.cause).toEqual(new Error("trap"));
  });

  test("a request that never answers is given up", async () => {
    vi.useFakeTimers();
    const timeout = vi.spyOn(AbortSignal, "timeout").mockImplementation((ms) => {
      const controller = new AbortController();
      setTimeout(() => controller.abort(new DOMException("timeout", "TimeoutError")), ms);
      return controller.signal;
    });
    vi.stubGlobal(
      "fetch",
      (_: string, options?: { signal?: AbortSignal }) =>
        new Promise((_resolve, reject) => {
          const signal = options?.signal;
          signal?.addEventListener("abort", () => reject(signal.reason));
        }),
    );
    try {
      const failed = failure(() => load(runtime()));
      await vi.advanceTimersByTimeAsync(30_000);
      expect((await failed).kind).toBe("retry");
    } finally {
      timeout.mockRestore();
      vi.useRealTimers();
    }
  });
});

describe("evaluate", () => {
  test("passes the input on and returns the output", async () => {
    const evaluate = onceLoaded(working.evaluate);
    const engine = await load(runtime({ evaluate }));
    evaluate.mockClear();
    expect(engine.evaluate(input)).toEqual(output);
    expect(evaluate).toHaveBeenCalledExactlyOnceWith(JSON.stringify(input));
  });

  test("an input error keeps the engine's problems, and the engine stays", async () => {
    const problems = [{ code: "REQUIRED", path: "/today" }];
    const start = runtime({
      evaluate: onceLoaded(() => JSON.stringify({ error: { kind: "input", problems } })),
    });
    const { loadEngine } = engineLoader(start);
    const engine = await loadEngine(monday);
    const error = await failure(() => engine.evaluate(input));
    expect(error.kind).toBe("input");
    expect(error.problems).toEqual(problems);
    expect(await loadEngine(monday)).toBe(engine);
  });

  test.each(["decode", "notLoaded", "internal"])("the engine answers %s: a bug", async (reason) => {
    const evaluate = onceLoaded(() => JSON.stringify({ error: { kind: reason } }));
    const engine = await load(runtime({ evaluate }));
    const error = await failure(() => engine.evaluate(input));
    expect(error.kind).toBe("bug");
    expect(error.problems).toEqual([]);
  });

  // wasm_exec.js: a call into which the Go program ends returns undefined, and
  // every later one throws.
  test.each([
    ["ends during the call", (): any => undefined],
    [
      "has ended",
      () => {
        throw new Error("Go program has already exited");
      },
    ],
  ])("the Go program %s: a bug, and the next load starts a new one", async (_, evaluate) => {
    const start = runtime().mockResolvedValueOnce({
      ...working,
      evaluate: onceLoaded(evaluate),
    });
    const { loadEngine } = engineLoader(start);
    const stopped = await loadEngine(monday);
    expect((await failure(() => stopped.evaluate(input))).kind).toBe("bug");
    const engine = await loadEngine(monday);
    expect(engine.evaluate(input)).toEqual(output);
    // The stopped engine does not take the new one with it.
    await failure(() => stopped.evaluate(input));
    expect(await loadEngine(monday)).toBe(engine);
  });

  // A trap leaves Go's memory in any state, and the program can still answer.
  test("an engine that broke off once is not asked again", async () => {
    const evaluate = onceLoaded(working.evaluate);
    const engine = await load(runtime({ evaluate }));
    evaluate.mockImplementationOnce(() => {
      throw new RangeError("Maximum call stack size exceeded");
    });
    expect((await failure(() => engine.evaluate(input))).kind).toBe("bug");
    evaluate.mockClear();
    expect((await failure(() => engine.evaluate(input))).kind).toBe("bug");
    expect(evaluate).not.toHaveBeenCalled();
  });
});

// Two days have a Go program each, and both set the same two globals.
describe("the start of a Go program", () => {
  const compile = vi.fn<() => Promise<object>>(async () => ({}));
  /** What the next program does when it runs. */
  let run: () => void | Promise<void>;
  let startRuntime: () => Promise<Runtime>;

  beforeEach(async () => {
    answers["/engine.wasm"] = [() => new Response("")];
    compile.mockClear();
    vi.stubGlobal("WebAssembly", {
      CompileError: WebAssembly.CompileError,
      compileStreaming: compile,
      instantiate: async () => ({}),
    });
    vi.stubGlobal(
      "Go",
      class {
        async run() {
          await run();
          // A program that works does not end.
          await new Promise(() => {});
        }
      },
    );
    // Not typed by its path: these tests have no types for the class of wasm_exec.js.
    const { runtimeStarter } = await vi.importActual<{
      runtimeStarter: (engineUrl: string) => typeof startRuntime;
    }>("../src/engine/program");
    startRuntime = runtimeStarter("/engine.wasm");
  });

  test("compiles the engine once, and each program keeps its own functions", async () => {
    run = program("first");
    const first = await startRuntime();
    run = program("second");
    const second = await startRuntime();
    expect(first.loadRuleSet("")).toBe("first");
    expect(first.evaluate("")).toBe("first");
    expect(second.loadRuleSet("")).toBe("second");
    expect(second.evaluate("")).toBe("second");
    expect(compile).toHaveBeenCalledOnce();
    expect(requested).toEqual(["/engine.wasm"]);
  });

  test("at the same time as another one does not mix them up", async () => {
    const names = ["first", "second"];
    run = () => program(names.shift() ?? "")();
    const [first, second] = await Promise.all([startRuntime(), startRuntime()]);
    expect(first.evaluate("")).toBe("first");
    expect(second.evaluate("")).toBe("second");
    expect(compile).toHaveBeenCalledOnce();
  });

  test("that fails does not take the functions of the program before", async () => {
    run = program("first");
    await startRuntime();
    run = () => {
      throw new Error("trap");
    };
    await expect(startRuntime()).rejects.toThrow("trap");
    // One that ends without a word has no functions to call.
    run = () => {};
    expect(await startRuntime()).toStrictEqual({ loadRuleSet: undefined, evaluate: undefined });
  });

  test("downloads the engine again after a failed download", async () => {
    answers["/engine.wasm"] = [status(503), () => new Response("")];
    run = program("first");
    expect((await failure(startRuntime)).kind).toBe("retry");
    expect((await startRuntime()).evaluate("")).toBe("first");
  });

  test.each([
    ["is gone", "reload", () => (answers["/engine.wasm"] = [status(404)])],
    [
      "does not compile",
      "bug",
      () => compile.mockRejectedValueOnce(new WebAssembly.CompileError("bad")),
    ],
  ])("whose file %s: %s", async (_, kind, change) => {
    change();
    expect((await failure(startRuntime)).kind).toBe(kind);
  });
});
