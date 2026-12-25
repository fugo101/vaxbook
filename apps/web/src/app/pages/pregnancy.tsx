import { useState } from "react";
import {
  type ActionFunctionArgs,
  type LoaderFunctionArgs,
  replace,
  useActionData,
  useLoaderData,
} from "react-router";
import { getProfile, type GuestProfile, removePregnancy, savePregnancy } from "../../guest";
import { Choice } from "../choice";
import { Page } from "../page";
import { announce } from "../status";
import { failed, saveFailure } from "../store-failure";
import { DateField } from "./date-field";
import { Nickname } from "./nickname";
import { refused, textOf, typedDate, wrongDate, type WrongDate } from "./read-form";
import { SaveForm } from "./save-form";

type Status = NonNullable<GuestProfile["pregnancy"]>["status"] | "none";

const title = "Mang thai";

/** The choices of spec F05.7. The first one stores no status. */
const statuses: Record<Status, string> = {
  none: "Không, hoặc không muốn ghi",
  pregnant: "Đang mang thai",
  planning: "Dự định mang thai",
};

export const loader = ({ params }: LoaderFunctionArgs) => getProfile(params.id ?? "");

/** Stores the status that a form holds, or says what is wrong with its due date. */
function saveStatus(id: string, form: FormData) {
  const status = textOf(form, "status");
  if (status === "pregnant") return savePregnancy(id, { status, dueDate: typedDate(form) });
  if (status === "planning") return savePregnancy(id, { status });
  return removePregnancy(id).then((profile) => ({ profile }));
}

export async function action({ request, params }: ActionFunctionArgs) {
  const id = params.id ?? "";
  const form = await request.formData();
  try {
    const saved = await saveStatus(id, form);
    if ("error" in saved) {
      const dueDate = wrongDate(saved.error, form, {
        incomplete: "Hãy nhập đủ ngày, tháng, năm dự sinh.",
        notReal: "Ngày này không có thật. Hãy kiểm tra lại.",
        outOfRange: "Ngày dự sinh phải sau hôm nay và không quá 10 tháng nữa.",
      });
      return refused({ dueDate });
    }
    announce(`Đã lưu hồ sơ “${saved.profile.nickname}”.`);
  } catch (error) {
    return failed(error, saveFailure);
  }
  return replace(`/ho-so/${id}`);
}

function PregnancyForm({ id, pregnancy }: GuestProfile) {
  const errors = useActionData<{ errors?: { dueDate: WrongDate } }>()?.errors;
  const [chosen, setChosen] = useState<string>(pregnancy?.status ?? "none");
  return (
    <SaveForm cancel={`/ho-so/${id}`}>
      <fieldset role="radiogroup" aria-label={title}>
        {Object.entries(statuses).map(([value, label]) => (
          <Choice
            key={value}
            type="radio"
            name="status"
            value={value}
            checked={value === chosen}
            onChange={() => setChosen(value)}
          >
            {label}
          </Choice>
        ))}
      </fieldset>
      <DateField
        legend="Ngày dự sinh"
        hidden={chosen !== "pregnant"}
        date={{ precision: "day", value: pregnancy?.dueDate }}
        error={errors?.dueDate}
      />
    </SaveForm>
  );
}

/** The pregnancy status of a profile (spec F05.7). */
export function Component() {
  const profile = useLoaderData<typeof loader>();
  // The key keeps one profile's text out of another's form.
  return (
    <Page key={profile.id} title={title}>
      <Nickname>{profile.nickname}</Nickname>
      <PregnancyForm {...profile} />
    </Page>
  );
}
