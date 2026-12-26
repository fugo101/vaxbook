import { useState } from "react";
import { Link } from "react-router";
import type { AdviceGroup, AdviceItem } from "../../advice";
import { secondaryButton, textLink } from "../button";

/** A line of an item. Its emoji is hidden, as the text says the same (ACCESSIBILITY.md). */
function Line({ children }: { children: string }) {
  const warning = "⚠️ ";
  if (!children.startsWith(warning)) return <p>{children}</p>;
  return (
    <p>
      <span aria-hidden="true">{warning}</span>
      {children.slice(warning.length)}
    </p>
  );
}

const recordLinks = { add: "Ghi nhận", change: "Sửa ghi nhận" };

function Items({ items }: { items: AdviceItem[] }) {
  if (items.length === 0) return null;
  return (
    <ul className="mt-3 divide-y divide-border border-y border-border wrap-anywhere">
      {items.map(({ id, name, lines, recordLink }) => (
        <li key={id} className="space-y-1 py-4 leading-snug">
          <p className="font-bold">{name}</p>
          {lines.map((line) => (
            <Line key={line}>{line}</Line>
          ))}
          {/* On every item, in every group (spec F05.4a). */}
          <p className="text-base text-muted-foreground">Tham khảo · Hỏi bác sĩ trước khi tiêm</p>
          {recordLink && (
            <Link
              to={`benh/${id}`}
              aria-label={`${recordLinks[recordLink]}, ${name}`}
              className={`${textLink} -mb-2`}
            >
              {recordLinks[recordLink]}
            </Link>
          )}
        </li>
      ))}
    </ul>
  );
}

function Group({ group }: { group: AdviceGroup }) {
  const { heading, emoji, isBlock, hasLiveVaccineNote, items, askDoctor } = group;
  const [open, setOpen] = useState(!isBlock || hasLiveVaccineNote);
  // The note can come while the page is open, from a dose saved in another tab.
  const [hadNote, setHadNote] = useState(hasLiveVaccineNote);
  if (hadNote !== hasLiveVaccineNote) {
    setHadNote(hasLiveVaccineNote);
    if (hasLiveVaccineNote) setOpen(true);
  }
  const count = `Xem ${items.length} bệnh`;
  return (
    <section className="mt-10">
      <h2 className="text-2xl leading-snug font-bold text-primary">
        {emoji && <span aria-hidden="true">{emoji} </span>}
        {heading}
      </h2>
      {isBlock && (
        <button
          type="button"
          aria-expanded={open}
          aria-label={`${count}, ${heading}`}
          className={`${secondaryButton} mt-3 gap-2`}
          onClick={() => setOpen(!open)}
        >
          {count}
          <svg
            viewBox="0 0 24 24"
            aria-hidden="true"
            className={`size-5 flex-none fill-none stroke-current ${open ? "rotate-180" : ""}`}
          >
            <path d="m5 9 7 7 7-7" strokeWidth="2.5" strokeLinecap="round" strokeLinejoin="round" />
          </svg>
        </button>
      )}
      {open && <Items items={items} />}
      {askDoctor && (
        <>
          <h3 className="mt-6 text-xl leading-snug font-bold">{askDoctor.heading}</h3>
          <Items items={askDoctor.items} />
        </>
      )}
    </section>
  );
}

/** Every disease of the rule set in its group (spec F05.4a, F05.14). */
export function AdviceGroups({ groups }: { groups: AdviceGroup[] }) {
  return groups.map((group) => <Group key={group.heading} group={group} />);
}
