// Display helpers: money from integer cents (AGENTS.md §5.4) and UTC timestamps shown in
// Europe/Lisbon (MI-09).

const euros = new Intl.NumberFormat("pt-PT", { style: "currency", currency: "EUR" });
const lisbon = new Intl.DateTimeFormat("pt-PT", {
  timeZone: "Europe/Lisbon",
  day: "2-digit",
  month: "2-digit",
  year: "numeric",
  hour: "2-digit",
  minute: "2-digit",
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
    return days === 1 ? "24 horas" : `${days} dias`;
  }
  return hours === 1 ? "1 hora" : `${hours} horas`;
}

export function formatJourneys(value) {
  if (value === null || value === undefined) return "Ilimitado";
  return value === 1 ? "1 viagem" : `${value} viagens`;
}

export function formatRemaining(seconds) {
  if (seconds <= 0) return "Expirado";
  const days = Math.floor(seconds / 86400);
  const hours = Math.floor((seconds % 86400) / 3600);
  const minutes = Math.floor((seconds % 3600) / 60);
  if (days > 0) return `${days} d ${hours} h`;
  if (hours > 0) return `${hours} h ${minutes} min`;
  return `${Math.max(minutes, 1)} min`;
}
