import { readdirSync } from "node:fs";
import { expect, type Page, test } from "@playwright/test";
import { recordChoices } from "../src/advice/records";
import type { Assessment, Snapshot } from "../src/contracts/ruleset.gen";
import type { EngineInput } from "../src/engine/engine";
import type { DeclarationKind } from "../src/guest";
import { type EngineModule, engineModule, serveRuleSet } from "./engine-module";
import { asStored, readGoldens, readRuleSet } from "./goldens";

// Which records a disease can have (spec F04.6), held against the real engine over
// every rule set and every golden (issue #155).

test.skip(({ viewport }) => viewport?.width === 320, "nothing here has a layout");

const day = "2026-12-26";
const scheduled = ({ scheduling = "scheduled" }: Snapshot["diseases"][number]) =>
  scheduling === "scheduled";

/** Every rule set of the engine's tests. */
const ruleSets = readdirSync(new URL("../../../engine/testdata/rulesets", import.meta.url))
  .filter((file) => file.endsWith(".json"))
  .map((file) => file.slice(0, -".json".length));

async function serveIn(page: Page, snapshot: Snapshot) {
  await page.unrouteAll();
  await serveRuleSet(page, snapshot.version, JSON.stringify(snapshot));
  await page.goto("/");
}

test("“Đã có miễn dịch” is offered exactly when the engine takes it", async ({ page }) => {
  expect(ruleSets.length).toBeGreaterThan(25);
  const snapshots = ruleSets.map((name): Snapshot => JSON.parse(readRuleSet(name)));
  // No rule set there has a booster rule that has ended.
  const over: Snapshot = JSON.parse(readRuleSet("illustrative-boosters"));
  over.version = "ended-booster";
  const tetanus = over.rules?.find(({ disease }) => disease === "tetanus");
  if (!tetanus) throw new Error("illustrative-boosters has no rule for tetanus");
  tetanus.validTo = "2020-01-01";
  snapshots.push(over);

  const offered: Record<string, boolean> = {};
  const taken: Record<string, boolean> = {};
  for (const snapshot of snapshots) {
    const diseases = snapshot.diseases.filter(scheduled).map(({ id }) => id);
    for (const id of diseases) {
      offered[`${snapshot.version} ${id}`] = recordChoices(
        id,
        { doses: [] },
        snapshot,
      ).offered.includes("immune");
    }
    const input: EngineInput = {
      today: day,
      profile: { birth: { precision: "day", value: "2020-01-01" }, historyStatus: "finished" },
      doses: [],
      declarations: diseases.map((disease) => ({ disease, kind: "immune", createdAt: day })),
      suspensions: [],
    };
    // oxlint-disable no-await-in-loop -- one page keeps one engine
    await serveIn(page, snapshot);
    const used = await page.evaluate(
      async ([path, today, given]) => {
        const module: EngineModule = await import(path);
        const { assessments } = (await module.loadEngine(today)).evaluate(given);
        return assessments.map(({ disease, reasons = [] }) => ({
          disease,
          immune: reasons.some(({ code }) => code === "DECLARED_IMMUNE"),
        }));
      },
      [engineModule, day, input] as const,
    );
    // oxlint-enable no-await-in-loop
    for (const { disease, immune } of used) {
      if (diseases.includes(disease)) taken[`${snapshot.version} ${disease}`] = immune;
    }
  }
  expect(offered).toEqual(taken);
  expect(offered).toMatchObject({
    "illustrative-vn-s2 measles": true,
    "illustrative-boosters-s6 tetanus": false,
    "ended-booster tetanus": false,
  });
});

/** One golden, with the records that each of its diseases can have. */
interface Case {
  file: string;
  input: EngineInput;
  diseases: { disease: string; offered: DeclarationKind[] }[];
}

/** The records about the history take these days, and "today". */
const earlier = "2020-01-01";

/** Runs in the page: what does not hold of the records of these cases, and how many it tried. */
async function check([path, today, cases, before]: readonly [string, string, Case[], string]) {
  const module: EngineModule = await import(path);
  const engine = await module.loadEngine(today);
  const wrong: string[] = [];
  const tried: Partial<Record<DeclarationKind, number>> = {};
  for (const { file, input, diseases } of cases) {
    const now = input.today;
    for (const { disease, offered } of diseases) {
      const others = (input.declarations ?? []).filter((record) => record.disease !== disease);
      type Members = { createdAt?: string; until?: string };
      const resultOf = (
        given: EngineInput,
        kind?: DeclarationKind,
        { createdAt = now, until }: Members = {},
      ): Assessment | undefined =>
        engine
          .evaluate({
            ...given,
            declarations: kind
              ? [...others, { disease, kind, createdAt, ...(until ? { until } : {}) }]
              : others,
          })
          .assessments.find((assessment) => assessment.disease === disease);
      const none = JSON.stringify(resultOf(input));
      const { historyStatus: _, ...person } = input.profile;
      for (const kind of offered) {
        const say = (problem: string) => wrong.push(`${file} ${disease} ${kind}: ${problem}`);
        tried[kind] = (tried[kind] ?? 0) + 1;
        if (kind === "unknown") {
          for (const createdAt of [now, before]) {
            const { bucket, nextDose } = resultOf(input, kind, { createdAt }) ?? {};
            if (bucket === "overdue" && (!nextDose || nextDose.due < createdAt)) say(createdAt);
          }
        } else if (kind === "confirmedNotVaccinated") {
          const status = resultOf({
            ...input,
            profile: { ...person, historyStatus: "notVaccinated" },
          });
          if (JSON.stringify(resultOf(input, kind)) !== JSON.stringify(status)) say("differs");
        } else {
          const until = kind === "postponedUntil" ? "2199-12-31" : undefined;
          if (resultOf(input, kind, { until })?.block !== "acknowledged") say("not in its block");
          if (until && JSON.stringify(resultOf(input, kind, { until: now })) !== none) {
            say("differs once it has ended");
          }
        }
      }
    }
  }
  return { wrong, tried };
}

test("each record that is offered does what its line says, over the goldens", async ({ page }) => {
  const goldens = readGoldens();
  expect(goldens.length).toBeGreaterThan(200);
  const tried: Record<string, number> = {};
  for (const [ruleSet, group = []] of Object.entries(Object.groupBy(goldens, (g) => g.ruleset))) {
    const snapshot: Snapshot = JSON.parse(readRuleSet(ruleSet));
    const cases = group.map((golden): Case => {
      const { profile, filled } = asStored(golden);
      return {
        file: golden.file,
        input: filled,
        diseases: snapshot.diseases.map(({ id }) => ({
          disease: id,
          offered: recordChoices(id, profile, snapshot).offered,
        })),
      };
    });
    // oxlint-disable no-await-in-loop -- one page keeps one engine
    await serveIn(page, snapshot);
    const result = await page.evaluate(check, [engineModule, day, cases, earlier] as const);
    // oxlint-enable no-await-in-loop
    expect(result.wrong).toEqual([]);
    for (const [kind, count] of Object.entries(result.tried)) {
      tried[kind] = (tried[kind] ?? 0) + count;
    }
  }
  // None of the checks passes for want of a case.
  expect(Object.keys(tried).toSorted()).toEqual([
    "confirmedNotVaccinated",
    "declined",
    "doctorAdvisedAgainst",
    "immune",
    "postponedUntil",
    "unknown",
  ]);
  expect(Math.min(...Object.values(tried))).toBeGreaterThan(100);
});
