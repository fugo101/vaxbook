import { useEffect } from "react";

// Not React's <title>: index.html already has one, for a page without
// JavaScript, and the browser shows the first.
export function usePageTitle(title: string) {
  useEffect(() => {
    document.title = title;
  }, [title]);
}
