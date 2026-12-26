import type { DoseRecord } from "../contracts/ruleset.gen";
import type { Engine, EngineInput } from "../engine/engine";
import type { GuestDose, GuestProfile } from "../guest";

/** A dose for the engine, or nothing when the rule set has none of its diseases. */
function toRecord(dose: GuestDose, known: ReadonlySet<string>): DoseRecord[] {
  const [first, ...others] = dose.diseases.filter((disease) => known.has(disease));
  if (first === undefined) return [];
  const numbers = Object.entries(dose.doseNumbers ?? {}).filter(([disease]) => known.has(disease));
  return [
    {
      id: dose.id,
      diseases: [first, ...others],
      date: dose.date,
      product: dose.product,
      // The engine refuses half of a surrogate pair (SAD §5.1).
      freeProduct: dose.freeProduct?.toWellFormed(),
      doseNumbers: numbers.length > 0 ? Object.fromEntries(numbers) : undefined,
    },
  ];
}

/**
 * The engine's input for a stored profile on the day `today`. Each member is
 * named, because the engine refuses one that it does not know, such as `place`,
 * and TypeScript does not report one that a spread brings along.
 *
 * `leftOut` says that a dose names a disease that the rule set does not have. The
 * input leaves that disease out: with it, the engine would refuse the whole
 * profile (SAD §5.1). It takes a record about such a disease, and ignores it.
 */
export function toInput(
  profile: GuestProfile,
  { snapshot, suspensions }: Pick<Engine, "snapshot" | "suspensions">,
  today: string,
): { input: EngineInput; leftOut: boolean } {
  const known = new Set(snapshot.diseases.map(({ id }) => id));
  const { birth, sex, historyStatus, historyStatusAt, pregnancy, doses, declarations } = profile;
  return {
    input: {
      today,
      profile: { birth, sex, historyStatus, historyStatusAt, pregnancy },
      doses: doses.flatMap((dose) => toRecord(dose, known)),
      declarations,
      suspensions,
    },
    leftOut: doses.some(({ diseases }) => diseases.some((disease) => !known.has(disease))),
  };
}
