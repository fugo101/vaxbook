import { readdirSync, readFileSync } from "node:fs";
import type { EngineInput } from "../src/engine/engine";
import type { GuestProfile } from "../src/guest";

// A file of its own: engine-module.ts needs the web build, and the unit tests run
// without one.

export interface Golden {
  file: string;
  ruleset: string;
  input: unknown;
  output: unknown;
}

const testdata = new URL("../../../engine/testdata/", import.meta.url);

/** Every case of engine/testdata/golden. */
export function readGoldens() {
  const files = readdirSync(new URL("golden", testdata)).filter((file) => file.endsWith(".json"));
  return files.map((file): Golden => ({
    file,
    ...JSON.parse(readFileSync(new URL(`golden/${file}`, testdata), "utf8")),
  }));
}

/** A snapshot of engine/testdata/rulesets, as text. */
export const readRuleSet = (name: string) =>
  readFileSync(new URL(`rulesets/${name}.json`, testdata), "utf8");

/**
 * The input of a golden as a guest would have stored it, and the same input with
 * the members filled in that every stored profile has. No engine result depends
 * on those.
 */
export function asStored({ input }: Golden): { profile: GuestProfile; filled: EngineInput } {
  // Parsed again for the types: a golden is not typed.
  const {
    today,
    profile,
    doses,
    declarations = [],
    suspensions = [],
  } = JSON.parse(JSON.stringify(input));
  const { pregnancy, ...person } = profile;
  const filled = {
    historyStatus: "finished",
    historyStatusAt: today,
    ...person,
    ...(pregnancy ? { pregnancy: { setAt: today, ...pregnancy } } : {}),
  };
  return {
    profile: {
      ...filled,
      id: "0198c5a0-0000-7000-8000-000000000001",
      nickname: "Bé Na",
      is_self: false,
      doses: doses.map((dose: object) => ({
        ...dose,
        place: "Trạm y tế phường",
        lot: "A1B2",
        note: "Sốt nhẹ",
      })),
      declarations,
    },
    filled: { today, profile: filled, doses, declarations, suspensions },
  };
}
