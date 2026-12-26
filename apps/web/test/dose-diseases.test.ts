import { describe, expect, test } from "vitest";
import { changeDisease, doseDiseases, initialDiseaseChanges } from "../src/app/pages/dose-diseases";
import type { VaccineChoice } from "../src/app/pages/vaccine-choice";
import type { Product } from "../src/contracts/ruleset.gen";
import type { GuestDose } from "../src/guest";

const products: Product[] = [
  { id: "a", name: "A", diseases: ["measles", "mumps"], live: true },
  { id: "b", name: "B", diseases: ["mumps", "rubella"], live: true },
  { id: "c", name: "C", diseases: ["measles", "hpv"], live: false },
  { id: "old", name: "Old", diseases: ["measles", "mumps"], live: true, retired: true },
];

const product = (id: string): VaccineChoice => ({ kind: "product", id });
const a = product("a");
const b = product("b");
const c = product("c");
const old = product("old");
const none: VaccineChoice = { kind: "none" };
const typed: VaccineChoice = { kind: "typed" };

const stored: GuestDose = {
  id: "dose",
  date: { precision: "unknown" },
  diseases: ["measles", "pertussis"],
  product: "a",
};

const chosen = (choice: VaccineChoice, changes = initialDiseaseChanges(undefined, products)) =>
  doseDiseases(undefined, products, choice, changes);

describe("diseases of a new dose", () => {
  test("switching from A to B replaces the diseases supplied by A", () => {
    expect(chosen(a)).toEqual(["measles", "mumps"]);
    expect(chosen(b)).toEqual(["mumps", "rubella"]);
  });

  test("switching from A to no vaccine or a typed name clears the diseases supplied by A", () => {
    expect(chosen(a)).toEqual(["measles", "mumps"]);
    expect(chosen(none)).toEqual([]);
    expect(chosen(typed)).toEqual([]);
  });

  test("a hand tick survives every choice, including when the product also lists the disease", () => {
    const ticked = changeDisease(initialDiseaseChanges(undefined, products), b, "measles", true);
    expect(chosen(a, ticked)).toEqual(["measles", "mumps"]);
    expect(chosen(b, ticked)).toEqual(["mumps", "rubella", "measles"]);
    expect(chosen(none, ticked)).toEqual(["measles"]);
    expect(chosen(typed, ticked)).toEqual(["measles"]);
  });

  test("an untick under A stays under A after choosing B and returning, until ticked again", () => {
    const unticked = changeDisease(initialDiseaseChanges(undefined, products), a, "mumps", false);
    expect(chosen(a, unticked)).toEqual(["measles"]);
    expect(chosen(b, unticked)).toEqual(["mumps", "rubella"]);
    expect(chosen(a, unticked)).toEqual(["measles"]);
    const ticked = changeDisease(unticked, a, "mumps", true);
    expect(chosen(a, ticked)).toEqual(["measles", "mumps"]);
    expect(chosen(none, ticked)).toEqual(["mumps"]);
  });

  test("passing over products does not collect their diseases", () => {
    const ticked = changeDisease(initialDiseaseChanges(undefined, products), none, "tetanus", true);
    expect(chosen(a, ticked)).toEqual(["measles", "mumps", "tetanus"]);
    expect(chosen(b, ticked)).toEqual(["mumps", "rubella", "tetanus"]);
    expect(chosen(c, ticked)).toEqual(["measles", "hpv", "tetanus"]);
    expect(chosen(typed, ticked)).toEqual(["tetanus"]);
  });

  test("unticking a hand-ticked disease removes it from other choices unless the product lists it", () => {
    const ticked = changeDisease(initialDiseaseChanges(undefined, products), none, "mumps", true);
    const unticked = changeDisease(ticked, a, "mumps", false);
    expect(chosen(a, unticked)).toEqual(["measles"]);
    expect(chosen(b, unticked)).toEqual(["mumps", "rubella"]);
    expect(chosen(none, unticked)).toEqual([]);
  });
});

describe("diseases of a stored dose", () => {
  test("opens with its own diseases and restores them under a typed name, none, or back on its product", () => {
    const changes = initialDiseaseChanges(stored, products);
    expect(doseDiseases(stored, products, a, changes)).toEqual(["measles", "pertussis"]);
    expect(doseDiseases(stored, products, typed, changes)).toEqual(["measles", "pertussis"]);
    expect(doseDiseases(stored, products, none, changes)).toEqual(["measles", "pertussis"]);
    expect(doseDiseases(stored, products, b, changes)).toEqual(["mumps", "rubella", "pertussis"]);
    expect(doseDiseases(stored, products, a, changes)).toEqual(["measles", "pertussis"]);
  });

  test("a stored retired product still lists its diseases", () => {
    const retired = { ...stored, product: "old" };
    const changes = initialDiseaseChanges(retired, products);
    expect(doseDiseases(retired, products, old, changes)).toEqual(["measles", "pertussis"]);
    expect(doseDiseases(retired, products, b, changes)).toEqual(["mumps", "rubella", "pertussis"]);
  });

  test("when its product is missing, all stored diseases count as hand ticks", () => {
    const missing = { ...stored, product: "missing" };
    const changes = initialDiseaseChanges(missing, products);
    expect(doseDiseases(missing, products, product("missing"), changes)).toEqual([
      "measles",
      "pertussis",
    ]);
    expect(doseDiseases(missing, products, b, changes)).toEqual([
      "mumps",
      "rubella",
      "measles",
      "pertussis",
    ]);
    expect(doseDiseases(missing, products, none, changes)).toEqual(["measles", "pertussis"]);
  });

  test("all diseases of a dose with a typed name stay checked when choosing a product", () => {
    const named = {
      id: stored.id,
      date: stored.date,
      diseases: stored.diseases,
      freeProduct: "A vaccine",
    };
    const changes = initialDiseaseChanges(named, products);
    expect(doseDiseases(named, products, typed, changes)).toEqual(["measles", "pertussis"]);
    expect(doseDiseases(named, products, b, changes)).toEqual([
      "mumps",
      "rubella",
      "measles",
      "pertussis",
    ]);
  });
});
