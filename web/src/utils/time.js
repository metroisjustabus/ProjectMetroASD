// Time formatting utilities: backend timestamps are UTC (ISO-8601) and rendered in Europe/Lisbon (FR5.4, MI-09).

export const DISPLAY_TIMEZONE = "Europe/Lisbon";

const lisbonTimeFormatter = new Intl.DateTimeFormat("en-GB", {
  timeZone: DISPLAY_TIMEZONE,
  hour: "2-digit",
  minute: "2-digit",
  hour12: false,
});

const lisbonDateTimeFormatter = new Intl.DateTimeFormat("en-GB", {
  timeZone: DISPLAY_TIMEZONE,
  year: "numeric",
  month: "2-digit",
  day: "2-digit",
  hour: "2-digit",
  minute: "2-digit",
  hour12: false,
});

/**
 * Formats a UTC ISO-8601 timestamp into HH:mm in the Europe/Lisbon timezone.
 * Returns "—" when the timestamp is null, empty, or invalid.
 */
export function formatLisbonTime(utcTimestamp) {
  if (!utcTimestamp) {
    return "—";
  }
  const date = new Date(utcTimestamp);
  if (Number.isNaN(date.getTime())) {
    return "—";
  }
  return lisbonTimeFormatter.format(date);
}

/**
 * Formats a UTC ISO-8601 timestamp into DD/MM/YYYY, HH:mm in Europe/Lisbon.
 */
export function formatLisbonDateTime(utcTimestamp) {
  if (!utcTimestamp) {
    return "—";
  }
  const date = new Date(utcTimestamp);
  if (Number.isNaN(date.getTime())) {
    return "—";
  }
  return lisbonDateTimeFormatter.format(date);
}
