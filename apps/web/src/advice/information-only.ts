import type { Disease } from "../contracts/ruleset.gen";

/** Whether the disease has no schedule (spec F04.1, F04.6). */
export const isInformationOnly = ({ scheduling }: Pick<Disease, "scheduling">) =>
  scheduling === "infoOnly" || scheduling === "pregnancyInfoOnly";

/** The information-only diseases of a dose, in rule set order. */
export function informationOnlyDiseases(ids: readonly string[], diseases: readonly Disease[] = []) {
  return diseases.filter((disease) => ids.includes(disease.id) && isInformationOnly(disease));
}

export const informationOnlyNotice =
  "VaxBook không nhắc lịch cho bệnh này, hãy theo lịch hẹn của cơ sở y tế";

/** The line to announce for one or more information-only diseases. */
export function informationOnlyLine(diseases: readonly Pick<Disease, "name">[]) {
  if (diseases.length === 0) return "";
  return `${diseases.map(({ name }) => name).join(", ")} — ${informationOnlyNotice}`;
}

/** The live text after a user change, or undefined to leave it alone. */
export function informationOnlyAnnouncement(
  before: readonly string[],
  after: readonly string[],
  diseases?: readonly Disease[],
) {
  const added = informationOnlyDiseases(
    after.filter((id) => !before.includes(id)),
    diseases,
  );
  if (added.length > 0) return informationOnlyLine(added);
  const removed = informationOnlyDiseases(
    before.filter((id) => !after.includes(id)),
    diseases,
  );
  return removed.length > 0 ? "" : undefined;
}
