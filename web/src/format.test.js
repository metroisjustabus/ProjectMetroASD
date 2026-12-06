import { describe, expect, it } from "vitest";
import { formatEuros, formatJourneys, formatLisbon, formatRemaining, formatValidity } from "./format.js";

describe("format", () => {
  it("formats cents as euros", () => {
    expect(formatEuros(150).replace(/\s/g, " ")).toBe("1,50 €");
    expect(formatEuros(3000).replace(/\s/g, " ")).toBe("30,00 €");
  });
  it("shows UTC times in Europe/Lisbon (MI-09)", () => {
    expect(formatLisbon("2026-07-01T10:00:00Z")).toContain("11:00"); // summer time, UTC+1
    expect(formatLisbon("2026-12-03T10:00:00Z")).toContain("10:00"); // winter time, UTC+0
  });
  it("labels validity, journeys and remaining time", () => {
    expect(formatValidity(2)).toBe("2 horas");
    expect(formatValidity(24)).toBe("24 horas");
    expect(formatValidity(720)).toBe("30 dias");
    expect(formatJourneys(null)).toBe("Ilimitado");
    expect(formatJourneys(1)).toBe("1 viagem");
    expect(formatJourneys(10)).toBe("10 viagens");
    expect(formatRemaining(0)).toBe("Expirado");
    expect(formatRemaining(5400)).toBe("1 h 30 min");
    expect(formatRemaining(90000)).toBe("1 d 1 h");
  });
});
