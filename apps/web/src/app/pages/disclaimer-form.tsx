import { useEffect, useRef } from "react";
import { Form, useActionData } from "react-router";
import { disclaimer } from "../../guest";
import { primaryButton } from "../button";
import { Choice } from "../choice";
import { ErrorText } from "../error-text";
import { focusFirstWrong } from "../focus-first-wrong";

/** In place of the advice until the disclaimer is accepted on this device (spec F02.2). */
export function DisclaimerForm() {
  const answer = useActionData<{ error?: string; failure?: string }>();
  const form = useRef<HTMLFormElement>(null);
  useEffect(() => {
    if (answer) focusFirstWrong(form.current);
  }, [answer]);
  const error = answer?.error;
  return (
    <Form ref={form} method="post" noValidate className="mt-6">
      <Choice
        type="checkbox"
        name="accepted"
        aria-invalid={error ? true : undefined}
        aria-describedby={error && "accepted-error"}
      >
        {disclaimer.text}
      </Choice>
      {error && <ErrorText id="accepted-error">{error}</ErrorText>}
      {answer?.failure && <ErrorText>{answer.failure}</ErrorText>}
      <button type="submit" className={`${primaryButton} mt-6 w-full sm:w-auto`}>
        Xem gợi ý
      </button>
    </Form>
  );
}
