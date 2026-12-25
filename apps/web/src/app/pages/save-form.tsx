import { type ReactNode, useEffect, useRef } from "react";
import { Form, Link, useActionData } from "react-router";
import { primaryButton, secondaryButton } from "../button";
import { ErrorText } from "../error-text";
import { focusFirstWrong } from "../focus-first-wrong";

/**
 * A form whose page saves it, or returns `errors` or a `failure`. The boxes keep
 * their own text, so a refused save leaves them as typed. `cancel` is the page
 * that "Huỷ" leads to.
 */
export function SaveForm({ cancel, children }: { cancel: string; children: ReactNode }) {
  const answer = useActionData<{ failure?: string }>();
  const form = useRef<HTMLFormElement>(null);
  useEffect(() => {
    if (answer) focusFirstWrong(form.current);
  }, [answer]);
  return (
    <Form ref={form} method="post" noValidate className="mt-8 space-y-8">
      {children}
      <div>
        {answer?.failure && <ErrorText>{answer.failure}</ErrorText>}
        <div className="mt-4 flex flex-wrap gap-3">
          <button type="submit" className={`${primaryButton} grow sm:grow-0`}>
            Lưu
          </button>
          <Link to={cancel} className={`${secondaryButton} grow sm:grow-0`}>
            Huỷ
          </Link>
        </div>
      </div>
    </Form>
  );
}
