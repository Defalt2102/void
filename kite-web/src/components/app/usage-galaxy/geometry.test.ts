import { describe, expect, it } from "vitest";
import {
  angleOf,
  armShares,
  dayAt,
  highlights,
  inner,
  outer,
  projectDays,
  scaleMax,
} from "./geometry";

describe("usage galaxy", () => {
  it("finds the day under the pointer all along its arm", () => {
    for (const days of [28, 31]) {
      for (let day = 0; day < days; day++) {
        for (const out of [0, 0.5, 1]) {
          const r = inner + out * (outer - inner);
          const angle = angleOf(day, days, out);
          expect(dayAt(Math.cos(angle) * r, Math.sin(angle) * r, days)).toBe(
            day
          );
        }
      }
    }
    expect(dayAt(0, 0, 31)).toBeNull();
    expect(dayAt(1, 1, 31)).toBeNull();
  });

  it("shows the exact value in the middle of a day", () => {
    const shares = armShares([100, 0, 50], 100);
    expect(shares).toHaveLength(12);
    expect(shares.slice(1, 3)).toEqual([1, 1]);
    expect(shares.slice(5, 7)).toEqual([0, 0]);
  });

  it("rounds the scale up", () => {
    const of = (credits_used: number, projected?: number) =>
      scaleMax([{ date: "2026-02-01T00:00:00Z", credits_used, projected }]);
    expect(scaleMax([])).toBe(10);
    expect(of(0)).toBe(10);
    expect(of(899)).toBe(1000);
    expect(of(1000)).toBe(1000);
    expect(of(900, 1200)).toBe(3000);
  });

  it("only calls full days since the first use the quietest", () => {
    const of = (credits: number[]) =>
      highlights(
        credits.map((credits_used, i) => ({
          date: `2026-02-0${i + 1}T00:00:00Z`,
          credits_used,
        })),
        new Date("2026-02-05T12:00:00Z")
      );
    // The 5th is today, the 6th is still to come.
    expect(of([0, 30, 90, 20, 5, 0])).toEqual({ busiest: 2, quietest: 3 });
    expect(of([0, 0, 0, 0, 5, 0])).toEqual({ busiest: 4, quietest: null });
    expect(of([0, 0, 0, 0, 0, 0])).toEqual({ busiest: null, quietest: null });
  });

  it("only projects the rest of today and later days", () => {
    const days = [9, 10, 11, 12].map((d) => ({
      date: `2026-02-${String(d).padStart(2, "0")}T00:00:00Z`,
      credits_used: 10,
    }));
    const now = new Date("2026-02-10T12:00:00Z");
    const forecast = { dailyRate: 100, projected: 1000 };
    const projected = (f: Parameters<typeof projectDays>[1]) =>
      projectDays(days, f, now).map((d) => d.projected);

    expect(projected(forecast)).toEqual([undefined, 50, 100, 100]);
    expect(
      projected({ ...forecast, runsOutAt: new Date("2026-02-11T06:00:00Z") })
    ).toEqual([undefined, 50, 100, undefined]);
    expect(projected(null)).toEqual(Array(4).fill(undefined));
  });
});
