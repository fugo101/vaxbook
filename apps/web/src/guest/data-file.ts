import type { components } from "../contracts/openapi.gen";
import { todayInVietnam } from "../today";
import { type GuestProfile, listProfiles } from "./profiles";

type DataFile = Omit<components["schemas"]["DataFile"], "profiles"> & {
  profiles: GuestProfile[];
};

const schemaVersion = 1;

/** Makes a data file from one read of the profiles (SAD §6.3). */
export async function makeDataFile(now = new Date()): Promise<{ name: string; text: string }> {
  const file: DataFile = {
    schemaVersion,
    exported_at: now.toISOString(),
    profiles: await listProfiles(),
  };
  return {
    name: `vaxbook-${todayInVietnam(now)}.json`,
    text: JSON.stringify(file, (_, value: unknown) =>
      typeof value === "string" ? value.toWellFormed() : value,
    ),
  };
}
