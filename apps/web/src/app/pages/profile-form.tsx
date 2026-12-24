import { type ReactNode, useEffect, useRef } from "react";
import { Form, Link, useActionData } from "react-router";
import type { GuestProfile } from "../../guest";
import { primaryButton, secondaryButton } from "../button";
import { Choice } from "../choice";
import { ErrorText } from "../error-text";
import { focusFirstWrong } from "../focus-first-wrong";
import { BirthDateField } from "./birth-date-field";
import { historyStatuses, type ProfileErrors } from "./read-profile";

/**
 * The fields of a profile (spec F03.1), empty or those of `profile`. The boxes
 * keep their own text, so a refused save leaves them as typed. Only the "Me" form
 * lets the browser fill in the user's own details (ACCESSIBILITY.md "Forms").
 */
export function ProfileForm({
  isSelf,
  profile,
  children,
}: {
  isSelf: boolean;
  profile?: GuestProfile;
  children: ReactNode;
}) {
  const answer = useActionData<{ errors?: ProfileErrors; failure?: string }>();
  const errors = answer?.errors ?? {};
  const form = useRef<HTMLFormElement>(null);
  useEffect(() => {
    if (answer) focusFirstWrong(form.current);
  }, [answer]);
  return (
    <Form ref={form} method="post" noValidate className="mt-8 space-y-8">
      {children}
      <div>
        <label htmlFor="nickname" className="font-bold">
          Biệt danh
        </label>
        <p id="nickname-hint" className="text-base text-muted-foreground">
          Ví dụ: Tôi, Mẹ, Bé Na. Không cần họ tên thật.
        </p>
        {errors.nickname && <ErrorText id="nickname-error">{errors.nickname}</ErrorText>}
        <input
          id="nickname"
          name="nickname"
          autoComplete="off"
          defaultValue={profile?.nickname}
          aria-describedby={errors.nickname ? "nickname-hint nickname-error" : "nickname-hint"}
          aria-invalid={errors.nickname ? true : undefined}
          className="field mt-2 w-full"
        />
      </div>

      <BirthDateField birth={profile?.birth} autofill={isSelf} error={errors.birth} />

      <div>
        <label htmlFor="sex" className="font-bold">
          Giới tính (không bắt buộc)
        </label>
        <select
          id="sex"
          name="sex"
          autoComplete={isSelf ? "sex" : "off"}
          defaultValue={profile?.sex}
          className="field mt-2 w-full"
        >
          <option value="">Để trống</option>
          <option value="male">Nam</option>
          <option value="female">Nữ</option>
        </select>
      </div>

      <fieldset
        role="radiogroup"
        aria-invalid={errors.historyStatus ? true : undefined}
        aria-describedby={errors.historyStatus && "history-error"}
      >
        <legend className="font-bold">Tình trạng lịch sử tiêm</legend>
        {errors.historyStatus && <ErrorText id="history-error">{errors.historyStatus}</ErrorText>}
        {Object.entries(historyStatuses).map(
          ([value, label]) =>
            (value !== "finished" || profile?.historyStatus === "finished") && (
              <Choice
                key={value}
                type="radio"
                name="historyStatus"
                value={value}
                defaultChecked={value === profile?.historyStatus}
              >
                {label}
              </Choice>
            ),
        )}
      </fieldset>

      <div>
        {answer?.failure && <ErrorText role="alert">{answer.failure}</ErrorText>}
        <div className="mt-4 flex flex-wrap gap-3">
          <button type="submit" className={`${primaryButton} grow sm:grow-0`}>
            Lưu
          </button>
          <Link to="/ho-so" className={`${secondaryButton} grow sm:grow-0`}>
            Huỷ
          </Link>
        </div>
      </div>
    </Form>
  );
}
