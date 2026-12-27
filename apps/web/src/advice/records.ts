import type { Snapshot } from "../contracts/ruleset.gen";
import type { DeclarationKind, GuestDeclaration, GuestProfile } from "../guest";
import { isInformationOnly } from "./information-only";
import {
  beforePregnancy,
  dateText,
  dosesOf,
  inEffect,
  inPregnancy,
  isSuspended,
  type Item,
} from "./item";

/** The records about a disease (spec F04.6), as the form names them. */
export const recordNames: Record<DeclarationKind, string> = {
  confirmedNotVaccinated: "Chưa tiêm mũi nào",
  unknown: "Không nhớ đã tiêm hay chưa",
  immune: "Đã có miễn dịch (xét nghiệm / đã mắc)",
  doctorAdvisedAgainst: "Bác sĩ khuyên không tiêm",
  postponedUntil: "Hoãn đến một ngày",
  declined: "Tôi chọn không tiêm lúc này",
};

/** What a stored record says. */
export const recordText = ({ kind, until }: Pick<GuestDeclaration, "kind" | "until">) =>
  kind === "postponedUntil" && until ? `Hoãn đến ${dateText(until)}` : recordNames[kind];

/** The two that say which doses were given. A dose record wins over them. */
const historyKinds: readonly DeclarationKind[] = ["confirmedNotVaccinated", "unknown"];
/** The four that the engine puts in the block "Đã ghi nhận" ("Recorded"). */
export const acknowledgedKinds: readonly DeclarationKind[] = [
  "immune",
  "doctorAdvisedAgainst",
  "postponedUntil",
  "declined",
];

/** Why a disease does not have every choice. Each of the first two stands alone. */
export type MissingChoice = "notInCatalog" | "infoOnly" | "boosterRule" | "doseRecord";

export interface RecordChoices {
  /** The name of the disease, unless the rule set lacks it. */
  name?: string;
  /** In the order of the form. */
  offered: DeclarationKind[];
  missing: MissingChoice[];
}

/** Which records a disease can have, for its link and for the form (spec F04.6). */
export function recordChoices(
  disease: string,
  { doses }: Pick<GuestProfile, "doses">,
  { diseases, rules = [] }: Snapshot,
): RecordChoices {
  const found = diseases.find(({ id }) => id === disease);
  if (!found) return { offered: [], missing: ["notInCatalog"] };
  const { name } = found;
  if (isInformationOnly(found)) return { name, offered: [], missing: ["infoOnly"] };
  // Whatever the window of the rule, as `Engine.applies` in engine/engine.go.
  const hasBooster = rules.some((rule) => rule.kind === "booster" && rule.disease === disease);
  // With a dose they would only stop "Chưa nhập" ("Not entered") from showing.
  const hasDose = doses.some((dose) => dose.diseases.includes(disease));
  return {
    name,
    offered: [
      ...(hasDose ? [] : historyKinds),
      ...acknowledgedKinds.filter((kind) => !hasBooster || kind !== "immune"),
    ],
    missing: [
      ...(hasBooster ? (["boosterRule"] as const) : []),
      ...(hasDose ? (["doseRecord"] as const) : []),
    ],
  };
}

/** The records of diseases that the rule set lacks, each with the text of its link (spec F05.14). */
export function recordsNotInCatalog(
  { declarations }: Pick<GuestProfile, "declarations">,
  { diseases }: Snapshot,
): { disease: string; text: string }[] {
  const records = declarations.filter(({ disease }) => !diseases.some(({ id }) => id === disease));
  return records.map((record, i) => ({
    disease: record.disease,
    text: `Xem ghi nhận${records.length > 1 ? ` ${i + 1}:` : ""} “${recordText(record)}”, ghi ngày ${dateText(record.createdAt)}`,
  }));
}

export const recordOf = ({ assessment: { disease }, profile }: Item) =>
  profile.declarations.find((record) => record.disease === disease);

function hasAgeLimit({ assessment, snapshot, today }: Item) {
  const own = snapshot.series.filter(({ disease }) => disease === assessment.disease);
  // The end of a start-age bracket is no limit for a product that can also be
  // started at any later age (SAD §5.2 "Rule model").
  const hasOpenEnd = (product?: string) =>
    own.some(
      (series) => series.product === product && !series.startAge?.max && inEffect(series, today),
    );
  return own.some(
    ({ product, maxAgeStart, maxAgeComplete, startAge }) =>
      maxAgeStart || maxAgeComplete || (startAge?.max && !hasOpenEnd(product)),
  );
}

/** What a record in force must not hide. `reasonLines` names the record itself. */
function warnings(item: Item): string[] {
  const { codes } = item;
  const lines: string[] = [];
  if (codes.has("DECLARED_POSTPONED_UNTIL") || codes.has("DECLARED_DECLINED")) {
    if (codes.has("OUT_OF_AGE")) lines.push("Có thể đã quá độ tuổi tiêm — hỏi bác sĩ");
    // With every dose given there is nothing left to be late for.
    else if (!codes.has("COMPLETE") && hasAgeLimit(item)) {
      lines.push("Bệnh này có giới hạn tuổi tiêm — hỏi bác sĩ sớm");
    }
    if (codes.has("PRE_PREGNANCY")) lines.push(beforePregnancy(item));
  }
  if (codes.has("IN_PREGNANCY")) lines.push(inPregnancy);
  return lines;
}

/**
 * What the item says about the stored record, beside its reasons (the table of
 * spec F05.13). Whether a record is in force comes from the block that the engine
 * gave, never from a date.
 */
export function recordLines(item: Item): string[] {
  const { place, codes, profile } = item;
  if (place === "acknowledged") return warnings(item);
  const record = recordOf(item);
  if (!record || isSuspended(item)) return [];
  const { kind } = record;
  if (place !== "infoOnly" && kind === "postponedUntil") {
    return [
      `Ghi nhận “${recordText(record)}” đã hết hạn. Gợi ý cho bệnh này tính như khi chưa ghi nhận gì.`,
    ];
  }
  if (place === "infoOnly" || !historyKinds.includes(kind)) {
    return [`Ghi nhận “${recordText(record)}” không được dùng cho bệnh này.`];
  }
  // The sentence for level 5 says it.
  if (place === "unknown" && codes.has("DECLARED_UNKNOWN")) return [];
  const said = kind === "unknown" ? "không nhớ đã tiêm hay chưa" : "chưa tiêm mũi nào";
  const lines = [`Đã ghi ngày ${dateText(record.createdAt)}: ${said}.`];
  if (dosesOf(item).length > 0) {
    lines.push("Bệnh này đã có mũi tiêm, nên gợi ý tính theo các mũi đã nhập.");
    // The record keeps the engine from saying "Chưa nhập" ("Not entered").
    if (profile.historyStatus === "notFinished") {
      lines.push("Nếu còn mũi chưa nhập, hãy xoá ghi nhận này.");
    }
  }
  return lines;
}
