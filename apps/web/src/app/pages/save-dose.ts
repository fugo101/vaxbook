import { replace } from "react-router";
import { informationOnlyDiseases, informationOnlyLine } from "../../advice";
import { type DoseInput, type GuestDose, getProfile, type Judge, type Judged } from "../../guest";
import { announce } from "../status";
import { failed, saveFailure } from "../store-failure";
import { judgedSave } from "./judged-save";
import { keptEngine } from "./load-engine";
import { readDose } from "./read-dose";
import { refused } from "./read-form";
import { knownSnapshot } from "./use-diseases";

export const historyOf = (profileId: string) => `/ho-so/${profileId}/mui-tiem`;

/** Saves what a form holds with `store`, and goes back to the history; or says why not. */
export async function saveDose(
  form: FormData,
  { profileId, doseId, signal }: { profileId: string; doseId: string; signal: AbortSignal },
  store: (dose: DoseInput, judge: Judge) => Promise<GuestDose & Judged>,
) {
  try {
    // The birth date of now, which another tab can have changed since the form opened.
    const { birth } = await getProfile(profileId);
    const read = readDose(form, birth);
    if ("errors" in read) return refused(read.errors);
    const { judge, tell } = judgedSave(keptEngine, { signal, doseId });
    const saved = await store(read.dose, judge);
    // Else a later page would show it.
    if (!signal.aborted) {
      const line = informationOnlyLine(
        informationOnlyDiseases(saved.diseases, knownSnapshot()?.diseases),
      );
      const confirmation = "Đã lưu mũi tiêm.";
      announce(tell(line ? `${confirmation}\n${line}` : confirmation, saved));
    }
  } catch (error) {
    return failed(error, saveFailure);
  }
  return replace(historyOf(profileId));
}
