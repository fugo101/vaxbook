import { readFileSync } from "node:fs";
import { expect, test } from "vitest";
import { readDose } from "../src/app/pages/read-dose";
import { otherVaccine, vaccineValue } from "../src/app/pages/vaccine-choice";

function formOf() {
  const form = new FormData();
  form.append("disease", "pertussis");
  form.append("disease", "tetanus");
  form.set("precision", "unknown");
  form.set("doseNumber-pertussis", "2");
  form.set("doseNumber-measles", "not a number");
  return form;
}

const read = (form: FormData) => readDose(form, { precision: "none" });

test("reads the catalog choice and only the checked diseases and their numbers", () => {
  const form = formOf();
  form.set("vaccine", vaccineValue({ kind: "product", id: "tetraxim" }));
  form.set("freeProduct", "Another vaccine");
  expect(read(form)).toStrictEqual({
    dose: {
      diseases: ["pertussis", "tetanus"],
      date: { precision: "unknown" },
      doseNumbers: { pertussis: 2 },
      vaccine: { kind: "product", id: "tetraxim" },
      place: "",
      lot: "",
      note: "",
    },
  });
});

test("reads a saved product ID that would collide with the typed-name option", () => {
  const form = formOf();
  form.set("vaccine", vaccineValue({ kind: "product", id: "+other" }));
  expect(read(form)).toHaveProperty("dose.vaccine", { kind: "product", id: "+other" });
});

test.each(["  Other name  ", ""])("reads the typed name only for its option (%j)", (name) => {
  const form = formOf();
  form.set("vaccine", otherVaccine);
  form.set("freeProduct", name);
  expect(read(form)).toHaveProperty("dose.vaccine", { kind: "typed", name });
});

test("reads an explicit choice of no vaccine even with text left in the box", () => {
  const form = formOf();
  form.set("vaccine", "");
  form.set("freeProduct", "Another vaccine");
  expect(read(form)).toHaveProperty("dose.vaccine", { kind: "none" });
});

test("leaves out the vaccine when the form did not show a vaccine field", () => {
  const form = formOf();
  form.set("freeProduct", "Another vaccine");
  const result = read(form);
  expect(result).toHaveProperty("dose");
  expect(result).not.toHaveProperty("dose.vaccine");
});

test("the option for a typed name cannot be a catalog ID", () => {
  const schema = JSON.parse(
    readFileSync(new URL("../../../contracts/ruleset.schema.json", import.meta.url), "utf8"),
  );
  expect(otherVaccine).not.toMatch(new RegExp(schema.$defs.Id.pattern));
});
