import { Link } from "react-router";
import { dateText } from "../../advice/item";
import type { GuestProfile } from "../../guest";
import { textLink } from "../button";
import { offersPregnancy } from "./offers-pregnancy";

/** For whom the advice is (spec F05.7). The engine takes no status as not pregnant. */
function pregnancyLine({ pregnancy }: GuestProfile, today: string) {
  if (!pregnancy) {
    return "Gợi ý này tính cho người không mang thai. Nếu đang mang thai hoặc dự định mang thai, hãy ghi vào hồ sơ.";
  }
  const { status, dueDate = "" } = pregnancy;
  if (status === "planning") {
    return "Đã ghi: dự định mang thai. Gợi ý này tính cho người chưa mang thai; nếu đã mang thai, hãy sửa lại.";
  }
  return today <= dueDate
    ? `Đã ghi: đang mang thai, ngày dự sinh ${dateText(dueDate)}. Hỏi bác sĩ trước khi tiêm bất kỳ vaccine nào.`
    : `Ngày dự sinh ${dateText(dueDate)} đã qua, nên gợi ý này tính cho người không còn mang thai. Nếu đang mang thai, hãy cập nhật ngày dự sinh.`;
}

/** What the advice assumes about the profile, and how to correct it. */
export function ProfileLines({ profile, today }: { profile: GuestProfile; today: string }) {
  return (
    <>
      {offersPregnancy(profile, today) && (
        <div className="mt-4">
          <p>{pregnancyLine(profile, today)}</p>
          <Link to={`/ho-so/${profile.id}/mang-thai`} className={textLink}>
            Thông tin mang thai
          </Link>
        </div>
      )}
      {profile.historyStatus === "notFinished" && (
        <p className="mt-4">
          Hồ sơ này ở trạng thái “Chưa nhập xong”, nên mũi còn thiếu chỉ hiện là “Chưa nhập”, kể cả
          khi đã quá hạn. Khi đã nhập đủ các mũi, hãy chọn “Tôi đã nhập xong” trong “Lịch sử tiêm”.
        </p>
      )}
    </>
  );
}
