import { afterEach, beforeEach, describe, expect, test, vi } from "vitest";
import { type EngineInput, engineLoader, type Runtime } from "../src/engine/engine";
import { EngineError } from "../src/engine/errors";

// The logic that needs no browser. e2e/engine.spec.ts runs the built module with
// the real engine.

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

const current = (version: string) => () =>
  Response.json({ version, checksum: "", url: `/rules/${version}.json`, suspensions });
/** The current rule set with something else in place of its suspensions. */
const withSuspensions = (other?: unknown) => () =>
  Response.json({ version: "v1", checksum: "", url: "/rules/v1.json", suspensions: other });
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

/** An evaluate that works while the engine loads, which calls it once, and then does as told. */
const onceLoaded = (evaluate: Runtime["evaluate"]) =>
  vi.fn<Runtime["evaluate"]>(evaluate).mockImplementationOnce(working.evaluate);

/** The EngineError that run throws or rejects with. */
async function failure(run: () => unknown) {
  const error = await (async () => run())().catch((cause: unknown) => cause);
  if (error instanceof EngineError) return error;
  throw new Error("no EngineError", { cause: error });
}

describe("a load", () => {
  test("gives the rule set to the engine and to the caller, who also gets its suspensions", async () => {
    const loadRuleSet = vi.fn<Runtime["loadRuleSet"]>(working.loadRuleSet);
    const engine = await engineLoader(runtime({ loadRuleSet }))();
    expect(loadRuleSet).toHaveBeenCalledExactlyOnceWith(ruleSet("v1"));
    expect(engine.ruleSetVersion).toBe("v1");
    expect(engine.snapshot).toEqual({ version: "v1", diseases: [], series: [] });
    expect(engine.suspensions).toEqual(suspensions);
  });

  test("is shared by calls at the same time and by later ones", async () => {
    const start = runtime();
    const loadEngine = engineLoader(start);
    const [a, b] = await Promise.all([loadEngine(), loadEngine()]);
    expect(b).toBe(a);
    expect(await loadEngine()).toBe(a);
    expect(start).toHaveBeenCalledOnce();
    expect(requested).toEqual(["/api/v1/ruleset/current", "/rules/v1.json"]);
  });

  test("starts over after a failure, which every waiting call gets", async () => {
    answers["/api/v1/ruleset/current"] = [status(503), current("v1")];
    const loadEngine = engineLoader(runtime());
    const [a, b] = await Promise.all([failure(loadEngine), failure(loadEngine)]);
    expect(a.kind).toBe("retry");
    expect(b).toBe(a);
    expect((await loadEngine()).ruleSetVersion).toBe("v1");
  });

  test("asks for the current version once more when the snapshot is gone", async () => {
    answers["/api/v1/ruleset/current"] = [current("v0"), current("v1")];
    const engine = await engineLoader(runtime())();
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
    expect((await failure(engineLoader(runtime()))).kind).toBe("retry");
    // Two rounds at most.
    expect(requested.length).toBeLessThanOrEqual(4);
  });

  test.each([
    ["decode", "reload"],
    ["ruleset", "reload"],
    ["internal", "bug"],
  ])("the engine answers %s to the snapshot: %s", async (reason, kind) => {
    const loadRuleSet = () => JSON.stringify({ error: { kind: reason, message: "because" } });
    const error = await failure(engineLoader(runtime({ loadRuleSet })));
    expect(error.kind).toBe(kind);
    expect(error.message).toContain("because");
  });

  test.each([
    ["no list", undefined],
    ["null", null],
  ])("%s of suspensions: reload, and no engine without them", async (_, other) => {
    answers["/api/v1/ruleset/current"] = [withSuspensions(other)];
    expect((await failure(engineLoader(runtime()))).kind).toBe("reload");
  });

  test.each([
    ["decode", "reload"],
    ["input", "reload"],
    ["internal", "bug"],
  ])("the engine answers %s to the suspensions: %s", async (reason, kind) => {
    const newer = [{ kind: "product", id: "a" }];
    answers["/api/v1/ruleset/current"] = [withSuspensions(newer)];
    const evaluate = vi.fn<Runtime["evaluate"]>(() => JSON.stringify({ error: { kind: reason } }));
    expect((await failure(engineLoader(runtime({ evaluate })))).kind).toBe(kind);
    expect(JSON.parse(evaluate.mock.calls[0]?.[0] ?? "")).toMatchObject({ suspensions: newer });
  });

  test("the engine's own error is kept, and any other is a bug", async () => {
    const known = new EngineError("reload", "gone");
    expect(await failure(engineLoader(() => Promise.reject(known)))).toBe(known);
    const unknown = await failure(engineLoader(() => Promise.reject(new Error("trap"))));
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
      const failed = failure(engineLoader(runtime()));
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
    const engine = await engineLoader(runtime({ evaluate }))();
    evaluate.mockClear();
    expect(engine.evaluate(input)).toEqual(output);
    expect(evaluate).toHaveBeenCalledExactlyOnceWith(JSON.stringify(input));
  });

  test("an input error keeps the engine's problems, and the engine stays", async () => {
    const problems = [{ code: "REQUIRED", path: "/today" }];
    const start = runtime({
      evaluate: onceLoaded(() => JSON.stringify({ error: { kind: "input", problems } })),
    });
    const loadEngine = engineLoader(start);
    const engine = await loadEngine();
    const error = await failure(() => engine.evaluate(input));
    expect(error.kind).toBe("input");
    expect(error.problems).toEqual(problems);
    expect(await loadEngine()).toBe(engine);
  });

  test.each(["decode", "notLoaded", "internal"])("the engine answers %s: a bug", async (reason) => {
    const evaluate = onceLoaded(() => JSON.stringify({ error: { kind: reason } }));
    const engine = await engineLoader(runtime({ evaluate }))();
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
    const loadEngine = engineLoader(start);
    const stopped = await loadEngine();
    expect((await failure(() => stopped.evaluate(input))).kind).toBe("bug");
    const engine = await loadEngine();
    expect(engine.evaluate(input)).toEqual(output);
    // The stopped engine does not take the new one with it.
    await failure(() => stopped.evaluate(input));
    expect(await loadEngine()).toBe(engine);
  });

  // A trap leaves Go's memory in any state, and the program can still answer.
  test("an engine that broke off once is not asked again", async () => {
    const evaluate = onceLoaded(working.evaluate);
    const engine = await engineLoader(runtime({ evaluate }))();
    evaluate.mockImplementationOnce(() => {
      throw new RangeError("Maximum call stack size exceeded");
    });
    expect((await failure(() => engine.evaluate(input))).kind).toBe("bug");
    evaluate.mockClear();
    expect((await failure(() => engine.evaluate(input))).kind).toBe("bug");
    expect(evaluate).not.toHaveBeenCalled();
  });
});
