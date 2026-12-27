import type { GuestProfile } from "../src/guest";

export const id = (n: number) => `019b0000-0000-7000-8000-${String(n).padStart(12, "0")}`;

/** A file with the members the account writer can send (SAD §6.3). */
export function dataFile() {
  const profiles: GuestProfile[] = [
    {
      id: id(1),
      nickname: " Bé Na ",
      is_self: false,
      birth: { precision: "day", value: "2020-05-01" },
      sex: "female",
      historyStatus: "notFinished",
      historyStatusAt: "2025-03-01",
      doses: [
        {
          id: id(11),
          diseases: ["measles", "pertussis"],
          product: "rotarix",
          date: { precision: "day", value: "2021-06-01" },
          doseNumbers: { measles: 1, pertussis: 2 },
          place: "",
          lot: "  ",
          note: " Ghi chú ",
        },
        {
          id: id(12),
          diseases: ["measles"],
          date: { precision: "month", value: "2022-02" },
          freeProduct: "  Vaccine khác  ",
        },
      ],
      declarations: [
        { disease: "measles", kind: "declined", createdAt: "2026-10-01" },
        {
          disease: "pertussis",
          kind: "postponedUntil",
          createdAt: "2026-10-01",
          until: "2027-01-01",
        },
      ],
      pregnancy: { status: "pregnant", dueDate: "2027-03-01", setAt: "2026-06-01" },
    },
    {
      id: id(2),
      nickname: "Mẹ",
      is_self: false,
      birth: { precision: "none" },
      historyStatus: "finished",
      historyStatusAt: "2025-03-01",
      doses: [],
      declarations: [],
      pregnancy: { status: "planning", setAt: "2025-04-01" },
    },
  ];
  return { schemaVersion: 1, exported_at: "2026-12-26T18:30:00.123456Z", profiles };
}

export const fileBytes = (file: unknown) => new TextEncoder().encode(JSON.stringify(file));

type Fixture = ReturnType<typeof dataFile>;
type AcceptedFile = {
  name: string;
  file: Fixture;
  bytes?: Uint8Array<ArrayBuffer>;
  expected?: GuestProfile[];
  futureBirth?: true;
};

export const acceptedFiles: AcceptedFile[] = [{ name: "an account data file", file: dataFile() }];

export function first<T>(items: readonly T[]): T {
  const [item] = items;
  if (item === undefined) throw new Error("the fixture needs an item");
  return item;
}

function variant(name: string, change: (profile: GuestProfile) => void, futureBirth?: true) {
  const file = dataFile();
  change(first(file.profiles));
  acceptedFiles.push({ name, file, ...(futureBirth && { futureBirth }) });
}

variant("a dose before birth", ({ doses }) => {
  first(doses).date = { precision: "day", value: "2019-12-31" };
});
variant("a dose after today", ({ doses }) => {
  first(doses).date = { precision: "year", value: "2199" };
});
variant(
  "a birth after today",
  (profile) => {
    profile.birth = { precision: "month", value: "2027-01" };
  },
  true,
);
variant("a past due date", (profile) => {
  profile.pregnancy = { status: "pregnant", dueDate: "2026-12-01", setAt: "2026-06-01" };
});
variant("a due date more than ten months ahead", (profile) => {
  profile.pregnancy = { status: "pregnant", dueDate: "2028-12-01", setAt: "2026-06-01" };
});
variant("a lapsed postponement", ({ declarations }) => {
  declarations[1] = {
    disease: "pertussis",
    kind: "postponedUntil",
    createdAt: "2025-10-01",
    until: "2025-12-01",
  };
});
variant("recorded days after today", (profile) => {
  profile.historyStatusAt = "2027-01-01";
  first(profile.declarations).createdAt = "2027-02-01";
  profile.pregnancy = { status: "pregnant", setAt: "2027-03-01", dueDate: "2027-04-01" };
});
variant("disease and product IDs outside the rule set", (profile) => {
  const dose = first(profile.doses);
  dose.product = "removed-product";
  dose.diseases = ["measles", "removed-disease"];
  dose.doseNumbers = { measles: 1 };
  profile.declarations.push({
    disease: "removed-disease",
    kind: "immune",
    createdAt: "2026-10-01",
  });
});
variant("constructor as a numbered and unnumbered disease", ({ doses }) => {
  const dose = first(doses);
  dose.diseases = ["constructor", "measles", "pertussis"];
  dose.doseNumbers = { constructor: 999, measles: 1 };
  const second = first(doses.slice(1));
  second.diseases = ["constructor", "measles"];
  second.doseNumbers = { measles: 1 };
});
variant("one space as a nickname and as a free product", (profile) => {
  profile.nickname = " ";
  first(profile.doses.slice(1)).freeProduct = " ";
});
variant("an empty dose number map", ({ doses }) => {
  first(doses).doseNumbers = {};
});
variant("dates at the lower bound", (profile) => {
  profile.birth = { precision: "year", value: "1900" };
  profile.historyStatusAt = "1900-01-01";
});
acceptedFiles.push({
  name: "an account file with no profiles",
  file: { ...dataFile(), profiles: [] },
});
acceptedFiles.push({
  name: "an offset and long fractional seconds",
  file: { ...dataFile(), exported_at: "2026-12-26T12:30:00.123456789123-06:00" },
});
acceptedFiles.push({
  name: "a UTF-8 byte order mark",
  file: dataFile(),
  bytes: new TextEncoder().encode("\uFEFF" + JSON.stringify(dataFile())),
});
acceptedFiles.push({
  name: "the last of two JSON members",
  file: dataFile(),
  bytes: new TextEncoder().encode(
    JSON.stringify(dataFile()).replace('"schemaVersion":1', '"schemaVersion":2,"schemaVersion":1'),
  ),
});

const withText = dataFile();
const withCleanText = dataFile();
first(withText.profiles).nickname = "\u0000 Bé \ud800 Na ";
first(withCleanText.profiles).nickname = " Bé \uFFFD Na ";
Object.assign(first(first(withText.profiles).doses), {
  lot: "\udc00",
  place: "\u0000",
  note: "\u0000  ",
});
Object.assign(first(first(withCleanText.profiles).doses), { lot: "\uFFFD", place: "", note: "  " });
first(first(withText.profiles).doses.slice(1)).freeProduct = "\u0000  \ud800 ";
first(first(withCleanText.profiles).doses.slice(1)).freeProduct = "  \uFFFD ";
acceptedFiles.push({
  name: "cleaned text without trimming",
  file: withText,
  expected: withCleanText.profiles,
});

const unsorted = dataFile();
const unsortedProfile = first(unsorted.profiles);
first(unsortedProfile.doses).diseases.reverse();
unsortedProfile.doses.reverse();
unsortedProfile.declarations.reverse();
unsorted.profiles.reverse();
acceptedFiles.push({
  name: "arrays in a different order",
  file: unsorted,
  expected: dataFile().profiles,
});
