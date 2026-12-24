import { useEffect, useRef } from "react";

// The heading of the page now shown.
let shown: HTMLHeadingElement | null = null;

/**
 * Names the document and, after a navigation, moves focus to the new page's
 * heading, which takes the ref and tabIndex={-1} (ACCESSIBILITY.md "Page
 * changes"). A refused submit keeps the page mounted, so it moves nothing.
 *
 * Not React's <title>: index.html already has one, for a page without
 * JavaScript, and the browser shows the first.
 */
export function usePageHeading(documentTitle: string) {
  const heading = useRef<HTMLHeadingElement>(null);
  useEffect(() => {
    document.title = documentTitle;
  }, [documentTitle]);
  useEffect(() => {
    // Not on the first page: the browser itself starts at its top.
    // ScrollRestoration in the layout does the scrolling.
    if (shown && shown !== heading.current) heading.current?.focus({ preventScroll: true });
    shown = heading.current;
  }, []);
  return heading;
}
