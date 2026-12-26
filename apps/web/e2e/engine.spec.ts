import { expect, type Page, test } from "@playwright/test";
import { toInput } from "../src/advice/input";
import type { components } from "../src/contracts/openapi.gen";
import type { Input, Output, Snapshot } from "../src/contracts/ruleset.gen";
import type { EngineInput } from "../src/engine/engine";
import type { EngineError, EngineErrorKind, InputProblem } from "../src/engine/errors";
import type { GuestDose, GuestProfile } from "../src/guest";
import {
  type BirthDate,
  checkBirthDate,
  checkDoseDate,
  checkDueDate,
  type DoseDate,
} from "../src/guest/date";
import {
  currentRuleSet,
  engineFile,
  type EngineModule,
  engineModule,
  serveRuleSet,
} from "./engine-module";
import { asStored, readGoldens, readRuleSet } from "./goldens";

// The acceptance criteria of issue #140: the engine module as the web build
// ships it, served by the real binary under its CSP.

/** Loads the engine in the page: its rule set version, or the kind of its EngineError. */
const load = (page: Page) =>
  page.evaluate(async (path) => {
    const module: EngineModule = await import(path);
    return module.loadEngine("2026-01-01").then(
      (engine) => ({ version: engine.ruleSetVersion }),
      (error: EngineError) => ({ error: error.name, kind: error.kind }),
    );
  }, engineModule);

/** What the loaded engine tells beside its results. */
const describeEngine = (page: Page) =>
  page.evaluate(async (path) => {
    const module: EngineModule = await import(path);
    const { ruleSetVersion, snapshot, suspensions } = await module.loadEngine("2026-01-01");
    return { ruleSetVersion, snapshot, suspensions };
  }, engineModule);

type Result =
  | { output: Output }
  | { output?: undefined; error: string; kind: EngineErrorKind; problems: InputProblem[] };

/** Evaluates an input with the loaded engine: its output, or its EngineError. */
const evaluate = (page: Page, input: Input) =>
  page.evaluate(
    async ([path, text]): Promise<Result> => {
      const module: EngineModule = await import(path);
      const engine = await module.loadEngine("2026-01-01");
      const parsed: EngineInput = { suspensions: engine.suspensions, ...JSON.parse(text) };
      const evaluated = Promise.resolve(parsed).then((given) => engine.evaluate(given));
      return evaluated.then(
        (output) => ({ output }),
        // By its name: the class is no export of the build.
        (error: EngineError) => {
          if (error.name !== "EngineError") throw error;
          return { error: error.name, kind: error.kind, problems: error.problems };
        },
      );
    },
    [engineModule, JSON.stringify(input)] as const,
  );

const input: Input = { today: "2026-01-01", profile: { birth: { precision: "none" } }, doses: [] };

/** The engine works: it loads, and it assesses an input. */
async function expectWorking(page: Page) {
  const loaded = await load(page);
  expect(loaded).toEqual({ version: expect.any(String) });
  expect(await evaluate(page, input)).toMatchObject({ output: { today: "2026-01-01" } });
}

test("every golden case gives exactly the golden output, also from a stored profile", async ({
  page,
}) => {
  const cases = readGoldens();
  expect(cases.length).toBeGreaterThan(200);

  const outputs: Record<string, string> = {};
  const fromStored: Record<string, string> = {};
  // One page load per rule set: a page keeps the engine it has loaded.
  for (const [ruleSet, group = []] of Object.entries(Object.groupBy(cases, (c) => c.ruleset))) {
    const snapshot = readRuleSet(ruleSet);
    const parsed: Snapshot = JSON.parse(snapshot);
    await serveRuleSet(page, parsed.version, snapshot);
    await page.goto("/");
    const stored = group.map((golden) => {
      const { profile, filled } = asStored(golden);
      const engine = { snapshot: parsed, suspensions: filled.suspensions };
      return toInput(profile, engine, filled.today).input;
    });
    const inputs = [...group.map((golden) => golden.input), ...stored];
    const results = await page.evaluate(
      async ({ path, texts }) => {
        const module: EngineModule = await import(path);
        const engine = await module.loadEngine("2026-01-01");
        return texts.map((text) => JSON.stringify(engine.evaluate(JSON.parse(text))));
      },
      { path: engineModule, texts: inputs.map((each) => JSON.stringify(each)) },
    );
    for (const [i, { file }] of group.entries()) {
      outputs[file] = results[i] ?? "";
      fromStored[file] = results[group.length + i] ?? "";
    }
    await page.unrouteAll();
  }

  const want = Object.fromEntries(cases.map(({ file, output }) => [file, JSON.stringify(output)]));
  expect(outputs).toEqual(want);
  expect(fromStored).toEqual(want);
});

