/**
 * What went wrong and what to do. Marked by an icon and bold text, because red
 * belongs to a recommendation bucket (app.css).
 */
export function ErrorText({
  id,
  role,
  children,
}: {
  id?: string;
  role?: "alert";
  children: string;
}) {
  return (
    <p id={id} role={role} className="mt-2 flex gap-2 leading-snug font-bold">
      <svg
        viewBox="0 0 24 24"
        aria-hidden="true"
        className="mt-px size-6 flex-none fill-none stroke-current"
      >
        <circle cx="12" cy="12" r="10" strokeWidth="2" />
        <path d="M12 6.5v7M12 16.5v1" strokeWidth="2.5" strokeLinecap="round" />
      </svg>
      <span>{children}</span>
    </p>
  );
}
