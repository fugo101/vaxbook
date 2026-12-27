import type { components } from "../contracts/openapi.gen";
import { todayInVietnam } from "../today";
import { type BirthDate, type DoseDate, readDate } from "./date";
import type { GuestDose, GuestProfile } from "./profiles";

type Schema = components["schemas"];
type WithMember<T, K extends keyof T, V> = { [P in keyof T]: P extends K ? V : T[P] };
export const dataFileVersion = 1;

const missing = Symbol();
const invalid = Symbol();
function refuse(): never {
  throw invalid;
}

type Read<T> = (value: unknown) => T;
type Members<T> = { [K in keyof T]-?: Read<T[K]> };

const isObject = (value: unknown): value is Record<string, unknown> =>
  typeof value === "object" && value !== null && !Array.isArray(value);

function object(value: unknown): Record<string, unknown> {
  return isObject(value) ? value : refuse();
}

function record<T extends object>(members: Members<T>): Read<T> {
  return (value) => {
    const source = object(value);
    if (Object.keys(source).some((key) => !Object.hasOwn(members, key))) refuse();

    const entries = Object.entries<Read<unknown>>(members).flatMap(([key, read]) => {
      const member = read(Object.hasOwn(source, key) ? source[key] : missing);
      return member === undefined ? [] : [[key, member]];
    });
    // Each key was rebuilt by its reader in the complete member table.
    // oxlint-disable-next-line typescript/no-unsafe-type-assertion
    return Object.fromEntries(entries) as T;
  };
}

const optional =
  <T>(read: Read<T>): Read<T | undefined> =>
  (value) =>
    value === missing ? undefined : read(value);

const list =
  <T>(read: Read<T>): Read<T[]> =>
  (value) =>
    Array.isArray(value) ? value.map(read) : refuse();

function oneOf<T extends string>(choices: Record<T, true>): Read<T> {
  const chosen = (value: string): value is T => Object.hasOwn(choices, value);
  return (value) => (typeof value === "string" && chosen(value) ? value : refuse());
}

const text: Read<string> = (value) => (typeof value === "string" ? value : refuse());
const clean: Read<string> = (value) => text(value).replaceAll("\u0000", "").toWellFormed();
const nonempty: Read<string> = (value) => clean(value) || refuse();

const matching =
  (pattern: RegExp): Read<string> =>
  (value) => {
    const name = text(value);
    return pattern.test(name) ? name : refuse();
  };

