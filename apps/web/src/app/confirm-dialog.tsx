import { type ReactNode, useId, useRef } from "react";
import { useFetcher } from "react-router";
import { primaryButton, secondaryButton } from "./button";
import { ErrorText } from "./error-text";

/**
 * A button that asks before the action of the page runs. The action redirects, or
 * returns why it failed, which shows in the dialog. `children` are the fields it
 * is sent.
 */
export function ConfirmDialog(props: {
  button: string;
  title: string;
  text: string;
  confirm: string;
  children?: ReactNode;
}) {
  const id = useId();
  const opener = useRef<HTMLButtonElement>(null);
  const dialog = useRef<HTMLDialogElement>(null);
  // Not the page's own <Form>: its answer would replace the errors of that form.
  const fetcher = useFetcher<{ failure: string }>();
  return (
    <>
      <button
        ref={opener}
        type="button"
        className={secondaryButton}
        onClick={() => dialog.current?.showModal()}
      >
        {props.button}
      </button>
      <dialog
        ref={dialog}
        aria-labelledby={`${id}title`}
        aria-describedby={`${id}text`}
        // WebKit does not return focus to the opener by itself.
        onClose={() => opener.current?.focus()}
        className="m-auto w-[min(30rem,100%-2rem)] rounded-2xl bg-background p-6 text-foreground backdrop:bg-foreground/60"
      >
        <h2
          id={`${id}title`}
          className="text-2xl leading-snug font-bold wrap-anywhere text-primary"
        >
          {props.title}
        </h2>
        <p id={`${id}text`} className="mt-3">
          {props.text}
        </p>
        {fetcher.data && <ErrorText role="alert">{fetcher.data.failure}</ErrorText>}
        <fetcher.Form method="post" className="mt-6 flex flex-wrap gap-3">
          {props.children}
          {/* First, so that it is what has focus when the dialog opens. */}
          <button
            type="button"
            className={`${secondaryButton} grow`}
            onClick={() => dialog.current?.close()}
          >
            Huỷ
          </button>
          <button type="submit" className={`${primaryButton} grow`}>
            {props.confirm}
          </button>
        </fetcher.Form>
      </dialog>
    </>
  );
}