// The guest forms check a birth date without the engine (SAD §6.3). The check runs
// here, as it is no export of the build, and the engine in the page.
test("the date check of the guest forms gives the verdicts of the engine", async ({ page }) => {
  const today = "2026-03-01";
  const table: Record<Exclude<BirthDate["precision"], "none">, Record<string, string>> = {
    day: {
      "2026-02-28": "accepted",
      "2026-03-01": "accepted",
      "2026-03-02": "DATE_IN_FUTURE",
      "2025-12-31": "accepted",
      "2024-02-29": "accepted",
      "2000-02-29": "accepted",
      "1900-02-28": "accepted",
      "1900-02-29": "INVALID_DATE",
      "2025-02-29": "INVALID_DATE",
      "2020-02-31": "INVALID_DATE",
      "2020-04-31": "INVALID_DATE",
      "2020-13-01": "INVALID_DATE",
      "2020-00-10": "INVALID_DATE",
      "2020-01-00": "INVALID_DATE",
      "2020-01-32": "INVALID_DATE",
      "2020-1a-01": "INVALID_DATE",
      "0000-01-01": "INVALID_DATE",
      "1899-12-31": "OUT_OF_RANGE",
      "1899-02-29": "INVALID_DATE",
      "1900-01-01": "accepted",
      "2199-12-31": "DATE_IN_FUTURE",
      "2200-01-01": "OUT_OF_RANGE",
    },
    month: {
      "2026-02": "accepted",
      "2026-03": "accepted",
      "2026-04": "DATE_IN_FUTURE",
      "2025-12": "accepted",
      "2020-00": "INVALID_DATE",
      "2020-13": "INVALID_DATE",
      "1899-12": "OUT_OF_RANGE",
      "1900-01": "accepted",
      "2199-12": "DATE_IN_FUTURE",
      "2200-01": "OUT_OF_RANGE",
    },
    year: {
      "2025": "accepted",
      "2026": "accepted",
      "2027": "DATE_IN_FUTURE",
      "0000": "INVALID_DATE",
      "0024": "OUT_OF_RANGE",
      "1899": "OUT_OF_RANGE",
      "1900": "accepted",
      "2199": "DATE_IN_FUTURE",
      "2200": "OUT_OF_RANGE",
      "20200": "INVALID_DATE",
      "20x0": "INVALID_DATE",
    },
  };
  const births = (["day", "month", "year"] as const).flatMap((precision) =>
    Object.keys(table[precision]).map((value) => ({ precision, value })),
  );

  const byForm = births.map(({ precision, value }) => {
    const [year = "", month = "", day = ""] = value.split("-");
    const checked = checkBirthDate(precision, { year, month, day }, today);
    if ("error" in checked) return checked.error;
    // Accepted as the very value that the engine is given below.
    expect(checked.birth).toEqual({ precision, value });
    return "accepted";
  });

  await page.goto("/");
  await expectWorking(page);
  const byEngine: string[] = [];
  for (const birth of births) {
    // oxlint-disable-next-line no-await-in-loop -- one at a time
    const result = await evaluate(page, { today, profile: { birth }, doses: [] });
    byEngine.push(
      "output" in result
        ? "accepted"
        : result.problems.map(({ code, path }) => `${code} ${path}`).join(),
    );
  }

  const want = births.map(({ precision, value }) => table[precision][value] ?? "");
  expect(byForm).toEqual(want);
  expect(byEngine).toEqual(
    want.map((code) => (code === "accepted" ? code : `${code} /profile/birth/value`)),
  );
});

