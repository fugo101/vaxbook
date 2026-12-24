const people = [
  { y: 74, scale: 1, given: 4 },
  { y: 182, scale: 0.9, given: 2 },
  { y: 290, scale: 0.7, given: 3 },
];
const firstDose = 158;
const doseGap = 62;

/** Decoration: a booklet page with a line per person, doses given and the next one. */
export function FamilyArt({ className }: { className?: string }) {
  return (
    <svg viewBox="0 0 480 364" aria-hidden="true" className={className}>
      <rect x="28" y="12" width="444" height="348" rx="28" className="fill-border" />
      <rect x="8" y="4" width="444" height="348" rx="28" className="fill-background" />
      {people.map(({ y, scale, given }) => {
        const next = firstDose + given * doseGap;
        return (
          <g key={y}>
            <g transform={`translate(72 ${y}) scale(${scale})`} className="fill-primary">
              <circle cy="-15" r="15" />
              <path d="M-28 34a28 28 0 0 1 56 0z" />
            </g>
            <path d={`M${firstDose} ${y}H${next - 19}`} strokeWidth="4" className="stroke-border" />
            {Array.from({ length: given }, (_, dose) => (
              <g key={dose} transform={`translate(${firstDose + dose * doseGap} ${y})`}>
                <circle r="19" className="fill-primary" />
                <path
                  d="m-7 0 5 6 9-11"
                  strokeWidth="4"
                  strokeLinecap="round"
                  strokeLinejoin="round"
                  className="fill-none stroke-primary-foreground"
                />
              </g>
            ))}
            <circle
              cx={next}
              cy={y}
              r="17"
              strokeWidth="4"
              strokeDasharray="6 4.68"
              className="fill-none stroke-primary"
            />
          </g>
        );
      })}
      <path d="M36 128h388M36 236h388" strokeWidth="2" className="stroke-secondary" />
    </svg>
  );
}
