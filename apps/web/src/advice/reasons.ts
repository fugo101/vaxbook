import type { Reason } from "../contracts/ruleset.gen";
import type { GuestDose } from "../guest";
import { dateText, datedPlaces, dosesOf, isAssumedDue, type Item, nameOf } from "./item";

/** Where a reason shows and what it says. */
interface Row {
  on: readonly Item["place"][] | "everywhere";
  text: string;
}

// The codes that show only here are those of `ReasonCode.blocks` in engine/reasons.go.
const unclear = ["unknown"] as const;
const either = [...unclear, ...datedPlaces];

// The date of a last day belongs to a result that an unclear item does not show. A
// birth date that is not exact says this in its own line.
const ageLimit: Row = {
  on: unclear,
  text: "Bệnh này có giới hạn tuổi tiêm, có thể sắp hết — hỏi bác sĩ sớm",
};

/**
 * The table of spec F05.13. `null` is a reason that another line or the heading
 * tells already.
 */
function rowOf(reason: Reason, item: Item): Row | null {
  const { place, codes, pregnant } = item;
  // Then a reason can hold for only some of the possible birth dates.
  const imprecise = codes.has("BIRTH_DATE_IMPRECISE");
  // While pregnant this note replaces every date (spec F05.7).
  const noDate = pregnant && codes.has("POSTPARTUM_ASK_DOCTOR");
  switch (reason.code) {
    case "BIRTH_DATE_IMPRECISE": {
      const hint =
        reason.params.hint === "birthMonth"
          ? "Nhập tháng sinh để gợi ý chính xác hơn"
          : "Nhập ngày sinh đầy đủ";
      const limited =
        codes.has("DUE_CAPPED_BY_MAX_AGE") ||
        codes.has("SERIES_MAY_NOT_COMPLETE") ||
        codes.has("OUT_OF_AGE");
      const limit = " — bệnh này có giới hạn tuổi tiêm, có thể sắp hết hoặc đã quá";
      return { on: unclear, text: limited ? hint + limit : hint };
    }
    case "NO_BIRTH_DATE":
      return {
        on: unclear,
        text: "Chưa có ngày sinh nên chưa tính được lịch — nhập ngày sinh trong hồ sơ",
      };
    case "INVALID_DATE":
    case "OUT_OF_RANGE":
    case "UNEXPECTED_VALUE":
      return {
        on: unclear,
        text: `${doseText(reason.params.dose, item)}: ngày tiêm không hợp lệ — sửa lại ngày tiêm`,
      };
    case "DATE_IN_FUTURE":
      return {
        on: unclear,
        text: `${doseText(reason.params.dose, item)}: ngày tiêm sau hôm nay — kiểm tra lại ngày tiêm`,
      };
    case "DATE_BEFORE_BIRTH":
      return {
        on: unclear,
        text: `${doseText(reason.params.dose, item)}: ngày tiêm sớm hơn ngày sinh — kiểm tra lại ngày tiêm hoặc ngày sinh`,
      };
    case "UNKNOWN_PRODUCT":
      return {
        on: unclear,
        text: `${doseText(reason.params.dose, item)}: vaccine đã ghi không có trong danh mục hiện tại — nhập lại tên vaccine theo sổ tiêm`,
      };
    case "OVERLAPPING_ESTIMATED_DATES":
      return {
        on: unclear,
        text: "Không rõ mũi nào tiêm trước — nhập ngày chính xác hơn hoặc số thứ tự của các mũi",
      };
    case "NUMBERING_CONFLICT":
      return {
        on: unclear,
        text: "Số thứ tự mũi bị trùng hoặc không khớp với ngày tiêm — kiểm tra lại số thứ tự và ngày tiêm",
      };
    case "DOSE_INVALID":
      return {
        on: unclear,
        text: `${doseText(reason.params.dose, item)}: có thể sớm hơn khuyến cáo — hỏi bác sĩ có cần tiêm lại không`,
      };
    case "DOSE_AFTER_MAX_AGE": {
      const given = imprecise ? "có thể đã tiêm" : "tiêm";
      return {
        on: unclear,
        text: `${doseText(reason.params.dose, item)}: ${given} sau độ tuổi khuyến cáo — hỏi bác sĩ`,
      };
    }
    case "DOSE_POSSIBLY_INVALID":
      return {
        on: unclear,
        text: `${doseText(reason.params.dose, item)}: chưa chắc đúng độ tuổi hoặc khoảng cách khuyến cáo — kiểm tra ngày của các mũi và ngày sinh, hoặc hỏi bác sĩ`,
      };
    case "DOSE_POSSIBLY_EXTRA":
      return {
        on: unclear,
        text: `${doseText(reason.params.dose, item)}: bổ sung ngày tiêm, tên vaccine của mũi này hoặc ngày sinh để tính lịch`,
      };
    case "PREVIOUS_DOSE_DATE_UNKNOWN":
      return {
        on: unclear,
        text: `${doseText(reason.params.dose, item)}: cần kiểm tra sổ tiêm / hỏi bác sĩ`,
      };
    case "CHECK_PRODUCT_NAME":
      return { on: unclear, text: "Kiểm tra tên vaccine trong sổ tiêm" };
    case "MIXED_PRODUCTS":
      return {
        on: unclear,
        text: "Chưa rõ áp dụng lịch của loại vaccine nào cho các mũi đã tiêm — hỏi bác sĩ",
      };
    case "OUT_OF_AGE_UNCERTAIN":
      return {
        on: unclear,
        text: `Có thể đã quá tuổi tiêm mũi tiếp theo — nhập ngày tiêm chính xác của mũi ${reason.params.numbers.join(", ")} để biết`,
      };
    case "NO_SERIES_IN_EFFECT":
      return { on: unclear, text: "VaxBook hiện không có lịch tiêm cho bệnh này" };
    case "CATCH_UP_ASK_DOCTOR":
      return {
        on: unclear,
        text: `${imprecise ? "Có thể cần lịch" : "Lịch"} tiêm bù — hỏi bác sĩ`,
      };
    case "RULE_CHANGE_PENDING":
      return {
        on: unclear,
        text: `Khuyến cáo ${imprecise ? "có thể " : ""}sắp thay đổi — hỏi bác sĩ`,
      };
    case "NOT_ENTERED":
      return {
        on: unclear,
        text: `Chưa nhập${dosesOf(item).length > 0 ? " mũi tiếp theo" : ""} — kiểm tra sổ tiêm`,
      };
    case "DECLARED_UNKNOWN":
      return {
        on: unclear,
        text: "Chưa rõ đã tiêm hay chưa — bác sĩ có thể chỉ định xét nghiệm kháng thể hoặc tiêm bù",
      };
    case "SUSPENDED":
      return { on: unclear, text: "Tạm ngưng tính lịch — tham khảo bác sĩ" };
    case "DUE_CAPPED_BY_MAX_AGE":
      if (place === "unknown") return imprecise ? null : ageLimit;
      if (noDate) return null;
      return { on: datedPlaces, text: `Hạn chót ${dateText(reason.params.lastDay)}` };
    case "SERIES_MAY_NOT_COMPLETE": {
      if (place === "unknown") return imprecise ? null : ageLimit;
      const warning = "Có thể không kịp đủ phác đồ — hỏi bác sĩ sớm.";
      const lastDay = ` Mũi này chỉ còn tiêm được đến hết ngày ${dateText(reason.params.lastDay)}`;
      return { on: datedPlaces, text: noDate ? warning : warning + lastDay };
    }
    case "BOOSTER_DUE":
      // The line of the next dose tells the rest.
      if (codes.has("COMPLETE")) {
        const undated = dosesOf(item).some(({ date }) => date.precision === "unknown");
        if (!isAssumedDue(item) || !undated) return null;
        return {
          on: datedPlaces,
          text: "Có mũi tiêm không nhớ ngày nên tạm tính như đã đến hạn — nhập ngày tiêm nếu biết, hoặc hỏi bác sĩ",
        };
      }
      return {
        on: datedPlaces,
        text: "Chưa rõ lịch sử tiêm nên tạm tính như đã tiêm đủ các mũi cơ bản — kiểm tra sổ tiêm, hoặc hỏi bác sĩ có cần tiêm từ đầu không",
      };
    case "ALTERNATIVE_PLANS":
      return { on: datedPlaces, text: "Có nhiều lịch tiêm cho mũi này — hỏi bác sĩ" };
    case "SAFEST_SERIES": {
      const names = new Set(
        reason.params.candidates.map(({ product }) =>
          product ? nameOf(item.snapshot.products, product) : "lịch chung",
        ),
      );
      const compared = names.size > 1 ? ` Đã so các lịch: ${[...names].join(", ")}` : "";
      return {
        on: datedPlaces,
        text: `Mỗi loại vaccine có thể có lịch riêng. VaxBook tính theo hướng an toàn nhất: nhiều mũi nhất, khoảng cách dài nhất.${compared}`,
      };
    }
    case "AGE_AT_START_UNCERTAIN":
      return {
        on: datedPlaces,
        text: "Chưa chắc phác đồ nào đúng với tuổi lúc tiêm mũi đầu — hỏi bác sĩ",
      };
    case "INTERVAL_UNVERIFIABLE":
      return {
        on: datedPlaces,
        text: `${doseText(reason.params.dose, item)}: không kiểm tra được khoảng cách — đối chiếu sổ tiêm`,
      };
    case "PRODUCT_NOT_IN_CATALOG":
      return {
        on: datedPlaces,
        text: "Chưa đối chiếu được tên vaccine đã nhập với danh mục — hỏi bác sĩ đã đủ mũi chưa",
      };
    case "PRE_PREGNANCY":
      return {
        on: datedPlaces,
        text: `Nên tiêm xong ít nhất ${leadTime(item)} trước khi mang thai`,
      };
    case "POSTPARTUM_ASK_DOCTOR":
      // While pregnant it stands in the line of the next dose.
      if (pregnant) return null;
      return { on: datedPlaces, text: "Sau sinh — hỏi bác sĩ" };
    case "IMPLIED_EARLIER_DOSES":
      return {
        on: either,
        text: `Tính như đã tiêm mũi ${reason.params.numbers.join(", ")} dù chưa có trong lịch sử — kiểm tra lại số thứ tự mũi`,
      };
    case "SWITCHED_PRODUCT":
      return { on: either, text: "Đổi loại vaccine giữa chừng — hỏi bác sĩ" };
    case "LIVE_VACCINE_BEFORE_PREGNANCY":
      return {
        on: "everywhere",
        text: "Có thể đã tiêm vaccine sống gần hoặc trong thai kỳ — hỏi bác sĩ",
      };
    case "IN_PREGNANCY":
      return { on: ["infoOnly"], text: "Trong thai kỳ — hỏi bác sĩ về thời điểm" };
    case "DECLARED_IMMUNE":
      return { on: ["acknowledged"], text: "Đã có miễn dịch (xét nghiệm / đã mắc)" };
    case "DECLARED_DOCTOR_ADVISED_AGAINST":
      return { on: ["acknowledged"], text: "Bác sĩ khuyên không tiêm" };
    case "DECLARED_POSTPONED_UNTIL":
      return { on: ["acknowledged"], text: `Hoãn đến ${dateText(postponedUntil(item))}` };
    case "DECLARED_DECLINED":
      return { on: ["acknowledged"], text: "Tôi chọn không tiêm lúc này" };
    case "FORGOT_CHILDHOOD":
    case "COMPLETE":
    case "ON_TRACK":
    case "OUT_OF_AGE":
    case "INFO_ONLY":
    case "PREGNANCY_DEFERRED":
    case "FIRST_DOSE_DATE_ASSUMED":
      return null;
    default:
      return noRow(reason);
  }
}