/** The codes of the engine for a date it cannot use. */
const dateCodes = new Set(["DATE_BEFORE_BIRTH", "DATE_IN_FUTURE", "INVALID_DATE", "OUT_OF_RANGE"]);

/** The precision of a date written in one of the three stored forms. */
const precisionOf = (value: string) =>
  value.length === 10 ? "day" : value.length === 7 ? "month" : "year";

// The check of a dose date too, which also compares with the birth date. The
// engine reports a refused date as a reason of the record, not as a problem.
test("the date check of a dose gives the verdicts of the engine", async ({ page }) => {
  // Today, the birth date, the dose date and the verdict. The length of a date
  // says its precision; "" is a birth date not entered, or a date not remembered.
  const cases = [
    ["2026-03-01", "2025-05-03", "2025-05-02", "DATE_BEFORE_BIRTH"],
    ["2026-03-01", "2025-05-03", "2025-05-03", "accepted"],
    ["2026-03-01", "2025-05-03", "2025-04", "DATE_BEFORE_BIRTH"],
    ["2026-03-01", "2025-05-03", "2025-05", "accepted"],
    ["2026-03-01", "2025-05-03", "2024", "DATE_BEFORE_BIRTH"],
    ["2026-03-01", "2025-05-03", "2025", "accepted"],
    ["2026-03-01", "2025-05-03", "", "accepted"],
    ["2026-03-01", "2025-05-03", "2026-03-01", "accepted"],
    ["2026-03-01", "2025-05-03", "2026-03-02", "DATE_IN_FUTURE"],
    ["2026-03-01", "2025-05-03", "2026-03", "accepted"],
    ["2026-03-01", "2025-05-03", "2026-04", "DATE_IN_FUTURE"],
    ["2026-03-01", "2025-05-03", "2026", "accepted"],
    ["2026-03-01", "2025-05-03", "2027", "DATE_IN_FUTURE"],
    ["2026-03-01", "2025-05-03", "2025-02-29", "INVALID_DATE"],
    ["2026-03-01", "2025-05-03", "1899", "OUT_OF_RANGE"],
    ["2026-03-01", "2025-05-03", "2200-01", "OUT_OF_RANGE"],
    ["2026-03-01", "2025-05", "2025-04-30", "DATE_BEFORE_BIRTH"],
    ["2026-03-01", "2025-05", "2025-05-01", "accepted"],
    ["2026-03-01", "2025-05", "2025-04", "DATE_BEFORE_BIRTH"],
    ["2026-03-01", "2025-05", "2025-05", "accepted"],
    ["2026-03-01", "2025-05", "2024", "DATE_BEFORE_BIRTH"],
    ["2026-03-01", "2025-05", "2025", "accepted"],
    ["2026-03-01", "2025", "2024-12-31", "DATE_BEFORE_BIRTH"],
    ["2026-03-01", "2025", "2025-01-01", "accepted"],
    ["2026-03-01", "2025", "2024-12", "DATE_BEFORE_BIRTH"],
    ["2026-03-01", "2025", "2025-01", "accepted"],
    ["2026-03-01", "2025", "2024", "DATE_BEFORE_BIRTH"],
    ["2026-03-01", "2025", "2025", "accepted"],
    ["2026-03-01", "", "1900-01-01", "accepted"],
    ["2026-03-01", "", "2026-03-02", "DATE_IN_FUTURE"],
    ["2025-12-31", "2025-05-03", "2025-12-31", "accepted"],
    ["2025-12-31", "2025-05-03", "2026-01-01", "DATE_IN_FUTURE"],
    ["2025-12-31", "2025-05-03", "2026-01", "DATE_IN_FUTURE"],
    ["2025-12-31", "2025-05-03", "2026", "DATE_IN_FUTURE"],
  ] as const;
  const snapshot = readRuleSet("illustrative-vn");
  const { version }: { version: string } = JSON.parse(snapshot);
  await serveRuleSet(page, version, snapshot);
  await page.goto("/");

  const byForm: string[] = [];
  const byEngine: string[] = [];
  for (const [today, born, value] of cases) {
    const birth: BirthDate = born
      ? { precision: precisionOf(born), value: born }
      : { precision: "none" };
    const precision = value ? precisionOf(value) : "unknown";
    const [year = "", month = "", day = ""] = value.split("-");
    const checked = checkDoseDate(precision, { year, month, day }, birth, today);
    const date: DoseDate = value ? { precision, value } : { precision };
    // Accepted as the very date that the engine is given.
    if ("date" in checked) expect(checked.date).toEqual(date);
    byForm.push("error" in checked ? checked.error : "accepted");

    // Measles has no maximum age, so no case is past it, which would hide the reason.
    // oxlint-disable-next-line no-await-in-loop -- one at a time
    const result = await evaluate(page, {
      today,
      profile: { birth },
      doses: [{ id: "d1", diseases: ["measles"], date }],
    });
    const measles = result.output?.assessments.find(({ disease }) => disease === "measles");
    const refused = measles?.reasons?.filter(({ code }) => dateCodes.has(code)) ?? [];
    byEngine.push(
      measles ? refused.map(({ code }) => code).join() || "accepted" : JSON.stringify(result),
    );
  }

  const want = cases.map(([, , , verdict]) => verdict);
  expect(byForm).toEqual(want);
  expect(byEngine).toEqual(want);
});

