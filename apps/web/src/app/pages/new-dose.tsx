import { type ActionFunctionArgs, type LoaderFunctionArgs, useLoaderData } from "react-router";
import { createDose, getProfile, newID } from "../../guest";
import { Page } from "../page";
import { DoseForm } from "./dose-form";
import { Nickname } from "./nickname";
import { textOf } from "./read-form";
import { saveDose } from "./save-dose";

export async function loader({ params }: LoaderFunctionArgs) {
  const { id: profileId, nickname } = await getProfile(params.id ?? "");
  return { id: newID(), profileId, nickname };
}

export async function action({ request, params }: ActionFunctionArgs) {
  const profileId = params.id ?? "";
  const form = await request.formData();
  return saveDose(form, profileId, (dose) => createDose(profileId, textOf(form, "id"), dose));
}

export function Component() {
  const { id, profileId, nickname } = useLoaderData<typeof loader>();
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
