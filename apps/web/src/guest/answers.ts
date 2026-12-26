/**
 * The answers to "Bạn đã từng tiêm chưa?" ("Have you ever been vaccinated?"), one
 * disease at a time (spec F03.6): a dose without a remembered date, or one of the
 * two history records (SAD §6.3).
 */
import { todayInVietnam } from "../today";
import { transaction } from "./database";
import { type GuestDeclaration, withDeclaration } from "./declarations";
import { withDoses } from "./doses";
import { GuestStoreError } from "./errors";
import { found, type Judge, type Judged, putJudged } from "./profiles";

/** "Đã tiêm" ("Vaccinated"), "Chưa tiêm" ("Not vaccinated"), "Không nhớ" ("Don't remember"). */
export type HistoryAnswer = "given" | "confirmedNotVaccinated" | "unknown";

/** What the page had when it showed the question. */
export interface Question {
  /** The ID of the dose of "given", made when the question showed. */
  doseId: string;
  /** The record of the disease then, such as an ended postponement. */
  record?: GuestDeclaration | undefined;
}

/**
 * Stores an answer while its question still stands: the disease has no dose, and
 * no record or the one that the page showed. Otherwise it fails with
 * `questionGone` and writes nothing, so a page that is behind another tab cannot
 * add a dose beside a dated one or replace a newer record. An answer that is
 * stored already is a success, as after a double Enter: it is not judged.
 */
export const saveAnswer = (
  profileId: string,
  disease: string,
  answer: HistoryAnswer,
  question: Question,
  judge?: Judge,
): Promise<Judged> =>
  transaction("readwrite", async (store, meta) => {
    const profile = found(await store.get(profileId));
    const doses = profile.doses.filter((dose) => dose.diseases.includes(disease));
    const record = profile.declarations.find((other) => other.disease === disease);
    const saved =
      answer === "given"
        ? doses.length === 1 && doses[0]?.id === question.doseId
        : doses.length === 0 && record?.kind === answer;
    if (saved) return {};
    const shown = question.record;
    // By its members, as the page has its own copy.
    const changed =
      record &&
      (record.kind !== shown?.kind ||
        record.createdAt !== shown.createdAt ||
        record.until !== shown.until);
    // An edit can have moved the dose of this ID to another disease.
    const taken = answer === "given" && profile.doses.some((dose) => dose.id === question.doseId);
    if (doses.length > 0 || changed || taken) {
      throw new GuestStoreError("questionGone", "the question no longer stands");
    }
    const after =
      answer === "given"
        ? withDoses(profile, [
            ...profile.doses,
            { id: question.doseId, diseases: [disease], date: { precision: "unknown" } },
          ])
        : // One of this kind returned above, so the record is new and takes today.
          withDeclaration(profile, disease, { disease, kind: answer, createdAt: todayInVietnam() });
    return putJudged(store, meta, profile, after, judge);
  });
