import type { DoseVaccine } from "../../guest";

export type VaccineChoice = Exclude<DoseVaccine, { kind: "typed" }> | { kind: "typed" };

export const otherVaccine = "+other";

export function vaccineValue(choice: VaccineChoice): string {
  if (choice.kind === "none") return "";
  if (choice.kind === "typed") return otherVaccine;
  // Stored IDs absent from the catalog can fall outside its ID pattern.
  return JSON.stringify(choice.id);
}

export function vaccineChoiceOf(value: FormDataEntryValue | null): VaccineChoice | undefined {
  if (value === "") return { kind: "none" };
  if (value === otherVaccine) return { kind: "typed" };
  if (typeof value !== "string") return undefined;
  try {
    const id: unknown = JSON.parse(value);
    if (typeof id === "string" && id) return { kind: "product", id };
  } catch {
    // An unreadable value leaves the stored vaccine alone.
  }
  return undefined;
}
