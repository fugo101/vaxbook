import { type ReactNode, useEffect, useRef } from "react";
import { Form, Link, useActionData, useSubmit } from "react-router";
import { primaryButton, secondaryButton } from "../button";
import { doubleTap, useTakesTaps } from "../double-tap";
import { ErrorText } from "../error-text";
import { focusFirstWrong } from "../focus-first-wrong";

/**
 * A form whose page saves it, or returns `errors` or a `failure`. The boxes keep
 * their own text, so a refused save leaves them as typed. `cancel` is the page
 * that "Huỷ" leads to. Without `canSave` there is nothing to save yet. The boxes
 * move when `layout` becomes another value.
 */
export function SaveForm({
  cancel,
  canSave = true,
  layout,
  children,
}: {
  cancel: string;
  canSave?: boolean;
  layout?: string;
  children: ReactNode;
}) {
  const answer = useActionData<{ failure?: string }>();
  const form = useRef<HTMLFormElement>(null);
  const saving = useRef(false);
  useEffect(() => {
    if (!answer) return;
    saving.current = false;
    focusFirstWrong(form.current);
  }, [answer]);
  const submit = useSubmit();
  // One save at a time (spec F04.4): a second one would replace what the first one
  // tells. The button stays enabled, or it would lose the focus.
  async function save(target: HTMLFormElement) {
    if (saving.current) return;
    saving.current = true;
    try {
      await submit(target);
    } finally {
      // The browser's Back can have broken the save off, which gives no answer. Not at
      // once: after a save this form is still here for a moment.
      setTimeout(() => (saving.current = false), doubleTap);
    }
  }
  // The second tap of a double tap on the link before lands here, where it would
  // tick a disease or change a date.
  // A refused save scrolls to the first wrong box, which brings others under it.
  const answerRead = useTakesTaps(answer);
  const layoutSeen = useTakesTaps(layout);
  const ready = answerRead && layoutSeen;
  return (
    <Form
      ref={form}
      method="post"
      noValidate
      onSubmit={(event) => {
        event.preventDefault();
        void save(event.currentTarget);
      }}
      className={`mt-8 space-y-8 ${ready ? "" : "pointer-events-none"}`}
    >
      {children}
      <div>
        {answer?.failure && <ErrorText>{answer.failure}</ErrorText>}
        <div className="mt-4 flex flex-wrap gap-3">
          {canSave && (
            <button type="submit" className={`${primaryButton} grow sm:grow-0`}>
              Lưu
            </button>
          )}
          <Link to={cancel} className={`${secondaryButton} grow sm:grow-0`}>
            Huỷ
          </Link>
        </div>
      </div>
    </Form>
  );
}
