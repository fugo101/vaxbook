import {
  type ActionFunctionArgs,
  type LoaderFunctionArgs,
  replace,
  useLoaderData,
} from "react-router";
import { createProfile, listProfiles, newID } from "../../guest";
import { Page } from "../page";
import { redirectOnward } from "../redirect-onward";
import { announce } from "../status";
import { failed, saveFailure } from "../store-failure";
import { ProfileForm } from "./profile-form";
import { refused, textOf } from "./read-form";
import { readProfile } from "./read-profile";

/** The address: whom the profile is for, and the page after it. */
function readAddress(request: Request) {
  const address = new URL(request.url).searchParams;
  return {
    who: address.get("cho"),
    next: address.get("tiep") === "nguoi-than" ? "/ho-so/moi?cho=nguoi-than" : "/ho-so",
  };
}

export async function loader({ request }: LoaderFunctionArgs) {
  const { who, next } = readAddress(request);
  if (who !== "ban-than" && who !== "nguoi-than") return redirectOnward(request, "/bat-dau");
  const isSelf = who === "ban-than";
  if (isSelf && (await listProfiles()).some((profile) => profile.is_self)) {
    return redirectOnward(request, next);
  }
  return { id: newID(), isSelf };
}

export async function action({ request }: ActionFunctionArgs) {
  const { who, next } = readAddress(request);
  const form = await request.formData();
  const read = readProfile(form);
  if ("errors" in read) return refused(read.errors);
  try {
    const { nickname } = await createProfile(textOf(form, "id"), {
      ...read.profile,
      is_self: who === "ban-than",
    });
    announce(`Đã lưu hồ sơ “${nickname}”.`);
  } catch (error) {
    return failed(error, saveFailure);
  }
  return replace(next);
}

export function Component() {
  const { id, isSelf } = useLoaderData<typeof loader>();
  // The ID is new each time this page opens. As the key it empties the form when
  // the family member comes right after "Me", on this same route.
  return (
    <Page key={id} title={isSelf ? "Tạo hồ sơ của bạn" : "Thêm người thân"}>
      <ProfileForm isSelf={isSelf}>
        <input type="hidden" name="id" value={id} />
      </ProfileForm>
    </Page>
  );
}
