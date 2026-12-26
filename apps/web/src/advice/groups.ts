import type { Assessment, NextDose, Output, Snapshot } from "../contracts/ruleset.gen";
import type { GuestDeclaration, GuestProfile } from "../guest";
import {
  type Block,
  type Bucket,
  dateText,
  datedPlaces,
  dosesOf,
  inPregnancy,
  isAssumedDue,
  isSuspended,
  type Item,
  nameOf,
} from "./item";
import { reasonLines } from "./reasons";
import { recordChoices, recordLines, recordOf } from "./records";

/** What the advice says about one disease. */
export interface AdviceItem {
  /** The ID of the disease. */
  id: string;
  name: string;
  lines: string[];
  /**
   * The link to the page for this disease (spec F05.14): "add" with nothing
   * recorded, "change" with a record. Without one there is nothing to do there.
   */
  recordLink?: "add" | "change";
  /**
   * Present when the item asks "Bạn đã từng tiêm chưa?" ("Have you ever been
   * vaccinated?", spec F03.6, F05.13). `record` is the record of the disease that
   * this advice rests on, if it has one: an answer is stored only while the
   * disease still has that record, or none.
   */
  question?: { record?: GuestDeclaration };
}

export interface AdviceGroup {
  heading: string;
  /** Apart from the heading, because assistive technology must not read it. */
  emoji?: string;
  /** Whether it starts collapsed, unless it has a live-vaccine note (spec F05.4a). */
  isBlock: boolean;
  hasLiveVaccineNote: boolean;
  items: AdviceItem[];
  /** The group inside the unclear one, when it has items. */
  askDoctor?: { heading: string; items: AdviceItem[] };
}

// In the order of the page (spec F05.13).
const buckets: Record<Bucket, { emoji: string; heading: string }> = {
  overdue: { emoji: "🔴", heading: "Quá hạn / cần tiêm bù" },
  due: { emoji: "🟠", heading: "Đến hạn" },
  upcoming: { emoji: "🟡", heading: "Sắp tới" },
  unknown: { emoji: "⚪", heading: "Chưa rõ" },
  complete: { emoji: "✅", heading: "Đã hoàn thành" },
};
const blocks: Record<Block, string> = {
  notYetScheduled: "Chưa tới lịch tiêm",
  outOfAge: "Không còn trong độ tuổi tiêm — hỏi bác sĩ",
  infoOnly: "Chỉ lưu trữ — không nhắc lịch",
  acknowledged: "Đã ghi nhận",
  pregnancyDeferred: "Hoãn trong thai kỳ — hỏi bác sĩ",
  inPregnancy,
};
const places = [
  ...Object.entries(buckets).map(([place, texts]) => ({ place, isBlock: false, ...texts })),
  ...Object.entries(blocks).map(([place, heading]) => ({ place, isBlock: true, heading })),
];

/** The line of the next dose and that of its date (spec F05.4, F05.4a, F05.7, F05.12). */
function nextDoseLines({ number, earliest, due }: NextDose, item: Item): string[] {
  const { place, codes, today, pregnant } = item;
  const booster = codes.has("BOOSTER_DUE");
  const month = dateText(due.slice(0, 7));
  if (pregnant && codes.has("POSTPARTUM_ASK_DOCTOR")) {
    return [
      place === "complete"
        ? "Đang theo phác đồ — mũi tiếp: sau sinh, hỏi bác sĩ"
        : "Sau sinh — hỏi bác sĩ",
    ];
  }
  if (place === "complete") {
    return [
      booster ? `Mũi nhắc lại dự kiến ${month}` : `Đang theo phác đồ — mũi tiếp dự kiến ${month}`,
    ];
  }
  if (place === "notYetScheduled") {
    if (today < earliest) return [`Chưa tới tuổi tiêm — dự kiến ${month}`];
    return [`Theo lịch khuyến cáo — dự kiến ${month}${pregnant ? "" : ", hiện đã có thể tiêm"}`];
  }
  return [
    booster ? "Mũi nhắc lại" : `Mũi ${number}`,
    ...(isAssumedDue(item) ? [] : [`Ngày đến hạn: ${dateText(due)}`]),
  ];
}

