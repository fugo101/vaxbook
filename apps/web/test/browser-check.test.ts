import { readFileSync } from "node:fs";
import { runInNewContext } from "node:vm";
import { describe, expect, test } from "vitest";

const script = readFileSync(new URL("../public/browser-check.js", import.meta.url), "utf8");

// Runs the shipped file against a stand-in page that has only what the script
// may touch, and reports what a visitor would be left with.
function visitWith(browser: { CSS?: object; CSSPropertyRule?: object }) {
  const page = { appRoot: true, message: false };
  const elements: Record<string, object> = {
    root: { parentNode: { removeChild: () => (page.appRoot = false) } },
    unsupported: { removeAttribute: (name: string) => (page.message = name === "hidden") },
  };
  runInNewContext(script, {
    window: browser,
    document: { getElementById: (id: string) => elements[id] ?? null },
  });
  return page;
}

const cssWithColorMix = {
  supports: (property: string, value: string) =>
    property === "color" && value.startsWith("color-mix("),
};
const cssWithoutColorMix = { supports: () => false };

const app = { appRoot: true, message: false };
const message = { appRoot: false, message: true };

describe("browser floor", () => {
  test("a browser at the floor keeps the app", () => {
    expect(visitWith({ CSS: cssWithColorMix, CSSPropertyRule: {} })).toEqual(app);
  });

  test("Chrome 110 (no color-mix) gets the message", () => {
    expect(visitWith({ CSS: cssWithoutColorMix, CSSPropertyRule: {} })).toEqual(message);
  });

  test("Safari 16.3 and Firefox 127 (no @property) get the message", () => {
    expect(visitWith({ CSS: cssWithColorMix })).toEqual(message);
  });

  test("a browser without CSS.supports gets the message", () => {
    expect(visitWith({})).toEqual(message);
    expect(visitWith({ CSS: {} })).toEqual(message);
  });
});
