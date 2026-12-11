import { requestCore, ServiceUnavailableError } from "./core.js";

function requireList(payload) {
  if (!Array.isArray(payload)) throw new ServiceUnavailableError();
  return payload;
}

export async function listLines(signal) {
  return requireList(await requestCore("/api/lines", { signal, cache: "no-store" }));
}

export async function listLineStops(id, signal) {
  return requireList(await requestCore(`/api/lines/${encodeURIComponent(id)}/stops`, { signal, cache: "no-store" }));
}

// Spec 017 (SH-10): dated trips of a line for the first/last departure and the interval.
export async function listLineTrips(lineId, date, signal) {
  const query = new URLSearchParams({ date, line_id: lineId });
  return requireList(await requestCore(`/api/trips?${query}`, { signal }));
}

// Spec 017 (SH-15): stop occurrences of one dated trip, for the arrival time and the terminal.
export async function getTripStopSchedules(tripId, signal) {
  const trip = await requestCore(`/api/trips/${encodeURIComponent(tripId)}/stop-schedules`, { signal });
  if (trip?.trip_instance_id !== tripId) throw new ServiceUnavailableError();
  requireList(trip.stops);
  return trip;
}

export async function listStops(signal) {
  return requireList(await requestCore("/api/stops", { signal }));
}

export async function getStop(id, signal) {
  const stop = await requestCore(`/api/stops/${encodeURIComponent(id)}`, { signal });
  if (stop?.id !== id) throw new ServiceUnavailableError();
  requireList(stop.lines);
  return stop;
}

async function getTimetable(id, date, signal, destinationId) {
  const query = new URLSearchParams({ date });
  if (destinationId) query.set("destination_stop_id", destinationId);
  const schedule = await requestCore(`/api/stops/${encodeURIComponent(id)}/schedules?${query}`, { signal });
  if (schedule?.stop_id !== id || schedule.service_date !== date || typeof schedule.is_demo !== "boolean") {
    throw new ServiceUnavailableError();
  }
  requireList(schedule.available_dates);
  requireList(schedule.schedules);
  return schedule;
}

export async function getStopTimetable(id, date, signal) {
  const timetable = await getTimetable(id, date, signal);
  const firstDate = timetable.available_dates[0];
  if (firstDate && !timetable.available_dates.includes(date)) {
    return getTimetable(id, firstDate, signal);
  }
  return timetable;
}

export async function getDirectDepartures(originId, destinationId, date, signal) {
  // A requested date with no direct departure stays empty.
  const timetable = await getTimetable(originId, date, signal, destinationId);
  if (timetable.schedules.some((departure) =>
    typeof departure?.trip_instance_id !== "string" || !departure.trip_instance_id ||
    !Number.isFinite(Date.parse(departure.scheduled_departure))
  )) {
    throw new ServiceUnavailableError();
  }
  return timetable;
}
