import type { ReactNode } from "react";
import { useActionData } from "react-router";
import type { GuestProfile } from "../../guest";
import { Choice } from "../choice";
import { ErrorText } from "../error-text";
import { DateField } from "./date-field";
import { historyStatuses, precisions, type ProfileErrors } from "./read-profile";
import { SaveForm } from "./save-form";

const ownBirthDate = { day: "bday-day", month: "bday-month", year: "bday-year" };

/**
 * The fields of a profile (spec F03.1), empty or those of `profile`. Only the "Me"
 * form lets the browser fill in the user's own details (ACCESSIBILITY.md "Forms").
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
  const errors = useActionData<{ errors?: ProfileErrors }>()?.errors ?? {};
  return (
    <SaveForm cancel="/ho-so">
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

      <DateField
        legend="Ngày sinh"
        precisions={precisions}
        date={profile?.birth}
        autofill={isSelf ? ownBirthDate : undefined}
        error={errors.birth}
      />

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
    </SaveForm>
  );
}
