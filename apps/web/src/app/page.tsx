import type { ReactNode } from "react";
import { BrandMark } from "./brand-mark";
import { usePageHeading } from "./use-page-heading";

/** A page in one column under its heading, which also names the document. */
export function Page({ title, children }: { title: string; children?: ReactNode }) {
  const heading = usePageHeading(`${title} – VaxBook`);
  return (
    <main className="mx-auto max-w-xl px-6 py-10">
      <BrandMark className="size-10" />
      <h1
        ref={heading}
        tabIndex={-1}
        className="mt-6 text-3xl leading-snug font-bold text-balance text-primary outline-none lg:text-4xl lg:leading-snug"
      >
        {title}
      </h1>
      {children}
    </main>
  );
}
