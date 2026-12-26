let next = "";

/**
 * Gives an action a text for the status line of the page it redirects to. Each
 * line of it stands on its own there.
 */
export function announce(text: string) {
  next = text;
}

/** The text for the page now shown. Each text is for one page. */
export function takeAnnouncement() {
  const text = next;
  next = "";
  return text;
}
