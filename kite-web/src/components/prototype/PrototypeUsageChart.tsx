import {
  CSSProperties,
  KeyboardEvent,
  PointerEvent,
  useMemo,
  useState,
} from "react";
import BlackHole from "@/components/site/BlackHole";
import { PrototypeGetResponse } from "@/lib/types/wire.gen";
import { cn, formatMonthlyResetDate, formatNumber } from "@/lib/utils";
import styles from "./PrototypeUsageChart.module.css";
import { dayX, niceMax, threadPaths, viewWidth } from "./usageThreads";

// The plot is 100 high in the view, with the horizon at 80 and the top of the
// scale 60 above it. The CSS has the same numbers.
const horizon = 80;
const scaleHeight = 60;

const at = (x: number, y = 0) => ({ "--x": x, "--y": y } as CSSProperties);

export default function PrototypeUsageChart({
  usage,
}: {
  usage: PrototypeGetResponse;
}) {
  const { days, max, peak, paths } = useMemo(() => {
    const days = usage.days.map((day) => ({
      label: new Date(day!.date).toLocaleDateString(undefined, {
        month: "short",
        day: "numeric",
        timeZone: "UTC",
      }),
      credits: day!.credits_used,
    }));
    const values = days.map((d) => d.credits);
    const max = niceMax(values);
    return {
      days,
      max,
      peak: values.indexOf(Math.max(...values)),
      paths: threadPaths(values, max, scaleHeight),
    };
  }, [usage]);

  // The busiest day until another one is chosen.
  const [chosen, setChosen] = useState<number | null>(null);
  const index = Math.min(chosen ?? peak, days.length - 1);
  const day = days[index];
  if (!day) return null;

  const x = dayX(index, days.length);
  const y = day.credits / max;
  const used = usage.credits_used / Math.max(1, usage.credits_per_month);

  function choose(e: PointerEvent<HTMLElement>) {
    const rect = e.currentTarget.getBoundingClientRect();
    const share = (e.clientX - rect.left) / rect.width;
    const next = Math.round(share * (days.length + 1)) - 1;
    setChosen(Math.min(days.length - 1, Math.max(0, next)));
  }

  function onKeyDown(e: KeyboardEvent) {
    const next = {
      ArrowLeft: index - 1,
      ArrowDown: index - 1,
      ArrowRight: index + 1,
      ArrowUp: index + 1,
      Home: 0,
      End: days.length - 1,
    }[e.key];
    if (next === undefined) return;
    e.preventDefault();
    setChosen(Math.min(days.length - 1, Math.max(0, next)));
  }

  const threads = (lit?: boolean) =>
    paths.map((d, i) => {
      const share = (i + 1) / paths.length;
      const top = i === paths.length - 1;
      return (
        <path
          key={i}
          d={d}
          className={styles.rise}
          style={{ "--i": i } as CSSProperties}
          strokeWidth={top ? 2.5 : 1}
          strokeOpacity={top ? 1 : (lit ? 0.35 : 0.2) + share ** 2 * 0.45}
        />
      );
    });

  return (
    <section
      className="site-card overflow-hidden"
      aria-labelledby="usage-title"
    >
      <div className="flex flex-wrap items-end justify-between gap-x-12 gap-y-6 p-6 md:p-8 md:pb-6">
        <div>
          <h2 id="usage-title" className="text-muted-foreground">
            Monthly usage{" "}
            <span className="ml-1 rounded-full bg-muted px-2.5 py-1 text-xs">
              Demo data
            </span>
          </h2>
          <p className="site-title mt-3 text-5xl md:text-6xl">
            {formatNumber(usage.credits_used)}
          </p>
        </div>
        <div className="w-full max-w-xs text-sm text-muted-foreground">
          <p>
            <span className="font-semibold text-foreground">
              {Math.round(used * 100)}%
            </span>{" "}
            of {formatNumber(usage.credits_per_month)} credits used
          </p>
          <div className="my-3 h-1 rounded-full bg-muted" aria-hidden>
            <div
              className="h-full rounded-full bg-primary"
              style={{ width: `${Math.min(1, used) * 100}%` }}
            />
          </div>
          <p>Resets on {formatMonthlyResetDate()}</p>
        </div>
      </div>

      <div
        className={styles.plot}
        style={at(x, y)}
        role="slider"
        tabIndex={0}
        aria-label="Credits used on a day"
        aria-valuemin={1}
        aria-valuemax={days.length}
        aria-valuenow={index + 1}
        aria-valuetext={`${day.label}, ${formatNumber(day.credits)} credits`}
        onPointerDown={choose}
        onPointerMove={choose}
        onPointerLeave={(e) => e.pointerType === "mouse" && setChosen(null)}
        onKeyDown={onKeyDown}
      >
        <div className={styles.beam} />

        <Threads className={styles.mirror} flip>
          {threads()}
        </Threads>
        <Threads>{threads()}</Threads>
        <Threads className={styles.lit}>{threads(true)}</Threads>

        {[0, 0.5, 1].map((level) => (
          <div key={level} className={styles.level} style={at(0, level)}>
            {level > 0 && (
              <span className="text-xs text-muted-foreground">
                {formatNumber(max * level)}
              </span>
            )}
          </div>
        ))}
        {days.map((d, i) => (
          <div
            key={i}
            className={styles.at}
            style={at(dayX(i, days.length), d.credits / max)}
          >
            {i === peak ? (
              <BlackHole size={30} />
            ) : (
              <i className={styles.star} />
            )}
          </div>
        ))}
        {index !== peak && (
          <div className={cn(styles.at, styles.moves)}>
            <i className={styles.chosen} />
          </div>
        )}

        <div
          className={cn(
            styles.label,
            "rounded-xl border bg-card px-3 py-2 text-center"
          )}
        >
          <p className="text-lg font-semibold leading-tight tabular-nums">
            {formatNumber(day.credits)}
          </p>
          <p className="text-xs text-muted-foreground">
            {day.label}
            {index === peak && ", busiest day"}
          </p>
        </div>

        {days.map(
          (d, i) =>
            i % 5 === 0 && (
              <span
                key={i}
                className={cn(styles.day, "text-xs text-muted-foreground")}
                style={at(dayX(i, days.length))}
                data-minor={i % 10 ? "" : undefined}
              >
                {d.label}
              </span>
            )
        )}
      </div>

      <table className="sr-only">
        <caption>Credits used per day</caption>
        <tbody>
          {days.map((d, i) => (
            <tr key={i}>
              <th scope="row">{d.label}</th>
              <td>{formatNumber(d.credits)}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </section>
  );
}

function Threads({
  children,
  className,
  flip,
}: {
  children: React.ReactNode;
  className?: string;
  flip?: boolean;
}) {
  return (
    <svg
      aria-hidden
      className={cn(styles.threads, className)}
      viewBox={`0 0 ${viewWidth} 100`}
      preserveAspectRatio="none"
    >
      <g transform={`translate(0 ${horizon})${flip ? " scale(1 -0.22)" : ""}`}>
        {children}
      </g>
    </svg>
  );
}
