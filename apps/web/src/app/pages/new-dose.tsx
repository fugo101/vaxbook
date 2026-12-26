import { type ActionFunctionArgs, type LoaderFunctionArgs, useLoaderData } from "react-router";
import { createDose, getProfile, hasAcceptedDisclaimer, newID } from "../../guest";
import { Page } from "../page";
import { DoseForm } from "./dose-form";
import { useEngineStart } from "./load-engine";
import { Nickname } from "./nickname";
import { textOf } from "./read-form";
import { saveDose } from "./save-dose";

export async function loader({ params }: LoaderFunctionArgs) {
  const [{ id: profileId, nickname }, accepted] = await Promise.all([
    getProfile(params.id ?? ""),
    hasAcceptedDisclaimer(),
  ]);
  return { id: newID(), profileId, nickname, accepted };
}

export async function action({ request, params }: ActionFunctionArgs) {
  const profileId = params.id ?? "";
  const form = await request.formData();
  const doseId = textOf(form, "id");
  return saveDose(form, { profileId, doseId, signal: request.signal }, (dose, judge) =>
    createDose(profileId, doseId, dose, judge),
  );
}

export function Component() {
  const { id, profileId, nickname, accepted } = useLoaderData<typeof loader>();
  useEngineStart(accepted);
  // The ID is new each time this page opens. As the key it empties the form.
  return (
    <Page key={id} title="Thêm mũi tiêm">
      <Nickname>{nickname}</Nickname>
      <DoseForm profileId={profileId}>
        <input type="hidden" name="id" value={id} />
      </DoseForm>
    </Page>
  );
}
