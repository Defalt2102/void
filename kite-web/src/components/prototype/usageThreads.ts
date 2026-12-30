// The shape of the usage graph: threads of light that rise from a horizon. The
// top one is the data. The ones below only follow it, and are drawn towards
// the busiest day as if it had gravity.

export const threadCount = 30;
export const viewWidth = 1000;
// The threads are drawn above y = 0, up to 1 for the top of the scale.
const samplesPerDay = 6;

// niceMax is the top of the scale, a round number above every value.
export function niceMax(values: number[]) {
  const max = Math.max(1, ...values);
  const step = 10 ** Math.floor(Math.log10(max));
  const top = [1, 2, 5, 10].find((n) => n * step >= max)!;
  return top * step;
}

// dayX is where a day is, as a share of the width. There's one day of space at
// both ends.
export function dayX(index: number, days: number) {
  return (index + 1) / (days + 1);
}

// curveAt reads a smooth curve through the values, at a position in days. It
// goes exactly through each value and never above or below its neighbors. Past
// both ends it goes on in the same direction and soon levels out.
export function curveAt(values: number[], position: number) {
  const last = values.length - 1;
  if (last > 0 && (position < 0 || position > last)) {
    const [end, before] = position < 0 ? [0, 1] : [last, last - 1];
    const beyond = Math.abs(position - end);
    const level = 1 - Math.exp(-beyond / 0.35);
    const value = values[end] + (values[end] - values[before]) * 0.35 * level;
    return Math.min(Math.max(...values), Math.max(0, value));
  }
  const p = Math.min(last, Math.max(0, position));
  const i = Math.min(Math.floor(p), Math.max(0, last - 1));
  const t = p - i;
  const slope = (n: number) => {
    if (last === 0) return 0;
    if (n <= 0) return values[1] - values[0];
    if (n >= last) return values[last] - values[last - 1];
    const a = values[n] - values[n - 1];
    const b = values[n + 1] - values[n];
    return a * b <= 0 ? 0 : (2 * a * b) / (a + b);
  };
  const y0 = values[i];
  const y1 = values[Math.min(i + 1, last)];
  return (
    y0 * (1 + 2 * t) * (1 - t) ** 2 +
    slope(i) * t * (1 - t) ** 2 +
    y1 * t * t * (3 - 2 * t) +
    slope(i + 1) * t * t * (t - 1)
  );
}

// threadPaths are from the lowest thread to the top one. The view's height is
// the scale, so a value of max is at -height.
export function threadPaths(values: number[], max: number, height: number) {
  if (values.length === 0) return [];
  const peak = values.indexOf(Math.max(...values));
  const steps = (values.length + 1) * samplesPerDay;

  return Array.from({ length: threadCount }, (_, k) => {
    const share = (k + 1) / threadCount;
    const below = 1 - share;
    let path = "";
    for (let s = 0; s <= steps; s++) {
      const day = s / samplesPerDay - 1;
      // Lower threads lag behind, so they cross like fabric.
      const lag = below * 2.4;
      const follow =
        curveAt(values, day) * (1 - below * 0.5) +
        curveAt(values, day - lag) * below * 0.5;
      const pull = 0.72 * Math.exp(-(((day - peak) / 1.7) ** 2));
      const level = share + below * pull;
      const x = (s / steps) * viewWidth;
      const y = -((follow * level) / max) * height;
      path += `${s ? "L" : "M"}${x.toFixed(1)} ${y.toFixed(1)}`;
    }
    return path;
  });
}
