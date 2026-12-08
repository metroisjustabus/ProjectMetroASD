import { describe, expect, it } from "vitest";
import { formatLisbonDateTime, formatLisbonTime } from "./time";

describe("Europe/Lisbon time formatting (FR5.4, MI-09)", () => {
  it("formats winter UTC timestamps in WET (UTC+0)", () => {
    expect(formatLisbonTime("2026-12-02T08:05:00Z")).toBe("08:05");
    expect(formatLisbonDateTime("2026-12-02T08:05:00Z")).toBe(
      "02/12/2026, 08:05"
    );
  });

  it("formats summer UTC timestamps in WEST (UTC+1 DST)", () => {
    expect(formatLisbonTime("2026-07-15T08:05:00Z")).toBe("09:05");
    expect(formatLisbonDateTime("2026-07-15T23:30:00Z")).toBe(
      "16/07/2026, 00:30"
    );
  });

  it("returns fallback dash for null, empty, or invalid timestamps", () => {
    expect(formatLisbonTime(null)).toBe("—");
    expect(formatLisbonTime(undefined)).toBe("—");
    expect(formatLisbonTime("")).toBe("—");
    expect(formatLisbonTime("not-a-date")).toBe("—");
    expect(formatLisbonDateTime(null)).toBe("—");
  });
});
