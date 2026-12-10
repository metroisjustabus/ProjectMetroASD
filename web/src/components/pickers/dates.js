// Spec 026 (PK-02): "YYYY-MM-DD" date arithmetic at 12:00 UTC, so no time zone can move a day.
const buttonLabel = new Intl.DateTimeFormat("en-GB", { timeZone: "UTC", weekday: "short", day: "numeric", month: "short", year: "numeric" });

export const toDate = (iso) => new Date(`${iso}T12:00:00Z`);
export const toIso = (date) => date.toISOString().slice(0, 10);

export function addDays(iso, days) {
  const d = toDate(iso);
  d.setUTCDate(d.getUTCDate() + days);
  return toIso(d);
}

export function addMonths(iso, months) {
  const d = toDate(iso);
  const day = d.getUTCDate();
  d.setUTCDate(1);
  d.setUTCMonth(d.getUTCMonth() + months);
  const last = new Date(Date.UTC(d.getUTCFullYear(), d.getUTCMonth() + 1, 0, 12)).getUTCDate();
  d.setUTCDate(Math.min(day, last));
  return toIso(d);
}

export function formatDateButton(iso) {
  return iso ? buttonLabel.format(toDate(iso)) : "";
}