// A guest's pregnancy status goes to the engine as it is stored (SAD §6.3).
test("the engine accepts a profile with each stored pregnancy status", async ({ page }) => {
  const today = "2026-03-01";
  // The last day that the form takes.
  expect(checkDueDate({ day: "1", month: "1", year: "2027" }, today)).toEqual({
    dueDate: "2027-01-01",
  });
  const statuses: components["schemas"]["Pregnancy"][] = [
    { status: "pregnant", dueDate: "2026-03-02", setAt: today },
    { status: "pregnant", dueDate: "2027-01-01", setAt: today },
    // The due date has passed. The status stays until the user changes it.
    { status: "pregnant", dueDate: "2025-06-30", setAt: "2025-01-01" },
    { status: "planning", setAt: "2025-01-01" },
  ];
  const snapshot = readRuleSet("illustrative-vn");
  const { version }: { version: string } = JSON.parse(snapshot);
  await serveRuleSet(page, version, snapshot);
  await page.goto("/");

  for (const pregnancy of statuses) {
    const profile: Input["profile"] = {
      birth: { precision: "day", value: "1995-05-20" },
      sex: "female",
      pregnancy,
    };
    // oxlint-disable-next-line no-await-in-loop -- one at a time
    const result = await evaluate(page, { today, profile, doses: [] });
    expect(result, JSON.stringify(pregnancy)).toMatchObject({ output: { today } });
  }
});

test.describe("a stored profile", () => {
  const today = "2026-03-01";
  const pertussis: GuestDose = {
    id: "0198c5a0-0000-7000-8000-00000000000a",
    diseases: ["pertussis"],
    date: { precision: "day", value: "2025-07-05" },
  };

  test.beforeEach(async ({ page }) => {
    const snapshot = readRuleSet("illustrative-vn");
    const { version }: Snapshot = JSON.parse(snapshot);
    await serveRuleSet(page, version, snapshot);
    await page.goto("/");
  });

  /** The results for a child with this dose, or without one, and what toInput left out. */
  async function advise(page: Page, dose?: GuestDose) {
    const profile: GuestProfile = {
      id: "0198c5a0-0000-7000-8000-000000000001",
      nickname: "Bé Na",
      is_self: false,
      birth: { precision: "day", value: "2025-05-03" },
      historyStatus: "finished",
      historyStatusAt: today,
      doses: dose ? [dose] : [],
      declarations: [],
    };
    const given = toInput(profile, await describeEngine(page), today);
    const result = await evaluate(page, given.input);
    return { assessments: result.output?.assessments, leftOut: given.leftOut };
  }

  test("a disease that the rule set does not have changes no result", async ({ page }) => {
    const known = await advise(page, pertussis);
    const none = await advise(page);
    expect(known).toEqual({ assessments: expect.any(Array), leftOut: false });
    expect(none).toEqual({ assessments: expect.any(Array), leftOut: false });
    expect(known.assessments).not.toEqual(none.assessments);

    const both = { ...pertussis, diseases: ["gone", "pertussis"], doseNumbers: { gone: 4 } };
    expect(await advise(page, both)).toEqual({ ...known, leftOut: true });
    expect(await advise(page, { ...both, diseases: ["gone"] })).toEqual({
      ...none,
      leftOut: true,
    });
  });

  test("a dose with every text of its form is not refused", async ({ page }) => {
    const texts = { place: "Trạm y tế", lot: "A1B2", note: "Sốt nhẹ" };
    // Half of a surrogate pair, as a cut-off emoji leaves it.
    const advice = await advise(page, { ...pertussis, ...texts, freeProduct: "Vắc xin \ud83d" });
    expect(advice).toEqual({ assessments: expect.any(Array), leftOut: false });
  });
});

