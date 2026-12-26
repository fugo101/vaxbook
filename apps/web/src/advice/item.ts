import type { Assessment, Output, Reason, Snapshot } from "../contracts/ruleset.gen";
import type { GuestDose, GuestProfile } from "../guest";

export type Bucket = NonNullable<Assessment["bucket"]>;
export type Block = NonNullable<Assessment["block"]>;

/** One assessment, with what its lines need. */
export interface Item {
  assessment: Assessment;
  /** The bucket or the block. */
  place: Bucket | Block;
  codes: ReadonlySet<Reason["code"]>;
  profile: GuestProfile;
  snapshot: Snapshot;
  today: string;
  /** Up to and on the due date (spec F05.7). */
  pregnant: boolean;
}

/** The assessments of a profile, in the engine's order. */
export function itemsOf(
  { today, assessments }: Output,
  profile: GuestProfile,
  snapshot: Snapshot,
): Item[] {
  const { status, dueDate = "" } = profile.pregnancy ?? {};
  const pregnant = status === "pregnant" && today <= dueDate;
  return assessments.map((assessment) => {
    const place = assessment.bucket ?? assessment.block;
    if (!place) throw new Error(`no bucket or block for ${assessment.disease}`);
    const codes = new Set(assessment.reasons?.map(({ code }) => code));
    return { assessment, place, codes, profile, snapshot, today, pregnant };
  });
}

/** The places whose items have a next dose, or are completed. */
export const datedPlaces: readonly Item["place"][] = [
  "overdue",
  "due",
  "upcoming",
  "complete",
  "notYetScheduled",
];

/**
 * Whether the item shows its suspension only: every other result rests on what is
 * suspended (spec F05.11).
 */
export const isSuspended = ({ place, codes }: Item) =>
  place === "unknown" && codes.has("SUSPENDED");

/** The heading of a block, and the line of an item that another block holds. */
export const inPregnancy = "Trong thai kỳ — hỏi bác sĩ về thời điểm";

/** The stored doses of the disease. */
export const dosesOf = ({ assessment: { disease }, profile }: Item) =>
  profile.doses.filter(({ diseases }) => diseases.includes(disease));

/**
 * Whether the due date of a booster stands for a date that nobody knows: the
 * engine then gives today, which moves every day (spec F05.12).
 */
export const isAssumedDue = ({ assessment: { nextDose, estimated }, codes, today }: Item) =>
  codes.has("BOOSTER_DUE") &&
  estimated === true &&
  nextDose?.earliest === today &&
  nextDose.due === today;

/** 15/03/2020, 03/2020 or 2020. */
export const dateText = (date: string) => date.split("-").toReversed().join("/");

/** The name of a disease or a product of the rule set. */
export function nameOf(list: readonly { id: string; name: string }[] = [], id: string): string {
  const found = list.find((other) => other.id === id);
  if (!found) throw new Error(`the rule set has no ${id}`);
  return found.name;
}

export const notInCatalog = "Không còn trong danh mục";
export const vaccineNotInCatalog = "Vaccine không còn trong danh mục";

/** The name that a dose record can show (spec F04.1 "The list"). */
export function doseVaccineName(
  { product, freeProduct }: GuestDose,
  snapshot?: Pick<Snapshot, "products">,
):
  | { kind: "catalog"; name: string; retired: boolean }
  | { kind: "typed"; name: string }
  | { kind: "missing" }
  | undefined {
  if (product) {
    if (!snapshot) return undefined;
    const found = snapshot.products?.find(({ id }) => id === product);
    return found
      ? { kind: "catalog", name: found.name, retired: found.retired === true }
      : { kind: "missing" };
  }
  if (freeProduct) return { kind: "typed", name: freeProduct };
  return undefined;
}

/** Whether a series or a rule counts today (SAD §5.2 "Rule model"). */
export const inEffect = (
  { validFrom = "", validTo }: { validFrom?: string; validTo?: string },
  today: string,
) => validFrom <= today && (!validTo || today < validTo);

const units = new Map([
  ["D", "ngày"],
  ["W", "tuần"],
  ["M", "tháng"],
  ["Y", "năm"],
]);

/** The lead time of the rule in effect today: the reason holds none (SAD §5.4). */
export function beforePregnancy({ assessment: { disease }, snapshot, today }: Item): string {
  const rule = snapshot.rules?.find(
    (other) => other.kind === "prePregnancy" && other.disease === disease && inEffect(other, today),
  );
  const [, count, unit = ""] = /^P(\d+)([DWMY])$/.exec(rule?.leadTime ?? "") ?? [];
  if (!count) throw new Error(`the rule set has no lead time for ${disease}`);
  return `Nên tiêm xong ít nhất ${count} ${units.get(unit)} trước khi mang thai`;
}