const uuid = matching(/^[0-9a-f]{8}-[0-9a-f]{4}-7[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/);
const id = matching(/^[a-z0-9]+(-[a-z0-9]+)*$/);

type Precision = "day" | "month" | "year";
function date(precision: Precision, value: unknown): string {
  const written = text(value);
  const [year = "", month = "", day = ""] = written.split("-");
  const checked = readDate(precision, { year, month, day });
  if (!("value" in checked) || written !== checked.value) refuse();
  return written;
}
const day: Read<string> = (value) => date("day", value);

function fileDay(value: unknown): string {
  const parts =
    /^(\d{4}-\d\d-\d\d)(T(?:[01]\d|2[0-3]):[0-5]\d:[0-5]\d)(?:\.\d+)?(Z|[+-](?:[01]\d|2[0-3]):[0-5]\d)$/.exec(
      text(value),
    );
  if (!parts) refuse();
  const [, calendar, time, zone] = parts;
  day(calendar);
  // Fractions cannot change the day.
  return todayInVietnam(new Date(`${calendar}${time}${zone}`));
}

function unique<T>(items: T[], key: (item: T) => string): T[] {
  if (new Set(items.map(key)).size !== items.length) refuse();
  return items;
}

const by =
  <T>(key: (item: T) => string) =>
  (a: T, b: T) =>
    key(a) < key(b) ? -1 : key(a) > key(b) ? 1 : 0;

const identified = (item: { id: string }) => item.id;
const declared = (item: Schema["Declaration"]) => item.disease;

const birthMembers = record<BirthDate>({
  precision: oneOf<BirthDate["precision"]>({ day: true, month: true, year: true, none: true }),
  value: optional(text),
});
const doseDateMembers = record<DoseDate>({
  precision: oneOf<DoseDate["precision"]>({ day: true, month: true, year: true, unknown: true }),
  value: optional(text),
});

function recalled<T extends BirthDate | DoseDate>(read: Read<T>): Read<T> {
  return (value) => {
    const checked = read(value);
    if (checked.precision === "none" || checked.precision === "unknown") {
      if (checked.value !== undefined) refuse();
    } else {
      date(checked.precision, checked.value);
    }
    return checked;
  };
}

const numbers: Read<Record<string, number>> = (value) => {
  const source = object(value);
  return Object.fromEntries(
    Object.keys(source)
      .toSorted()
      .map((key) => {
        const count = source[id(key)];
        if (typeof count !== "number" || !Number.isInteger(count) || count < 1 || count > 999)
          refuse();
        return [key, count];
      }),
  );
};

const doseMembers = record<
  WithMember<Schema["Dose"], "doseNumbers", NonNullable<GuestDose["doseNumbers"]>>
>({
  id: uuid,
  diseases: list(id),
  product: optional(id),
  freeProduct: optional(nonempty),
  date: recalled(doseDateMembers),
  doseNumbers: optional(numbers),
  place: optional(clean),
  lot: optional(clean),
  note: optional(clean),
});

const dose: Read<GuestDose> = (value) => {
  const checked = doseMembers(value);
  const { diseases, product, freeProduct, doseNumbers } = checked;
  if (diseases.length === 0 || (product !== undefined && freeProduct !== undefined)) refuse();
  checked.diseases = unique(diseases, (disease) => disease).toSorted();
  if (Object.keys(doseNumbers ?? {}).some((key) => !diseases.includes(key))) refuse();
  return checked;
};

const declarationMembers = record<Schema["Declaration"]>({
  disease: id,
  kind: oneOf<Schema["Declaration"]["kind"]>({
    unknown: true,
    confirmedNotVaccinated: true,
    immune: true,
    doctorAdvisedAgainst: true,
    postponedUntil: true,
    declined: true,
  }),
  createdAt: day,
  until: optional(day),
});
const declaration: Read<Schema["Declaration"]> = (value) => {
  const checked = declarationMembers(value);
  if ((checked.kind === "postponedUntil") !== (checked.until !== undefined)) refuse();
  return checked;
};

const pregnancyMembers = record<Schema["Pregnancy"]>({
  status: oneOf<Schema["Pregnancy"]["status"]>({ pregnant: true, planning: true }),
  dueDate: optional(day),
  setAt: day,
});
const pregnancy: Read<Schema["Pregnancy"]> = (value) => {
  const checked = pregnancyMembers(value);
  if ((checked.status === "pregnant") !== (checked.dueDate !== undefined)) refuse();
  return checked;
};

const profileMembers = record<WithMember<Schema["DataFileProfile"], "doses", GuestDose[]>>({
  id: uuid,
  nickname: nonempty,
  is_self: (value) => (typeof value === "boolean" ? value : refuse()),
  birth: recalled(birthMembers),
  sex: optional(oneOf<Schema["Sex"]>({ male: true, female: true })),
  historyStatus: oneOf<Schema["HistoryStatus"]>({
    notFinished: true,
    forgotChildhood: true,
    notVaccinated: true,
    finished: true,
  }),
  historyStatusAt: day,
  doses: list(dose),
  declarations: list(declaration),
  pregnancy: optional(pregnancy),
});
const profile: Read<GuestProfile> = (value) => {
  const checked = profileMembers(value);
  checked.doses = unique(checked.doses, identified).toSorted(by(identified));
  checked.declarations = unique(checked.declarations, declared).toSorted(by(declared));
  return checked;
};

const file = record<WithMember<Schema["DataFile"], "profiles", GuestProfile[]>>({
  schemaVersion: (value) => (value === dataFileVersion ? value : refuse()),
  exported_at: fileDay,
  profiles: list(profile),
});

/** Rebuilds a data file without applying the entry rules of today (SAD §6.3, spec F01.7). */
export function readDataFile(
  bytes: BufferSource,
): { day: string; profiles: GuestProfile[] } | undefined {
  try {
    const { exported_at, profiles } = file(
      JSON.parse(new TextDecoder("utf-8", { fatal: true }).decode(bytes)),
    );
    const sorted = unique(profiles, identified).toSorted(by(identified));
    const doses = new Set<string>();
    let hasSelf = false;
    for (const { is_self, doses: records } of sorted) {
      if (is_self && hasSelf) refuse();
      hasSelf ||= is_self;
      for (const { id: doseId } of records) {
        if (doses.has(doseId)) refuse();
        doses.add(doseId);
      }
    }
    return { day: exported_at, profiles: sorted };
  } catch {
    return undefined;
  }
}

/** Compares the file's canonical content, ignoring whose profile it is (spec F01.7). */
export function sameContent(saved: GuestProfile, incoming: GuestProfile): boolean {
  try {
    const { is_self: _saved, ...before } = profile(saved);
    const { is_self: _incoming, ...after } = incoming;
    return JSON.stringify(before) === JSON.stringify(after);
  } catch {
    return false;
  }
}