test("a new day gets its own rule set, and the engine of the day before keeps the old one", async ({
  page,
}) => {
  const engineRequests: string[] = [];
  page.on("request", (request) => {
    if (request.url().endsWith(".wasm")) engineRequests.push(request.url());
  });
  const versions: string[] = [];
  /** Serves a rule set, and tells what a load for this day and the kept engines then say. */
  async function loadFor(day: string, ruleSet: string) {
    const snapshot = readRuleSet(ruleSet);
    const { version }: Snapshot = JSON.parse(snapshot);
    versions.push(version);
    await serveRuleSet(page, version, snapshot);
    const seen = await page.evaluate(
      async ({ path, today, given }) => {
        const module: EngineModule = await import(path);
        const before = module.keptEngine();
        const engine = await module.loadEngine(today);
        return [before, engine, module.keptEngine()].map(
          (each) =>
            each && [
              each.day,
              each.evaluate({ ...given, suspensions: each.suspensions }).ruleSetVersion,
            ],
        );
      },
      { path: engineModule, today: day, given: input },
    );
    await page.unrouteAll();
    return seen;
  }

  await page.goto("/");
  const first = await loadFor("2026-01-01", "minimal-single");
  const second = await loadFor("2026-01-02", "illustrative-vn");
  const [old, current] = versions;
  expect(old).not.toBe(current);
  expect(first).toEqual([undefined, ["2026-01-01", old], ["2026-01-01", old]]);
  expect(second).toEqual([
    ["2026-01-01", old],
    ["2026-01-02", current],
    ["2026-01-02", current],
  ]);
  expect(engineRequests).toHaveLength(1);
});

const ofTheEngine = (path: string) => /engine|rule|\/api\//.test(path);

