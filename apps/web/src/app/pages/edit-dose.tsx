import {
  type ActionFunctionArgs,
  type LoaderFunctionArgs,
  replace,
  useLoaderData,
} from "react-router";
import { deleteDose, getDose, getProfile, updateDose } from "../../guest";
import { ConfirmDialog } from "../confirm-dialog";
import { Page } from "../page";
import { announce } from "../status";
import { deleteFailure, failed } from "../store-failure";
import { DoseForm } from "./dose-form";
import { Nickname } from "./nickname";
import { historyOf, saveDose } from "./save-dose";

const idsOf = ({ params }: Pick<LoaderFunctionArgs, "params">) => ({
  profileId: params.id ?? "",
  doseId: params.doseId ?? "",
});

export async function loader(args: LoaderFunctionArgs) {
  const { profileId, doseId } = idsOf(args);
  const [{ nickname }, dose] = await Promise.all([
    getProfile(profileId),
    getDose(profileId, doseId),
  ]);
  return { profileId, nickname, dose };
}

export async function action(args: ActionFunctionArgs) {
  const { profileId, doseId } = idsOf(args);
  const form = await args.request.formData();
  if (!form.has("deleted")) {
    return saveDose(form, profileId, (dose) => updateDose(profileId, doseId, dose));
  }
  try {
    await deleteDose(profileId, doseId);
  } catch (error) {
    return failed(error, deleteFailure);
  }
  announce("Đã xoá mũi tiêm.");
  return replace(historyOf(profileId));
}

export function Component() {
  const { profileId, nickname, dose } = useLoaderData<typeof loader>();
  // The key keeps one dose's text out of another's form.
  return (
    <Page key={dose.id} title="Sửa mũi tiêm">
      <Nickname>{nickname}</Nickname>
      <DoseForm profileId={profileId} dose={dose} />
      <div className="mt-10 border-t border-border pt-6">
        <ConfirmDialog
          button="Xoá mũi tiêm"
          title="Xoá mũi tiêm này?"
          text="Sau khi xoá không khôi phục được."
          confirm="Xoá mũi tiêm"
        >
          <input type="hidden" name="deleted" value="" />
        </ConfirmDialog>
      </div>
    </Page>
  );
}
