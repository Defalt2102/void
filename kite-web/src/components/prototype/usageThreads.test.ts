import { describe, expect, it } from "vitest";
import { curveAt, niceMax, threadCount, threadPaths } from "./usageThreads";

const values = [500, 900, 120, 120, 700];

describe("usage threads", () => {
  it("goes through every value without overshooting", () => {
    values.forEach((v, i) => expect(curveAt(values, i)).toBeCloseTo(v));
    for (let p = 0; p <= 4; p += 0.05) {
      expect(curveAt(values, p)).toBeGreaterThanOrEqual(120 - 1e-9);
      expect(curveAt(values, p)).toBeLessThanOrEqual(900 + 1e-9);
    }
  });

  it("draws the data as the top thread", () => {
    const top = threadPaths(values, 1000, 100).at(-1)!;
    // The second day is at two sixths of the width.
    expect(top).toContain("L333.3 -90.0");
  });

  it("handles months without usage", () => {
    expect(niceMax([0, 0])).toBe(1);
    expect(threadPaths([], 1, 100)).toEqual([]);
    for (const v of [[0], [0, 0], [7]]) {
      const paths = threadPaths(v, niceMax(v), 100);
      expect(paths).toHaveLength(threadCount);
      expect(paths.join()).not.toContain("NaN");
    }
  });

  it("rounds the scale up", () => {
    expect(niceMax([899])).toBe(1000);
    expect(niceMax([1000])).toBe(1000);
    expect(niceMax([1200])).toBe(2000);
  });
});
