// Display helpers: money from integer cents (AGENTS.md §5.4) and UTC timestamps shown in
// Europe/Lisbon (MI-09).

const euros = new Intl.NumberFormat("en-GB", { style: "currency", currency: "EUR" });
const lisbon = new Intl.DateTimeFormat("en-GB", {
  timeZone: "Europe/Lisbon",
  day: "2-digit",
  month: "2-digit",
  year: "numeric",
  hour: "2-digit",
  minute: "2-digit",
});

// Match the English design for the seeded fare names and preserve any catalogue-specific text.
const fareNames = new Map([
  ["Bilhete Simples", "Single Ticket"],
  ["Pack 10 Viagens", "10-Journey Pack"],
  ["Passe Diário", "Day Pass"],
  ["Passe Mensal", "Monthly Pass"],
]);

const fareConditions = new Map([
  ["1 viagem, 2 h após compra", "1 journey, valid for 2 hours after purchase"],
  ["10 viagens, 30 dias após compra", "10 journeys, valid for 30 days after purchase"],
  ["24 h após compra", "Valid for 24 hours after purchase"],
  ["30 dias após compra", "Valid for 30 days after purchase"],
]);

export function formatTicketName(name) {
  return fareNames.get(name) ?? name;
}

export function formatTicketConditions(conditions) {
  return fareConditions.get(conditions) ?? conditions;
}

const serviceDate = new Intl.DateTimeFormat("en-GB", {
  timeZone: "Europe/Lisbon", year: "numeric", month: "2-digit", day: "2-digit",
});
const serviceDayLabel = new Intl.DateTimeFormat("en-GB", {
  timeZone: "UTC", weekday: "long", day: "numeric", month: "long",
});
const lisbonTime = new Intl.DateTimeFormat("en-GB", {
  timeZone: "Europe/Lisbon", hour: "2-digit", minute: "2-digit",
});

export function formatEuros(cents) {
  return euros.format(cents / 100);
}

export function formatLisbon(iso) {
  return lisbon.format(new Date(iso));
}

export function formatValidity(hours) {
  if (hours % 24 === 0) {
    const days = hours / 24;
    return days === 1 ? "24 hours" : `${days} days`;
  }
  return hours === 1 ? "1 hour" : `${hours} hours`;
}

export function formatJourneys(value) {
  if (value === null || value === undefined) return "Unlimited";
  return value === 1 ? "1 journey" : `${value} journeys`;
}

export function formatRemaining(seconds) {
  if (seconds <= 0) return "Expired";
  const days = Math.floor(seconds / 86400);
  const hours = Math.floor((seconds % 86400) / 3600);
  const minutes = Math.floor((seconds % 3600) / 60);
  if (days > 0) return `${days} d ${hours} h`;
  if (hours > 0) return `${hours} h ${minutes} min`;
  return `${Math.max(minutes, 1)} min`;
}

export function lisbonServiceDate(instant = new Date()) {
  const parts = Object.fromEntries(serviceDate.formatToParts(new Date(instant)).map(({ type, value }) => [type, value]));
  return `${parts.year}-${parts.month}-${parts.day}`;
}

export function formatServiceDay(date) {
  return serviceDayLabel.format(new Date(`${date}T00:00:00Z`));
}

// SH-16: current Lisbon clock time ("HH:MM"), the planner's default "Leave at".
export function lisbonClock(instant = new Date()) {
  return lisbonTime.format(new Date(instant));
}

// SH-16: minutes since midnight of the service date in Lisbon (after midnight counts as 24:00+).
export function serviceMinutes(instant, date) {
  const [hours, minutes] = lisbonTime.format(new Date(instant)).split(":").map(Number);
  return hours * 60 + minutes + (lisbonServiceDate(instant) > date ? 24 * 60 : 0);
}

export function formatPassageTime(instant, date) {
  const time = lisbonTime.format(new Date(instant));
  const passageDay = lisbonServiceDate(instant);
  return passageDay === date ? time : `${time} (${formatServiceDay(passageDay)})`;
}
