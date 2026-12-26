import { newWarnings, nothingLeftToEnter } from "../../advice";
import type { Engine } from "../../engine/engine";
import type { Judge, Judged } from "../../guest";
import { todayInVietnam } from "../../today";

const leftNotFinished =
  "VaxBook không thấy còn mũi nào cần nhập, nên hồ sơ đã chuyển sang “Tôi đã nhập xong”. Từ nay mũi còn thiếu có thể hiện là quá hạn. Nếu vẫn còn mũi chưa nhập, hãy vào “Sửa hồ sơ” và chọn lại “Đã có mũi tiêm, tôi sẽ nhập”.";

/**
 * What one save of a guest asks of the engine: `judge` for the store, and `tell`
 * for the text after it, with a line for each thing to tell (spec F03.6, F04.4).
 * `doseId` is the dose of the dose form, the only save that warns. Unless
 * `keptEngine` gives one loaded for today, or when a call of it fails, the save
 * tells nothing more. Nor once the user has left the form, which aborts `signal`,
 * as nobody would read it on the page that the texts are for.
 */
export function judgedSave(
  keptEngine: () => Engine | undefined,
  { signal, doseId }: { signal?: AbortSignal; doseId?: string } = {},
) {
  let warnings: string[] = [];
  const judge: Judge = (before, after) => {
    const engine = keptEngine();
    // Rules or suspensions of today can be missing in one of another day.
    if (signal?.aborted || engine?.day !== todayInVietnam()) return false;
    try {
      if (doseId) warnings = newWarnings(engine, before, after, doseId, engine.day);
      return warnings.length === 0 && nothingLeftToEnter(engine, after, engine.day);
    } catch {
      return false;
    }
  };
  const tell = (text: string, { finishedHistory }: Judged) =>
    [
      text,
      ...(warnings.length > 0
        ? [
            "Nên kiểm tra lại:",
            ...warnings,
            "Nếu nhập nhầm, hãy chọn “Sửa” ở mũi tiêm cần sửa trong danh sách dưới đây.",
          ]
        : []),
      ...(finishedHistory ? [leftNotFinished] : []),
    ].join("\n");
  return { judge, tell };
}
