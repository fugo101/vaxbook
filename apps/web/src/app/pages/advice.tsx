import {
  type ActionFunctionArgs,
  data,
  Link,
  type LoaderFunctionArgs,
  replace,
  useLoaderData,
} from "react-router";
import {
  acceptDisclaimer,
  getProfile,
  type GuestProfile,
  hasAcceptedDisclaimer,
} from "../../guest";
import { textLink } from "../button";
import { useTakesTaps } from "../double-tap";
import { Page } from "../page";
import { buttonFailure, failed } from "../store-failure";
import { Advice } from "./advice-view";
import { DisclaimerForm } from "./disclaimer-form";
import { Nickname } from "./nickname";
import { historyOf } from "./save-dose";

export async function loader({ params }: LoaderFunctionArgs) {
  const [profile, accepted] = await Promise.all([
    getProfile(params.id ?? ""),
    hasAcceptedDisclaimer(),
  ]);
  return { profile, accepted };
}

/** The tick of the disclaimer, the only thing this page changes. */
export async function action({ request, params }: ActionFunctionArgs) {
  if (!(await request.formData()).has("accepted")) {
    return data({ error: "Hãy đánh dấu ô này để xem gợi ý." }, { status: 400 });
  }
  try {
    await acceptDisclaimer();
  } catch (error) {
    return failed(error, buttonFailure);
  }
  return replace(`/ho-so/${params.id}`);
}

function Contents({ profile, accepted }: { profile: GuestProfile; accepted: boolean }) {
  const { id, nickname } = profile;
  // The second tap of a double tap on the page before would tick the disclaimer or
  // lead away.
  const ready = useTakesTaps();
  return (
    <div className={ready ? "" : "pointer-events-none"}>
      <Nickname>{nickname}</Nickname>
      <div className="mt-2 flex flex-wrap gap-x-6">
        <Link to={historyOf(id)} className={textLink}>
          Lịch sử tiêm
        </Link>
        <Link to={`/ho-so/${id}/sua`} className={textLink}>
          Sửa hồ sơ
        </Link>
        <Link to="/ho-so" className={textLink}>
          Về danh sách hồ sơ
        </Link>
      </div>
      {accepted ? <Advice profile={profile} /> : <DisclaimerForm />}
    </div>
  );
}

/** What to vaccinate next (spec F05.14), after the disclaimer (F02.2). */
export function Component() {
  const { profile, accepted } = useLoaderData<typeof loader>();
  // The key keeps one profile's advice from showing under another's name, and
  // moves the focus to the heading of the advice after the tick.
  return (
    <Page key={`${profile.id} ${accepted}`} title={accepted ? "Gợi ý tiêm" : "Trước khi xem gợi ý"}>
      <Contents profile={profile} accepted={accepted} />
    </Page>
  );
}
