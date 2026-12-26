import { type ReactNode, useEffect, useMemo, useRef, useState } from "react";
import { Link } from "react-router";
import { recordsNotInCatalog } from "../../advice";
import { dateText } from "../../advice/item";
import type { GuestProfile } from "../../guest";
import { primaryButton, secondaryButton, textLink } from "../button";
import { useTakesTaps } from "../double-tap";
import { ErrorText } from "../error-text";
import { newVersion } from "../store-failure";
import { AdviceGroups } from "./advice-groups";
import { ProfileLines } from "./advice-lines";
import { type Failure, viewOf } from "./advice-state";
import { useAdviceState } from "./use-advice-state";
import { useAnswers } from "./use-answers";

/** In the words of spec F05.14. */
const failures: Record<Failure, string> = {
  retry: "Không tải được phần tính gợi ý. Dữ liệu của bạn vẫn còn trên thiết bị này.",
  code: "Không tải được phần tính gợi ý. Hãy kiểm tra kết nối mạng rồi tải lại trang.",
  reload: newVersion,
  input:
    "Không tính được gợi ý từ dữ liệu của hồ sơ này. Hãy kiểm tra ngày sinh trong hồ sơ và ngày giờ trên thiết bị.",
  bug: "VaxBook gặp lỗi nên không tính được gợi ý. Dữ liệu của bạn vẫn còn trên thiết bị này.",
};

/** Lines that a screen reader announces: it does so for a change, not for what is there at first. */
function Announced({ children }: { children: ReactNode }) {
  const [shown, setShown] = useState(false);
  // oxlint-disable-next-line react/set-state-in-effect -- after the empty line is on the page
  useEffect(() => setShown(true), []);
  return <div aria-live="polite">{shown && children}</div>;
}

/** The advice for a profile, or why there is none. The disclaimer is accepted. */
export function Advice({ profile }: { profile: GuestProfile }) {
  const { state, retry } = useAdviceState();
  const notice = useRef<HTMLDivElement>(null);
  const { today } = state;
  const view = useMemo(() => viewOf(state, profile), [state, profile]);
  const failure = view.status === "failed" ? view.failure : undefined;
  const advice = view.status === "advice" ? view : undefined;
  const { outcome, answer } = useAnswers(notice);
  // Other items under the finger. A tap could answer for the wrong disease.
  const viewSeen = useTakesTaps(view);
  const outcomeSeen = useTakesTaps(outcome);
  const lostRecords = advice ? recordsNotInCatalog(profile, advice.engine.snapshot) : [];
  return (
    <>
      {advice?.engine.snapshot.illustrative && (
        <p className="mt-6 rounded-xl border-l-4 border-primary bg-secondary px-4 py-3 font-bold">
          Đây là dữ liệu minh hoạ, chưa được kiểm chứng. Không dùng để quyết định tiêm.
        </p>
      )}
      <div ref={notice} tabIndex={-1} className="mt-6 outline-none">
        <Announced>
          {view.status === "loading" && <p>Đang tính gợi ý… Lần đầu có thể mất một lúc.</p>}
          {advice && (
            <p className="wrap-anywhere">
              {`Tính cho ngày ${dateText(today)}, theo bộ quy tắc ${advice.engine.ruleSetVersion}.`}
            </p>
          )}
          {advice && advice.engine.day !== today && (
            <p className="mt-2">
              {`Gợi ý này dùng bộ quy tắc tải ngày ${dateText(advice.engine.day)}, chưa cập nhật cho hôm nay.`}
            </p>
          )}
        </Announced>
        {failure && <ErrorText>{failures[failure]}</ErrorText>}
        {/* No item is there to tell it. */}
        {failure && outcome && outcome.kind !== "saved" && <ErrorText>{outcome.text}</ErrorText>}
        {state.failure === "retry" && (
          <button
            type="button"
            className={`${secondaryButton} mt-3`}
            onClick={() => {
              retry();
              // The button goes away, and the focus would be lost.
              notice.current?.focus();
            }}
          >
            Thử lại
          </button>
        )}
        {(failure === "code" || failure === "reload") && (
          <button
            type="button"
            className={`${primaryButton} mt-3`}
            onClick={() => window.location.reload()}
          >
            Tải lại trang
          </button>
        )}
      </div>
      {/* They are about the advice, so not beside a failure. */}
      {!failure && <ProfileLines profile={profile} today={today} />}
      {advice?.leftOut && (
        <p className="mt-4">
          Có mũi tiêm cho bệnh không còn trong danh mục, nên không có gợi ý cho bệnh đó.
        </p>
      )}
      {lostRecords.length > 0 && (
        <div className="mt-4">
          <p>Có ghi nhận cho bệnh không còn trong danh mục, nên không được dùng cho gợi ý nào.</p>
          {lostRecords.map(({ disease, text }) => (
            <Link
              key={disease}
              to={`benh/${disease}`}
              className={`${textLink} mt-2 flex text-left`}
            >
              {text}
            </Link>
          ))}
        </div>
      )}
      {advice && (
        <div className={viewSeen && outcomeSeen ? "" : "pointer-events-none"}>
          <AdviceGroups
            groups={advice.groups}
            question={
              profile.is_self
                ? "Bạn đã từng tiêm chưa?"
                : `“${profile.nickname}” đã từng tiêm chưa?`
            }
            outcome={outcome}
            onAnswer={answer}
          />
        </div>
      )}
    </>
  );
}
