import { useEffect, useRef } from "react";
import {
  type ActionFunctionArgs,
  data,
  Form,
  Link,
  type LoaderFunctionArgs,
  redirect,
  useActionData,
} from "react-router";
import { listProfiles } from "../../guest";
import { primaryButton, textLink } from "../button";
import { Choice } from "../choice";
import { useTakesTaps } from "../double-tap";
import { ErrorText } from "../error-text";
import { focusFirstWrong } from "../focus-first-wrong";
import { Page } from "../page";
import { redirectOnward } from "../redirect-onward";
import { openDataFilePath, openDataFileTitle } from "./open-data-file";
import { StorageNotice } from "./storage-notice";

/**
 * With a profile on the device there is nothing to start. Asked here and not on
 * the home page, which opens also when the store does not.
 */
export async function loader({ request }: LoaderFunctionArgs) {
  return (await listProfiles()).length > 0 ? redirectOnward(request, "/ho-so") : null;
}

/** The answer only picks the next page, so it goes into the address and is not stored. */
export async function action({ request }: ActionFunctionArgs) {
  const who = (await request.formData()).getAll("cho");
  if (who.length === 0) return data({ error: "Hãy chọn ít nhất một mục." }, { status: 400 });
  if (who.length === 2) return redirect("/ho-so/moi?cho=ban-than&tiep=nguoi-than");
  return redirect(`/ho-so/moi?cho=${who[0] === "ban-than" ? "ban-than" : "nguoi-than"}`);
}

const title = "Bạn muốn theo dõi lịch tiêm cho ai?";

/** Step 1 of getting started (spec F02). */
export function Component() {
  const refused = useActionData<typeof action>();
  const ready = useTakesTaps();
  const form = useRef<HTMLFormElement>(null);
  useEffect(() => {
    if (refused) focusFirstWrong(form.current);
  }, [refused]);
  const error = refused && { "aria-invalid": true, "aria-describedby": "who-error" };
  return (
    <Page title={title}>
      <Form ref={form} method="post" noValidate className="mt-6">
        <fieldset>
          <legend className="sr-only">{title}</legend>
          <Choice type="checkbox" name="cho" value="ban-than" {...error}>
            Bản thân
          </Choice>
          <Choice type="checkbox" name="cho" value="nguoi-than" {...error}>
            Người thân (con, bố mẹ…)
          </Choice>
        </fieldset>
        {refused && <ErrorText id="who-error">{refused.error}</ErrorText>}
        <button type="submit" className={`${primaryButton} mt-6 w-full sm:w-auto`}>
          Tiếp tục
        </button>
      </Form>
      <Link
        to={openDataFilePath}
        className={`${textLink} mt-4 ${ready ? "" : "pointer-events-none"}`}
      >
        {openDataFileTitle}
      </Link>
      <StorageNotice />
    </Page>
  );
}
