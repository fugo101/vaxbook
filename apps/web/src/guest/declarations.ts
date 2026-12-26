/**
 * What a profile records about one disease and is not a dose, at most one record
 * per disease (spec F04.6). The records are part of the stored profile. The write
 * rules are those of the server (apps/api/internal/profiles/declarations.go),
 * and one more for a disease with a dose.
 */
import type { components } from "../contracts/openapi.gen";
import { todayInVietnam } from "../today";
import { transaction } from "./database";
import { checkPostponedUntil, type DateParts, type DueDateError } from "./date";
import { GuestStoreError } from "./errors";
import { found, type GuestProfile, type Judge, type Judged, putJudged } from "./profiles";

export type GuestDeclaration = components["schemas"]["Declaration"];
export type DeclarationKind = GuestDeclaration["kind"];

/** What the form gives. */
export type DeclarationInput =
  | { kind: Exclude<DeclarationKind, "postponedUntil"> }
  | { kind: "postponedUntil"; until: DateParts };

/** The profile with this record of the disease, or with none, sorted by disease ID (SAD §6.3). */
export function withDeclaration(
  profile: GuestProfile,
  disease: string,
  declaration?: GuestDeclaration,
): GuestProfile {
  const others = profile.declarations.filter((other) => other.disease !== disease);
  const declarations = declaration ? [...others, declaration] : others;
  return {
    ...profile,
    declarations: declarations.toSorted((a, b) => (a.disease < b.disease ? -1 : 1)),
  };
}

/**
 * Stores the record of a disease in place of the one it has, or says why the date
 * of a postponement is refused and changes nothing. `createdAt` follows the server
 * (`PutDeclaration`): the same kind keeps its day, another one takes today.
 * Only the two history records are judged: the others do not say which doses
 * were given (F03.6).
 */
export const saveDeclaration = (
  profileId: string,
  disease: string,
  input: DeclarationInput,
  judge?: Judge,
): Promise<({ declaration: GuestDeclaration } & Judged) | { error: DueDateError }> =>
  transaction("readwrite", async (store, meta) => {
    const profile = found(await store.get(profileId));
    const today = todayInVietnam();
    let date: { until?: string } = {};
    if (input.kind === "postponedUntil") {
      const checked = checkPostponedUntil(input.until, today);
      if ("error" in checked) return checked;
      date = checked;
    }
    // Read in the transaction that writes, as another tab can have changed both.
    const old = profile.declarations.find((other) => other.disease === disease);
    const history = input.kind === "unknown" || input.kind === "confirmedNotVaccinated";
    // Beside a dose these two have no effect of their own, and yet they stop the
    // disease from reading as "Chưa nhập" ("Not entered"), so no new one is stored.
    if (
      old?.kind !== input.kind &&
      history &&
      profile.doses.some((dose) => dose.diseases.includes(disease))
    ) {
      throw new GuestStoreError("diseaseHasDose", "the disease has a dose");
    }
    const declaration: GuestDeclaration = {
      disease,
      kind: input.kind,
      createdAt: old?.kind === input.kind ? old.createdAt : today,
      ...date,
    };
    const after = withDeclaration(profile, disease, declaration);
    const judged = await putJudged(store, meta, profile, after, history ? judge : undefined);
    return { declaration, ...judged };
  });

/** Deletes the record of a disease. One that is already gone is no error. */
export const deleteDeclaration = (profileId: string, disease: string): Promise<void> =>
  transaction("readwrite", async (store) => {
    const profile = found(await store.get(profileId));
    if (!profile.declarations.some((other) => other.disease === disease)) return;
    await store.put(withDeclaration(profile, disease));
  });
