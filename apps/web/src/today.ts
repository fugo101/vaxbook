/** The engine's "today": the date in Vietnam, whatever the device's time zone (SAD §5.1). */
export function todayInVietnam(now = new Date()): string {
  const vietnam = new Intl.DateTimeFormat("en-u-ca-gregory-nu-latn", {
    timeZone: "Asia/Ho_Chi_Minh",
    year: "numeric",
    month: "2-digit",
    day: "2-digit",
  });
  const parts = Object.fromEntries(
    vietnam.formatToParts(now).map(({ type, value }) => [type, value]),
  );
  return `${parts.year}-${parts.month}-${parts.day}`;
}
