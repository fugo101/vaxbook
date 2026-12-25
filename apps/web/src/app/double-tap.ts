/** How long after a tap the second one of a double tap can come, in ms. */
export const doubleTap = 500;

/**
 * Whether a tap now can be the second one of a double tap whose first one changed
 * what is under the finger at `since`, a performance.now().
 */
export const isSecondTap = (since: number) => performance.now() - since < doubleTap;
