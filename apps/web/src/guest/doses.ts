/**
 * The dose records of a profile, which are part of its stored record. Every write
 * reads and writes that record in one transaction and changes one dose, so that
 * two tabs keep what both save.
 */
import { transaction } from "./database";
import { GuestStoreError } from "./errors";
import {
  cleanText,
  found,
  getProfile,
  type GuestDose,
  type GuestProfile,
  type Judge,
  type Judged,
  putJudged,
} from "./profiles";

export type DoseVaccine =
  | { kind: "product"; id: string }
  | { kind: "typed"; name: string }
  | { kind: "none" };

/** What the form of a dose gives. */
export type DoseInput = Pick<
  GuestDose,
  "diseases" | "date" | "doseNumbers" | "place" | "lot" | "note"
> & {
  /** Omitted when the form showed no vaccine field. */
  vaccine?: DoseVaccine;
};

const optionalTexts = ["place", "lot", "note"] as const;

/** The members of a form as they are stored. A blank optional one is left out. */
function fields(input: DoseInput): Omit<GuestDose, "id"> {
  const { precision, value } = input.date;
  const diseases = [...new Set(input.diseases)].toSorted();
  // Only a chosen disease has a number.
  const entered = new Map(Object.entries(input.doseNumbers ?? {}));
  const numbers = diseases.flatMap((disease) => {
    const number = entered.get(disease);
    return number === undefined ? [] : [[disease, number] as const];
  });
  const dose: Omit<GuestDose, "id"> = {
    diseases,
    date: value ? { precision, value } : { precision },
    ...(numbers.length > 0 ? { doseNumbers: Object.fromEntries(numbers) } : {}),
  };
  for (const name of optionalTexts) {
    const text = cleanText(input[name] ?? "");
    if (text) dose[name] = text;
  }
  if (input.vaccine?.kind === "product" && input.vaccine.id) dose.product = input.vaccine.id;
  if (input.vaccine?.kind === "typed") {
    const name = cleanText(input.vaccine.name);
    if (name) dose.freeProduct = name;
  }
  return dose;
}

/** The profile with these doses, in the order of their IDs (SAD §6.3). */
export const withDoses = (profile: GuestProfile, doses: GuestDose[]): GuestProfile => ({
  ...profile,
  doses: doses.toSorted((a, b) => (a.id < b.id ? -1 : 1)),
});

function foundDose({ doses }: GuestProfile, id: string): GuestDose {
  const dose = doses.find((other) => other.id === id);
  if (!dose) throw new GuestStoreError("doseNotFound", "no such dose");
  return dose;
}

export const getDose = async (profileId: string, doseId: string): Promise<GuestDose> =>
  foundDose(await getProfile(profileId), doseId);

/**
 * Stores a new dose. `doseId` is made when its form opens: if it is already
 * stored, an earlier call saved it, so this one changes nothing and gives the
 * stored dose.
 */
export function createDose(
  profileId: string,
  doseId: string,
  input: DoseInput,
  judge?: Judge,
): Promise<GuestDose & Judged> {
  const created: GuestDose = { id: doseId, ...fields(input) };
  return transaction("readwrite", async (store, meta) => {
    const profile = found(await store.get(profileId));
    const saved = profile.doses.find((dose) => dose.id === doseId);
    if (saved) return saved;
    const after = withDoses(profile, [...profile.doses, created]);
    return { ...created, ...(await putJudged(store, meta, profile, after, judge)) };
  });
}

/**
 * Replaces what the form shows and keeps the other members of the stored dose.
 */
export const updateDose = (
  profileId: string,
  doseId: string,
  input: DoseInput,
  judge?: Judge,
): Promise<GuestDose & Judged> =>
  transaction("readwrite", async (store, meta) => {
    const profile = found(await store.get(profileId));
    const kept = { ...foundDose(profile, doseId) };
    // Clear optional fields so the form can save them blank.
    delete kept.doseNumbers;
    for (const name of optionalTexts) delete kept[name];
    if (input.vaccine !== undefined) {
      delete kept.product;
      delete kept.freeProduct;
    }
    const updated: GuestDose = { ...kept, ...fields(input) };
    const others = profile.doses.filter((dose) => dose.id !== doseId);
    const after = withDoses(profile, [...others, updated]);
    return { ...updated, ...(await putJudged(store, meta, profile, after, judge)) };
  });

/** Deletes a dose. One that is already gone, with or without its profile, is no error. */
export const deleteDose = (profileId: string, doseId: string): Promise<void> =>
  transaction("readwrite", async (store) => {
    const profile = await store.get(profileId);
    if (!profile?.doses.some((dose) => dose.id === doseId)) return;
    const others = profile.doses.filter((dose) => dose.id !== doseId);
    await store.put(withDoses(profile, others));
  });
