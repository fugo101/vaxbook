/** Moves focus to the first field of a form that is marked wrong, if any. */
export function focusFirstWrong(form: HTMLFormElement | null) {
  // A group of radio buttons is marked as a whole.
  form
    ?.querySelector<HTMLElement>('input[aria-invalid="true"], [aria-invalid="true"] input')
    ?.focus();
}
