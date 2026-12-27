import { dateText } from "../../advice/item";
import type { OpenedDataFile } from "../../guest";

const name = (nickname: string) => `“${nickname.replace(/\s+/gu, " ")}”`;

/** The summary for the profile list (spec F01.7). */
export function openSummary(result: OpenedDataFile): string {
  const lines = [
    result.addedProfiles
      ? `Đã thêm ${result.addedProfiles} hồ sơ, ${result.addedDoses} mũi tiêm.`
      : "Không có hồ sơ nào được thêm.",
  ];
  if (result.alreadyThere.length > 0) {
    lines.push(`Đã có sẵn trên thiết bị: ${result.alreadyThere.map(name).join(", ")}.`);
  }
  if (result.becameFamily !== undefined) {
    lines.push(
      `Đã thêm ${name(result.becameFamily)} như người thân. Nếu cần, hãy sửa biệt danh để khỏi nhầm.`,
    );
  }
  for (const { nickname, deviceDoses, fileDoses } of result.kept) {
    lines.push(
      `Giữ nguyên ${name(nickname)} trên thiết bị (${deviceDoses} mũi tiêm), khác với bản trong tệp tạo ngày ${dateText(result.day)} (${fileDoses} mũi tiêm).`,
    );
  }
  if (result.kept.length > 0) {
    lines.push("Muốn dùng bản trong tệp, hãy xoá hồ sơ đó trên thiết bị rồi mở lại tệp.");
  }
  return lines.join("\n");
}
