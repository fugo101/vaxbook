import { type RefObject, useEffect } from "react";
import { useFetcher, useNavigation, useOutletContext } from "react-router";
import type { StatusLine } from "../layout";
import type { Answer, Outcome } from "./answer";

/** The DOM ID of the name of a disease on its item, which takes the focus. */
export const nameId = (disease: string) => `disease-${disease}`;

/**
 * Sends the answers of the quick buttons, and shows what became of the last one
 * (spec F05.14). `fallback` takes the focus when there is no item to give it to.
 */
export function useAnswers(fallback: RefObject<HTMLElement | null>) {
  const fetcher = useFetcher<Outcome>();
  const [status, tell] = useOutletContext<StatusLine>();
  const idle = fetcher.state === "idle";
  // Only once the page has read the device again: the router hands over both at once.
  const outcome = idle ? fetcher.data : undefined;

  useEffect(() => {
    if (!outcome) return;
    const { kind, disease, text, finishedHistory } = outcome;
    // A refused answer leaves its button, and the focus on it.
    if (kind !== "refused") {
      // The status line at the top tells of the exit, which is about the whole profile.
      const news = finishedHistory
        ? document.querySelector("h1")
        : document.getElementById(nameId(disease));
      (news ?? fallback.current)?.focus({ preventScroll: true });
    }
    tell(kind === "saved" ? text : "");
  }, [outcome, tell, fallback]);

  // The router aborts a form that the user leaves, but no fetcher. Else the profile
  // could change its status with nobody told (spec F03.6).
  const leaving = useNavigation().state !== "idle";
  const { reset } = fetcher;
  useEffect(() => {
    if (leaving && !idle) reset();
  }, [leaving, idle, reset]);

  // Again once the status line has its text, which moves the page.
  useEffect(() => {
    if (!outcome) return;
    if (outcome.finishedHistory) {
      window.scrollTo(0, 0);
      return;
    }
    const name = document.getElementById(nameId(outcome.disease));
    const item = name?.closest("li");
    const alert = item?.querySelector('[role="alert"]');
    // The whole item, and of one that is taller than the screen its news.
    for (const part of [item, alert, outcome.kind !== "refused" && name]) {
      if (part) part.scrollIntoView({ block: "nearest" });
    }
    // oxlint-disable-next-line react/exhaustive-effect-dependencies -- see above
  }, [outcome, status]);

  /** One answer at a time. No button is disabled meanwhile: it would lose the focus. */
  function answer(given: Answer) {
    if (!idle) return;
    void fetcher.submit(JSON.stringify(given), {
      method: "post",
      encType: "application/json",
      // The next press then finds the page busy already.
      flushSync: true,
    });
  }
  return { outcome, answer };
}
