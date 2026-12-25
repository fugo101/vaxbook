/** Whose page this is, under its heading, so that a dose goes into the right profile. */
export function Nickname({ children }: { children: string }) {
  return <p className="mt-2 text-xl font-bold wrap-anywhere">{children}</p>;
}
