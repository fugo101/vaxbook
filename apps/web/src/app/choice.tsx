import type { ComponentProps } from "react";

/** A radio button or a checkbox with its label. */
export function Choice({ children, ...input }: ComponentProps<"input">) {
  return (
    <label className="flex min-h-12 items-center gap-3 py-1.5 leading-snug">
      <input {...input} className="size-6 flex-none accent-primary" />
      {children}
    </label>
  );
}