/** A code of a newer engine. Leaving one out of the table does not compile. */
function noRow(reason: never): never {
  throw new Error(`no text for the reason ${JSON.stringify(reason)}`);
}

/** The lines of the reasons that show on the item, in the engine's order. */
export function reasonLines(item: Item): string[] {
  // What a suspension masks rests on what is suspended. The note about a live
  // vaccine rests on a dose record, so it stays true (spec F05.11).
  const suspended = item.place === "unknown" && item.codes.has("SUSPENDED");
  return (item.assessment.reasons ?? [])
    .filter(
      ({ code }) => !suspended || code === "SUSPENDED" || code === "LIVE_VACCINE_BEFORE_PREGNANCY",
    )
    .flatMap((reason) => {
      const row = rowOf(reason, item);
      return row && (row.on === "everywhere" || row.on.includes(item.place)) ? [row.text] : [];
    });
}

const datePrefix = { day: "ngày", month: "tháng", year: "năm" };

const doseDate = ({ date: { precision, value } }: GuestDose) =>
  precision === "unknown" || !value
    ? "không nhớ ngày"
    : `${datePrefix[precision]} ${dateText(value)}`;

/** The dose of a reason, by its date: on a card about a disease "mũi này" names none. */
function doseText(id: string, item: Item): string {
  const doses = dosesOf(item);
  const dose = doses.find((other) => other.id === id);
  if (!dose) throw new Error(`the profile has no dose ${id} for ${item.assessment.disease}`);
  const when = doseDate(dose);
  const sameDate = doses.some((other) => other !== dose && doseDate(other) === when);
  return `Mũi tiêm ${when}${sameDate && dose.freeProduct ? ` (${dose.freeProduct})` : ""}`;
}

const units = new Map([
  ["D", "ngày"],
  ["W", "tuần"],
  ["M", "tháng"],
  ["Y", "năm"],
]);

/** The lead time of the rule in effect today: the reason holds none (SAD §5.4). */
function leadTime({ assessment: { disease }, snapshot, today }: Item): string {
  const rule = snapshot.rules?.find(
    ({ kind, disease: other, validFrom = "", validTo }) =>
      kind === "prePregnancy" &&
      other === disease &&
      validFrom <= today &&
      (!validTo || today < validTo),
  );
  const [, count, unit = ""] = /^P(\d+)([DWMY])$/.exec(rule?.leadTime ?? "") ?? [];
  if (!count) throw new Error(`the rule set has no lead time for ${disease}`);
  return `${count} ${units.get(unit)}`;
}

/** The day of the stored declaration: the reason holds none (SAD §5.4). */
function postponedUntil({ assessment: { disease }, profile }: Item): string {
  const until = profile.declarations.find((other) => other.disease === disease)?.until;
  if (!until) throw new Error(`the profile does not postpone ${disease}`);
  return until;
}
