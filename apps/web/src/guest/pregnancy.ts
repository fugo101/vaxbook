/**
 * The pregnancy status of a profile, which is part of its stored record. The
 * write rules are those of the server (apps/api/internal/profiles/pregnancy.go).
 */
import { todayInVietnam } from "../today";
import { transaction } from "./database";
import { checkDueDate, type DateParts, type DueDateError } from "./date";
import { found, type GuestProfile } from "./profiles";

/** What the form gives. No status at all is `removePregnancy`. */
export type PregnancyInput = { status: "pregnant"; dueDate: DateParts } | { status: "planning" };

/**
 * Stores a status, or says why the due date is refused and changes nothing.
 * `setAt` is the day the status starts: it stays while a pregnancy is on and
 * only its due date changes, and is today otherwise (spec F05.7).
 */
export const savePregnancy = (
  profileId: string,
  input: PregnancyInput,
): Promise<{ profile: GuestProfile } | { error: DueDateError }> =>
  transaction("readwrite", async (store) => {
    const profile = found(await store.get(profileId));
    const today = todayInVietnam();
    let pregnancy: NonNullable<GuestProfile["pregnancy"]>;
    if (input.status === "planning") {
      pregnancy = { status: "planning", setAt: today };
    } else {
      const checked = checkDueDate(input.dueDate, today);
      if ("error" in checked) return checked;
      // Read in the transaction that writes, as another tab can have changed it.
      const old = profile.pregnancy;
      // A pregnancy whose due date has passed is not on any more.
      const on = old?.status === "pregnant" && old.dueDate !== undefined && old.dueDate >= today;
      pregnancy = { status: "pregnant", dueDate: checked.dueDate, setAt: on ? old.setAt : today };
    }
    const saved: GuestProfile = { ...profile, pregnancy };
    await store.put(saved);
    return { profile: saved };
  });

/** Removes the status. A profile without one is left as it is. */
export const removePregnancy = (profileId: string): Promise<GuestProfile> =>
  transaction("readwrite", async (store) => {
    const profile = found(await store.get(profileId));
    if (!profile.pregnancy) return profile;
    const { pregnancy: _, ...kept } = profile;
    await store.put(kept);
    return kept;
  });
