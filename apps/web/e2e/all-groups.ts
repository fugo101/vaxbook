import type { DoseRule, Series, Snapshot } from "../src/contracts/ruleset.gen";
import type { GuestDose, GuestProfile } from "../src/guest";

// A rule set and a profile that fill every group of the page on 25 December 2026.

const atAge = (offset: string): DoseRule => ({
  minAge: offset,
  recommended: { from: "birth", offset },
});
const after = (offset: string, minInterval = "P4W"): DoseRule => ({
  minInterval,
  recommended: { from: "previousDose", offset },
});

type Rest = Pick<Series, "stage" | "maxAgeComplete">;
const series = (disease: string, doses: [DoseRule, ...DoseRule[]], rest: Rest): Series => ({
  id: `${disease}-series`,
  disease,
  ...rest,
  plans: [{ id: "main", doses }],
});
const childhood: Rest = { stage: "childhood" };
const adult: Rest = { stage: "adult" };

export const allGroups: Snapshot = {
  version: "all-groups",
  illustrative: true,
  diseases: [
    { id: "overdue", name: "Bệnh quá hạn" },
    { id: "due", name: "Bệnh đến hạn" },
    { id: "upcoming", name: "Bệnh sắp tới" },
    { id: "unclear", name: "Bệnh chưa rõ" },
    { id: "ask", name: "Bệnh nên hỏi" },
    { id: "complete", name: "Bệnh đã xong" },
    { id: "later", name: "Bệnh chưa tới lịch" },
    { id: "aged", name: "Bệnh hết tuổi" },
    { id: "info", name: "Bệnh lưu trữ", scheduling: "infoOnly" },
    { id: "immune", name: "Bệnh đã miễn dịch" },
    // 90 letters without a space.
    { id: "live", name: `Bệnh ${"dài".repeat(30)}` },
    { id: "rsv", name: "Bệnh trong thai kỳ", scheduling: "pregnancyInfoOnly" },
  ],
  products: [{ id: "live-product", name: "Vắc xin sống", diseases: ["live"], live: true }],
  series: [
    series("overdue", [atAge("P2M"), after("P3M")], childhood),
    series("due", [atAge("P2M"), after("P3M")], childhood),
    series("upcoming", [atAge("P2M"), after("P4M", "P4M")], childhood),
    series("unclear", [atAge("P2M"), after("P3M")], childhood),
    series("ask", [atAge("P2M")], childhood),
    series("complete", [atAge("P2M")], childhood),
    series("later", [atAge("P60Y")], adult),
    series("aged", [atAge("P2M")], { stage: "childhood", maxAgeComplete: "P8M" }),
    series("immune", [atAge("P2M")], childhood),
    series("live", [atAge("P18Y"), after("P1M")], adult),
  ],
};

const dose = (id: string, disease: string, value: string): GuestDose => ({
  id,
  diseases: [disease],
  date: { precision: "day", value },
});

export const inAllGroups: Partial<GuestProfile> = {
  birth: { precision: "day", value: "1995-05-20" },
  sex: "female",
  historyStatus: "forgotChildhood",
  pregnancy: { status: "pregnant", dueDate: "2027-05-01", setAt: "2026-12-01" },
  doses: [
    dose("d1", "overdue", "2026-01-10"),
    dose("d2", "due", "2026-09-24"),
    dose("d3", "upcoming", "2026-09-10"),
    dose("d4", "complete", "1996-01-01"),
    // After the day of the test.
    dose("d5", "unclear", "2027-01-01"),
    dose("d6", "live", "2026-11-20"),
  ],
  declarations: [{ disease: "immune", kind: "immune", createdAt: "2026-12-01" }],
};