function linesOf(item: Item): string[] {
  const { assessment, place, codes, snapshot, pregnant } = item;
  const { nextDose, products, estimated } = assessment;
  const dated = nextDose && datedPlaces.includes(place);
  const lines = dated ? nextDoseLines(nextDose, item) : [];
  if (products) {
    lines.push(`Vaccine: ${products.map((id) => nameOf(snapshot.products, id)).join(", ")}`);
  } else if (pregnant && ["overdue", "due", "upcoming"].includes(place)) {
    lines.push("Đang mang thai — hỏi bác sĩ vaccine này có dùng được không");
  }
  // A typed name counts as no product, so a series that it completes goes on (spec F05.3).
  if (dated && codes.has("SAFEST_SERIES") && dosesOf(item).some((dose) => dose.freeProduct)) {
    lines.push(
      "Chưa đối chiếu được tên vaccine đã nhập với danh mục — hỏi bác sĩ có cần thêm mũi này không",
    );
  }
  lines.push(...reasonLines(item), ...recordLines(item));
  if (estimated && !codes.has("SUSPENDED")) lines.push("⚠️ dựa trên thông tin ước lượng");
  return [...new Set(lines)];
}

const asksDoctor = (item: Item) =>
  item.place === "unknown" && item.codes.has("FORGOT_CHILDHOOD") && !isSuspended(item);

/**
 * The engine marks these diseases itself: a certain adult, with no dose and no
 * history record. It keeps the mark where a suspension or a block wins, and
 * there nothing is asked.
 */
const asksIfVaccinated = (item: Item) =>
  item.place === "unknown" &&
  !isSuspended(item) &&
  item.assessment.reasons?.some(
    (reason) =>
      (reason.code === "NOT_ENTERED" || reason.code === "FORGOT_CHILDHOOD") &&
      reason.params?.variant === "everVaccinated",
  );

function recordLink(item: Item): AdviceItem["recordLink"] {
  if (recordOf(item)) return "change";
  const { assessment, profile, snapshot } = item;
  return recordChoices(assessment.disease, profile, snapshot).offered.length > 0
    ? "add"
    : undefined;
}

const shown = (items: Item[]): AdviceItem[] =>
  items.map((item) => {
    const id = item.assessment.disease;
    const link = recordLink(item);
    return {
      id,
      name: nameOf(item.snapshot.diseases, id),
      lines: linesOf(item),
      ...(link ? { recordLink: link } : {}),
      ...(asksIfVaccinated(item) ? { question: { record: recordOf(item) } } : {}),
    };
  });

/**
 * Every disease of the rule set in the group that the engine gave it, with its
 * finished lines. Empty groups are left out.
 */
export function groupAdvice(
  { today, assessments }: Output,
  profile: GuestProfile,
  snapshot: Snapshot,
): AdviceGroup[] {
  const { status, dueDate = "" } = profile.pregnancy ?? {};
  const pregnant = status === "pregnant" && today <= dueDate;

  const itemOf = (assessment: Assessment): Item => {
    const place = assessment.bucket ?? assessment.block;
    if (!place) throw new Error(`no bucket or block for ${assessment.disease}`);
    const codes = new Set(assessment.reasons?.map(({ code }) => code));
    return { assessment, place, codes, profile, snapshot, today, pregnant };
  };
  const missing = snapshot.diseases.find(
    ({ id }) => !assessments.some(({ disease }) => disease === id),
  );
  if (missing) throw new Error(`no assessment for ${missing.id}`);
  const items = assessments.map(itemOf);

  return places.flatMap(({ place, ...texts }) => {
    const own = items.filter((item) => item.place === place);
    if (own.length === 0) return [];
    const asked = own.filter(asksDoctor);
    return {
      ...texts,
      hasLiveVaccineNote: own.some(({ codes }) => codes.has("LIVE_VACCINE_BEFORE_PREGNANCY")),
      items: shown(own.filter((item) => !asksDoctor(item))),
      ...(asked.length > 0
        ? { askDoctor: { heading: "Nên hỏi bác sĩ hoặc xét nghiệm", items: shown(asked) } }
        : {}),
    };
  });
}
