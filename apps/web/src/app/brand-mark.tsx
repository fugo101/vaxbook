/** The mark of public/favicon.svg: a V that is also a tick, on a booklet. */
export function BrandMark({ className }: { className?: string }) {
  return (
    <svg viewBox="0 0 32 32" aria-hidden="true" className={className}>
      <rect width="32" height="32" rx="8" className="fill-primary" />
      <g className="fill-none stroke-primary-foreground">
        <path d="M8.5 0v32" strokeOpacity=".45" strokeWidth="1.5" />
        <path
          d="m13.5 13 5 8.5 7-13"
          strokeWidth="3.5"
          strokeLinecap="round"
          strokeLinejoin="round"
        />
      </g>
    </svg>
  );
}
