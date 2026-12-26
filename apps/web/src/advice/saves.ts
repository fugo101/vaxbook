import type { Output } from "../contracts/ruleset.gen";
import type { Engine } from "../engine/engine";
import type { GuestProfile } from "../guest";
import { groupAdvice } from "./groups";
import { toInput } from "./input";
import { itemsOf } from "./item";
import { isUnclearOnly } from "./reasons";
import { acknowledgedKinds } from "./records";

type LoadedEngine = Pick<Engine, "snapshot" | "suspensions" | "evaluate">;

/** The warnings that the recommendations page shows, by the ID of the disease. */
function warningsOf(engine: LoadedEngine, profile: GuestProfile, today: string) {
  const { input } = toInput(profile, engine, today);
  const groups = groupAdvice(engine.evaluate(input), profile, engine.snapshot);
  return new Map(
    groups
      .flatMap(({ items, askDoctor }) => [...items, ...(askDoctor?.items ?? [])])
      .map(({ id, warnings = [] }) => [id, warnings]),
  );
}

/**
 * What to tell after a dose is saved (spec F04.4): each line that says that a dose
 * looks wrong and that a disease of the saved dose did not have before, with the
 * names of its diseases. `before` and `after` are the profile around the save.
 * Throws when the engine does.
 */
export function newWarnings(
  engine: LoadedEngine,
  before: GuestProfile,
  after: GuestProfile,
  doseId: string,
  today: string,
): string[] {
  const old = warningsOf(engine, before, today);
  const now = warningsOf(engine, after, today);
  // An edit can take a disease off the dose.
  const saved = [before, after].flatMap(
    ({ doses }) => doses.find(({ id }) => id === doseId)?.diseases ?? [],
  );
  const namesOf = new Map<string, string[]>();
  for (const { id, name } of engine.snapshot.diseases) {
    if (!saved.includes(id)) continue;
    for (const line of now.get(id) ?? []) {
      if (old.get(id)?.includes(line)) continue;
      namesOf.set(line, [...(namesOf.get(line) ?? []), name]);
    }
  }
  return [...namesOf].map(([line, names]) => `${names.join(", ")} — ${line}`);
}

/** What the change to "Tôi đã nhập xong" ("I have finished entering") must leave as it is. */
const results = ({ assessments }: Output) =>
  JSON.stringify(
    assessments.map(({ disease, bucket, block, nextDose }) => [disease, bucket, block, nextDose]),
  );

/**
 * Whether the profile can leave "Chưa nhập xong" ("Not finished entering") by
 * itself after a save: the conditions of spec F03.6. In doubt it says no, because
 * after the exit a dose that is only not entered shows as overdue. It does not know
 * what the save warned about: a save with a warning is not to ask. Throws when the
 * engine does.
 */
export function nothingLeftToEnter(
  engine: LoadedEngine,
  profile: GuestProfile,
  today: string,
): boolean {
  if (profile.historyStatus !== "notFinished" || profile.birth.precision === "none") return false;
  const { input, leftOut } = toInput(profile, engine, today);
  // The engine judges nothing about a disease that the rule set does not have.
  if (leftOut || engine.evaluate(input).historyIncompletePending) return false;

  // Without what can hide a missing dose: it ends, or says nothing about the doses.
  const hasDose = (disease: string) =>
    profile.doses.some(({ diseases }) => diseases.includes(disease));
  const bare: GuestProfile = {
    ...profile,
    pregnancy: undefined,
    declarations: profile.declarations.filter(
      ({ disease, kind }) => !acknowledgedKinds.includes(kind) && !hasDose(disease),
    ),
  };
  const unsuspended = { snapshot: engine.snapshot, suspensions: [] };
  const evaluate = (changes: Partial<GuestProfile>) =>
    engine.evaluate(toInput({ ...bare, ...changes }, unsuspended, today).input);
  const unfinished = evaluate({});
  if (unfinished.historyIncompletePending) return false;
  // An entry that is likely to be corrected. One without a remembered date is not.
  const isDoubtful = itemsOf(unfinished, bare, engine.snapshot).some((item) => {
    const { disease, reasons = [] } = item.assessment;
    if (item.codes.has("IMPLIED_EARLIER_DOSES")) return true;
    if (item.place !== "unknown" || !hasDose(disease)) return false;
    const unclear = reasons.filter((reason) => isUnclearOnly(reason, item));
    const isUndated =
      unclear.length > 0 && unclear.every(({ code }) => code === "PREVIOUS_DOSE_DATE_UNKNOWN");
    return !isUndated;
  });
  if (isDoubtful || results(unfinished) !== results(evaluate({ historyStatus: "finished" }))) {
    return false;
  }
  if (profile.sex === "male") return true;
  // A pregnancy that is recorded later can bring back a disease: without the live
  // vaccines another schedule counts, which can be overdue (spec F05.7).
  const pregnancy = { status: "pregnant", dueDate: today, setAt: today } as const;
  const later = evaluate({ pregnancy });
  return results(later) === results(evaluate({ pregnancy, historyStatus: "finished" }));
}
