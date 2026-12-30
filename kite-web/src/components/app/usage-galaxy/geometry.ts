import { dayMs, UsageForecast } from "@/lib/usageForecast";

// A day of the usage graph. projected is what is still expected of it, on top
// of credits_used.
export interface GalaxyDay {
  date: string;
  credits_used: number;
  projected?: number;
}

export const armsPerDay = 4;
export const rows = 23;

// Everything is a share of half the graph's width.
export const inner = 0.375;
export const outer = 0.885;

// How far an arm turns on its way out, and the space between the last day and
// the first one.
const twist = 1.05;
const gap = 0.3;
const sweep = 2 * Math.PI - gap;

// projectDays adds what the forecast expects of today and the days after it.
// Today only gets the hours that are left, and the bot stops once its credits
// run out.
export function projectDays(
  days: { date: string; credits_used: number }[],
  forecast: UsageForecast | null,
  now = new Date()
): GalaxyDay[] {
  return days.map(({ date, credits_used }) => {
    const start = new Date(date);
    const left = Math.min(1, (start.getTime() + dayMs - now.getTime()) / dayMs);
    const runs =
      forecast &&
      left > 0 &&
      !(forecast.runsOutAt && start > forecast.runsOutAt);
    return {
      date,
      credits_used,
      projected: runs ? Math.round(forecast.dailyRate * left) : undefined,
    };
  });
}

// highlights are the busiest and quietest day. Only full days since the first
// use can be the quietest, so not today or days before the app existed. Both
// are null without usage, and the quietest until there are days to compare.
export function highlights(days: GalaxyDay[], now = new Date()) {
  const used = days.map((d) => d.credits_used);
  const most = Math.max(0, ...used);
  if (most === 0) return { busiest: null, quietest: null };

  const busiest = used.indexOf(most);
  const first = used.findIndex((credits) => credits > 0);
  let quietest: number | null = null;
  for (let i = first; i < days.length; i++) {
    if (new Date(days[i].date).getTime() + dayMs > now.getTime()) break;
    if (i === busiest) continue;
    if (quietest === null || used[i] < used[quietest]) quietest = i;
  }
  return { busiest, quietest };
}

// expectedOf is what a day will have used once it's over.
export function expectedOf(day: GalaxyDay) {
  return day.credits_used + (day.projected ?? 0);
}

export function dayLabel(date: string) {
  return new Date(date).toLocaleDateString(undefined, {
    month: "short",
    day: "numeric",
    timeZone: "UTC",
  });
}

// scaleMax is the credits of the outer ring, a round number above every day.
export function scaleMax(days: GalaxyDay[]) {
  const max = Math.max(10, ...days.map(expectedOf));
  const step = 10 ** Math.floor(Math.log10(max));
  return [1, 2, 3, 4, 5, 6, 8, 10].find((n) => n * step >= max)! * step;
}

// armShares is how far each arm reaches, 0 to 1. The two arms in the middle of
// a day have exactly its value, the others lead over to the days next to it.
export function armShares(values: number[], max: number) {
  return values.flatMap((value, day) => {
    const towards = (next: number) => {
      const other = values[next] ?? value;
      return value + (other - value) * 0.3;
    };
    return [towards(day - 1), value, value, towards(day + 1)].map(
      (v) => v / max
    );
  });
}

// angleOf is where a day is, at a share of the way out from 0 to 1. The first
// day ends at the top, and the others follow clockwise.
export function angleOf(day: number, days: number, out: number) {
  const turn = ((day + 0.5) / days) * sweep;
  return -Math.PI / 2 + gap / 2 + turn - twist * (1 - out);
}

// dayAt is the day at a point, with the middle at 0, 0 and the edges at 1. It's
// null outside of the arms.
export function dayAt(x: number, y: number, days: number) {
  const r = Math.hypot(x, y);
  if (r < inner * 0.8 || r > 1.02) return null;
  const out = Math.min(1, Math.max(0, (r - inner) / (outer - inner)));
  const turn = Math.atan2(y, x) - angleOf(-0.5, days, out);
  const round = 2 * Math.PI;
  const share = (((turn % round) + round) % round) / sweep;
  // In the space between them, the closer one of the last and first day.
  if (share > 1 + gap / sweep / 2) return 0;
  return Math.min(days - 1, Math.floor(share * days));
}
