const button =
  "inline-flex min-h-12 items-center justify-center rounded-xl border-2 border-primary px-6 py-2.5 text-center font-bold";

/** The classes of a button, or of a link that looks like one. */
export const primaryButton = `${button} bg-primary text-primary-foreground hover:bg-foreground`;
export const secondaryButton = `${button} text-primary hover:bg-secondary`;
/** For several buttons on each item of a list, none of them the main one. */
export const smallButton =
  "min-h-11 rounded-lg border border-primary px-2.5 py-1.5 text-base font-bold text-primary hover:bg-secondary";

/** The classes of a link in bold text, large enough for a finger. */
export const textLink =
  "inline-flex min-h-12 min-w-12 items-center justify-center font-bold text-primary underline underline-offset-4 hover:text-foreground";
