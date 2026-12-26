import type { Product } from "../../contracts/ruleset.gen";
import type { GuestDose } from "../../guest";
import { type VaccineChoice, vaccineValue } from "./vaccine-choice";

interface DiseaseChanges {
  ticked: ReadonlySet<string>;
  unticked: ReadonlyMap<string, ReadonlySet<string>>;
}

const listed = (products: readonly Product[], id?: string): readonly string[] =>
  products.find((product) => product.id === id)?.diseases ?? [];

export function initialDiseaseChanges(
  dose: GuestDose | undefined,
  products: readonly Product[],
): DiseaseChanges {
  const supplied = listed(products, dose?.product);
  return {
    ticked: new Set(dose?.diseases.filter((disease) => !supplied.includes(disease))),
    unticked: new Map(),
  };
}

/** The checked diseases depend on the current choice and the user's own ticks (spec F04.1). */
export function doseDiseases(
  dose: GuestDose | undefined,
  products: readonly Product[],
  choice: VaccineChoice,
  changes: DiseaseChanges,
): string[] {
  const supplied = listed(products, dose?.product);
  const fromChoice =
    choice.kind === "product" && choice.id !== dose?.product
      ? listed(products, choice.id)
      : (dose?.diseases ?? []).filter((disease) => supplied.includes(disease));
  const unticked = changes.unticked.get(vaccineValue(choice));
  return [...new Set([...fromChoice, ...changes.ticked])].filter(
    (disease) => !unticked?.has(disease),
  );
}

export function changeDisease(
  changes: DiseaseChanges,
  choice: VaccineChoice,
  disease: string,
  checked: boolean,
): DiseaseChanges {
  const key = vaccineValue(choice);
  const ticked = new Set(changes.ticked);
  const unticked = new Map(changes.unticked);
  const removedHere = new Set(unticked.get(key));
  if (checked) {
    ticked.add(disease);
    removedHere.delete(disease);
  } else {
    ticked.delete(disease);
    removedHere.add(disease);
  }
  unticked.set(key, removedHere);
  return { ticked, unticked };
}