test("the home page downloads neither the engine nor the rule set", async ({ page }) => {
  const requested: string[] = [];
  page.on("request", (request) => requested.push(new URL(request.url()).pathname));
  await page.goto("/");
  await expect(page.getByRole("heading", { level: 1, name: "VaxBook" })).toBeVisible();
  await page.waitForLoadState("networkidle");
  expect(requested).toContain("/");
  expect(requested.filter(ofTheEngine)).toEqual([]);

  // The filter does match what a load downloads.
  await expectWorking(page);
  expect(requested.filter(ofTheEngine)).toEqual(
    expect.arrayContaining([
      engineModule,
      engineFile,
      currentRuleSet,
      expect.stringMatching(/^\/rules\//),
    ]),
  );
});

test.describe("a failure gives no result, says what to do, and allows another try", () => {
  test.beforeEach(async ({ page }) => {
    await page.goto("/");
  });

  for (const [name, path] of Object.entries({
    "the rule set": currentRuleSet,
    "the snapshot": "/rules/*.json",
    "the engine": engineFile,
  })) {
    test(`no network for ${name}`, async ({ page }) => {
      await page.route(path, (route) => route.abort("internetdisconnected"));
      expect(await load(page)).toEqual({ error: "EngineError", kind: "retry" });
      await page.unrouteAll();
      await expectWorking(page);
    });

    test(`a server error for ${name}`, async ({ page }) => {
      await page.route(path, (route) => route.fulfill({ status: 503 }));
      expect(await load(page)).toEqual({ error: "EngineError", kind: "retry" });
      await page.unrouteAll();
      await expectWorking(page);
    });
  }

  test("a snapshot from a newer engine", async ({ page }) => {
    const snapshot = JSON.parse(readRuleSet("minimal-single"));
    await serveRuleSet(page, "newer", JSON.stringify({ ...snapshot, addedLater: true }));
    expect(await load(page)).toEqual({ error: "EngineError", kind: "reload" });
    await page.unrouteAll();
    await expectWorking(page);
  });

  test("a suspension from a newer server", async ({ page }) => {
    const snapshot = readRuleSet("minimal-single");
    const { version }: { version: string } = JSON.parse(snapshot);
    for (const newer of [
      { kind: "addedLater", id: "a" },
      { kind: "disease", id: "a", addedLater: true },
    ]) {
      await serveRuleSet(page, version, snapshot, [newer]);
      expect(await load(page)).toEqual({ error: "EngineError", kind: "reload" });
      await page.unrouteAll();
    }
    await expectWorking(page);
  });

  test("an engine file that is not WebAssembly", async ({ page }) => {
    await page.route(engineFile, (route) =>
      route.fulfill({ contentType: "application/wasm", body: "not WebAssembly" }),
    );
    expect(await load(page)).toEqual({ error: "EngineError", kind: "bug" });
  });

  test("an engine file that a release has replaced", async ({ page }) => {
    await page.route(engineFile, (route) => route.fulfill({ status: 404 }));
    expect(await load(page)).toEqual({ error: "EngineError", kind: "reload" });
  });

  test("a rule set that changes during the load", async ({ page }) => {
    // The server has dropped the first version by the time it is asked for.
    await page.route(
      currentRuleSet,
      (route) =>
        route.fulfill({
          json: { version: "old", checksum: "", url: "/rules/old.json", suspensions: [] },
        }),
      { times: 1 },
    );
    const missed = page.waitForResponse("/rules/old.json");
    await expectWorking(page);
    expect((await missed).status()).toBe(404);
    const { ruleSetVersion, snapshot } = await describeEngine(page);
    expect(ruleSetVersion).not.toBe("old");
    expect(snapshot.version).toBe(ruleSetVersion);
  });

  test("an input that the engine refuses", async ({ page }) => {
    const refused: Input = {
      ...input,
      profile: { birth: { precision: "day", value: "2027-01-01" } },
    };
    expect(await evaluate(page, refused)).toEqual({
      error: "EngineError",
      kind: "input",
      problems: [expect.objectContaining({ code: "DATE_IN_FUTURE", path: "/profile/birth/value" })],
    });
    await expectWorking(page);
  });

  test("a Go program that has ended", async ({ page }) => {
    // wasm_exec.js marks a program that has ended this way.
    await page.evaluate(async (path) => {
      await import(path);
      const { prototype } = Reflect.get(globalThis, "Go");
      const { run } = prototype;
      prototype.run = function (instance: WebAssembly.Instance) {
        Reflect.set(globalThis, "endProgram", () => (this.exited = true));
        return run.call(this, instance);
      };
    }, engineModule);
    await expectWorking(page);
    await page.evaluate(() => Reflect.get(globalThis, "endProgram")());
    expect(await evaluate(page, input)).toEqual({
      error: "EngineError",
      kind: "bug",
      problems: [],
    });
    await expectWorking(page);
  });

  test("a browser without WebAssembly", async ({ page }) => {
    await page.evaluate(() => Reflect.deleteProperty(globalThis, "WebAssembly"));
    expect(await load(page)).toEqual({ error: "EngineError", kind: "bug" });
  });
});

for (const accepts of ["br", "gzip"]) {
  test(`the engine runs for a browser that accepts ${accepts}`, async ({ page, request }) => {
    await page.goto("/");
    await page.setExtraHTTPHeaders({ "Accept-Encoding": accepts });
    const response = page.waitForResponse(engineFile);
    await expectWorking(page);
    const headers = await (await response).allHeaders();
    expect(headers["content-type"]).toBe("application/wasm");
    expect(headers["content-encoding"]).toBe(accepts === "br" ? "br" : undefined);
    expect(headers.vary).toBe("Accept-Encoding");

    expect((await request.get(`${engineFile}.br`)).status()).toBe(404);
  });
}
