import { useState } from "react";
import { Link } from "react-router";
import type { AdviceGroup, AdviceItem } from "../../advice";
import { secondaryButton, textLink } from "../button";
import { ErrorText } from "../error-text";
import type { Answer, Outcome } from "./answer";
import { QuickButtons } from "./quick-buttons";
import { nameId } from "./use-answers";

interface Asking {
  /** The question of the quick buttons, addressed to the person of the profile. */
  question: string;
  /** What became of the last answer. */
  outcome?: Outcome;
  onAnswer: (answer: Answer) => void;
}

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

function Items({ items, question, outcome, onAnswer }: Asking & { items: AdviceItem[] }) {
  if (items.length === 0) return null;
  return (
    <ul className="mt-3 divide-y divide-border border-y border-border wrap-anywhere">
      {items.map((item) => (
        <li key={item.id} className="scroll-my-20 space-y-1 py-4 leading-snug">
          <p id={nameId(item.id)} tabIndex={-1} className="scroll-my-20 font-bold">
            {item.name}
          </p>
          {item.question && <QuickButtons item={item} question={question} onAnswer={onAnswer} />}
          {outcome?.disease === item.id && outcome.kind !== "saved" && (
            <ErrorText>{outcome.text}</ErrorText>
          )}
          {item.lines.map((line) => (
            <Line key={line}>{line}</Line>
          ))}
          {/* On every item, in every group (spec F05.4a). */}
          <p className="text-base text-muted-foreground">Tham khảo · Hỏi bác sĩ trước khi tiêm</p>
          {item.recordLink && (
            <Link
              to={`benh/${item.id}`}
              aria-label={`${recordLinks[item.recordLink]}, ${item.name}`}
              className={`${textLink} -mb-2`}
            >
              {recordLinks[item.recordLink]}
            </Link>
          )}
        </li>
      ))}
    </ul>
  );
}

function Group({ group, ...asking }: Asking & { group: AdviceGroup }) {
  const { heading, emoji, isBlock, hasLiveVaccineNote, items, askDoctor } = group;
  const [open, setOpen] = useState(!isBlock || hasLiveVaccineNote);
  // The note can come while the page is open, from a dose saved in another tab.
  const [hadNote, setHadNote] = useState(hasLiveVaccineNote);
  if (hadNote !== hasLiveVaccineNote) {
    setHadNote(hasLiveVaccineNote);
    if (hasLiveVaccineNote) setOpen(true);
  }
  // The item of the last answer must show, as the focus goes there.
  const { outcome } = asking;
  const [seen, setSeen] = useState<Outcome>();
  if (seen !== outcome) {
    setSeen(outcome);
    if (items.some(({ id }) => id === outcome?.disease)) setOpen(true);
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
      {open && <Items items={items} {...asking} />}
      {askDoctor && (
        <>
          <h3 className="mt-6 text-xl leading-snug font-bold">{askDoctor.heading}</h3>
          <Items items={askDoctor.items} {...asking} />
        </>
      )}
    </section>
  );
}

/** Every disease of the rule set in its group (spec F05.4a, F05.14). */
export function AdviceGroups({ groups, ...asking }: Asking & { groups: AdviceGroup[] }) {
  return groups.map((group) => <Group key={group.heading} group={group} {...asking} />);
}
