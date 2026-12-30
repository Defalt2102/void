import {
  CSSProperties,
  KeyboardEvent,
  PointerEvent,
  useEffect,
  useMemo,
  useRef,
  useState,
} from "react";
import { prefersReducedMotion, useOnScreen } from "@/components/site/motion";
import {
  angleOf,
  armShares,
  armsPerDay,
  dayAt,
  dayLabel,
  expectedOf,
  GalaxyDay,
  inner,
  outer,
  rows,
  scaleMax,
} from "./geometry";
import { cn, formatNumber } from "@/lib/utils";
import styles from "./UsageGalaxy.module.css";

const labelsAt = 0.955;

const noDays: GalaxyDay[] = [];

// The credits an app used on every day of the month, as a galaxy around a black
// hole: the further out a day glows, the more it used. Square, as wide as its
// parent, for 260 to 720 px. Needs the tokens and fonts of .void-site.
export default function UsageGalaxy({
  days,
  className,
}: {
  // Every day of the month in order, also the ones to come. Undefined while
  // it's loading. Changes flow in, so keep the array the same between renders.
  days: GalaxyDay[] | undefined;
  className?: string;
}) {
  const shownDays = days ?? noDays;
  const count = shownDays.length;

  const { peak, goal } = useMemo(() => {
    const used = shownDays.map((d) => d.credits_used);
    const total = shownDays.map(expectedOf);
    const max = scaleMax(shownDays);
    // Null until something was used.
    const most = Math.max(0, ...used);
    const peak = most > 0 ? used.indexOf(most) : null;
    return {
      peak,
      goal: {
        used: armShares(used, max),
        total: armShares(total, max),
        star: peak ?? 0,
        tip: most / max,
      },
    };
  }, [shownDays]);

  // Until a day is chosen it's the busiest one, or today without any usage.
  const [chosen, setChosen] = useState<number | null>(null);
  const today = shownDays.findLastIndex((d) => new Date(d.date) <= new Date());
  const index = Math.min(chosen ?? peak ?? Math.max(0, today), count - 1);
  const day: GalaxyDay | undefined = shownDays[index];

  const galaxyRef = useRef<HTMLDivElement>(null);
  const canvasRef = useRef<HTMLCanvasElement>(null);
  const onScreen = useOnScreen(galaxyRef);

  // What the drawing moves towards, and how to wake it up for that.
  const goalRef = useRef(goal);
  const focusRef = useRef({ day: index, on: false });
  const wakeRef = useRef<() => void>(() => {});
  useEffect(() => {
    goalRef.current = goal;
    focusRef.current = { day: index, on: chosen !== null };
    wakeRef.current();
  }, [goal, index, chosen]);

  // Draws only while something moves.
  useEffect(() => {
    const canvas = canvasRef.current!;
    const ctx = canvas.getContext("2d");
    if (!ctx) return;
    const still = prefersReducedMotion();
    // The dots are there while the days are loading, just not lit.
    const slots = count || 31;
    const arms = slots * armsPerDay;
    const used: number[] = Array(arms).fill(0);
    const total: number[] = Array(arms).fill(0);
    let { star, tip } = goalRef.current;
    used.forEach((_, i) => {
      used[i] = goalRef.current.used[i] ?? 0;
      total[i] = goalRef.current.total[i] ?? 0;
    });
    let start = 0;
    let last = 0;
    let focus = focusRef.current.day;
    let strength = 0;
    let frame = 0;
    let colors = readColors(canvas);

    const draw = (now: number) => {
      frame = 0;
      start ||= now;
      const step = still ? 1 : 1 - Math.exp(-(now - (last || now)) / 90);
      last = now;
      const goal = goalRef.current;
      const target = focusRef.current;
      let moving = 0;
      const towards = (from: number, to: number, speed: number) => {
        moving = Math.max(moving, Math.abs(to - from));
        return from + (to - from) * (still ? 1 : step * speed);
      };
      focus = towards(focus, target.day, 1);
      strength = towards(strength, target.on ? 1 : 0, 1);
      for (let i = 0; i < arms; i++) {
        used[i] = towards(used[i], goal.used[i] ?? 0, 0.45);
        total[i] = towards(total[i], goal.total[i] ?? 0, 0.45);
      }
      star = towards(star, goal.star, 0.45);
      tip = towards(tip, goal.tip, 0.45);
      const age = still ? 9 : (now - start) / 1000;

      const size = canvas.clientWidth;
      const ratio = window.devicePixelRatio || 1;
      const pixels = Math.round(size * ratio);
      if (canvas.width !== pixels || canvas.height !== pixels) {
        canvas.width = canvas.height = pixels;
      }
      const half = size / 2;
      ctx.setTransform(ratio, 0, 0, ratio, half * ratio, half * ratio);
      ctx.clearRect(-half, -half, size, size);

      // Halfway and the top of the scale.
      ctx.globalAlpha = 1;
      ctx.strokeStyle = colors.line;
      ctx.lineWidth = 1;
      for (const share of [0.5, 1]) {
        ctx.beginPath();
        ctx.arc(0, 0, (inner + share * (outer - inner) + 0.012) * half, 0, 7);
        ctx.stroke();
      }

      const spin = (1 - ease(age / 1.8)) * -0.9;
      const dot = half / 300;
      for (let arm = 0; arm < arms; arm++) {
        const at = (arm + 0.5) / armsPerDay - 0.5;
        const arrived = ease((age - 0.15 - at * 0.022) / 1.3);
        const reach = reachOf(used[arm]) * arrived;
        const expected = reachOf(total[arm]) * arrived;
        const near = Math.exp(-(((at - focus) / 0.62) ** 2)) * strength;
        const calm = 1 - 0.5 * strength * (1 - near);
        for (let row = 0; row < rows; row++) {
          const out = (row + 0.5) / rows;
          const lit = share(reach - row);
          const soon = share(expected - row);
          // Every other row sits between the arms, like seeds in a flower.
          const shift = ((row % 2) - 0.5) / (armsPerDay * 2);
          const angle = angleOf(at + shift, slots, out) + spin * (1.3 - out);
          const r = (inner + out * (outer - inner)) * half;
          const x = Math.cos(angle) * r;
          const y = Math.sin(angle) * r;

          if (soon < 1 && lit < 1) {
            ctx.globalAlpha = 0.6 * (1 - soon) * ease(age / 1.2);
            ctx.fillStyle = colors.dot;
            circle(ctx, x, y, dot * (0.8 + out * 0.7));
          }
          // What is still to come is as large, but faint.
          if (soon > lit) {
            ctx.globalAlpha = (soon - lit) * calm * (0.3 + near * 0.35);
            ctx.fillStyle = colors.accent;
            circle(ctx, x, y, dot * (1.2 + out * 1.6 + near * 1.2));
          }
          if (lit > 0) {
            const crest = share(1 - (reach - row - 1) / 3.5);
            const light = Math.max(out, crest, near);
            ctx.globalAlpha = lit * calm * (0.5 + 0.5 * light);
            ctx.fillStyle =
              near > 0.5
                ? colors.bright
                : crest > 0.7
                ? colors.crest
                : colors.accent;
            const radius = 1.2 + out * 1.9 + crest * 0.8 + near * 1.2;
            circle(ctx, x, y, dot * lit * radius);
          }
        }
      }

      // The busiest day has a warm star at its end.
      if (tip > 0.001) {
        const shine = ease((age - 0.8) / 0.8) * share(tip * 40);
        const end = tip * shine;
        const angle = angleOf(star, slots, end) + spin * (1.3 - end);
        const r = (inner + end * (outer - inner) + 0.012) * half;
        const x = Math.cos(angle) * r;
        const y = Math.sin(angle) * r;
        ctx.globalAlpha = shine;
        const glow = ctx.createRadialGradient(x, y, 0, x, y, dot * 30);
        glow.addColorStop(0, colors.emberGlow);
        glow.addColorStop(1, colors.emberOut);
        ctx.fillStyle = glow;
        circle(ctx, x, y, dot * 30);
        ctx.fillStyle = colors.ember;
        circle(ctx, x, y, Math.max(4, dot * 6.5));
      }

      if (age > 3 && moving < 0.001) last = 0;
      else frame = requestAnimationFrame(draw);
    };
    const wake = () => {
      frame ||= requestAnimationFrame(draw);
    };
    wakeRef.current = wake;

    const resize = new ResizeObserver(wake);
    resize.observe(canvas);
    const theme = new MutationObserver(() => {
      colors = readColors(canvas);
      wake();
    });
    theme.observe(document.documentElement, { attributeFilter: ["class"] });
    return () => {
      wakeRef.current = () => {};
      resize.disconnect();
      theme.disconnect();
      cancelAnimationFrame(frame);
    };
  }, [count]);

  function choose(e: PointerEvent<HTMLElement>) {
    const rect = e.currentTarget.getBoundingClientRect();
    const x = ((e.clientX - rect.left) / rect.width) * 2 - 1;
    const y = ((e.clientY - rect.top) / rect.height) * 2 - 1;
    setChosen(dayAt(x, y, count));
  }

  function onKeyDown(e: KeyboardEvent) {
    const next = {
      ArrowLeft: index - 1,
      ArrowDown: index - 1,
      ArrowRight: index + 1,
      ArrowUp: index + 1,
      Home: 0,
      End: count - 1,
    }[e.key];
    if (next === undefined) return;
    e.preventDefault();
    setChosen(Math.min(count - 1, Math.max(0, next)));
  }

  // Days to come only have what is expected of them.
  const ahead = !!day && index > today;
  const value = !day
    ? ""
    : ahead && day.projected
    ? `~${formatNumber(day.projected)}`
    : formatNumber(day.credits_used);
  const note = !day
    ? ""
    : ahead
    ? day.projected
      ? "expected"
      : "still ahead"
    : index === today
    ? "so far"
    : "";

  return (
    <div className={className}>
      <div
        ref={galaxyRef}
        className={styles.galaxy}
        {...(day
          ? {
              role: "slider",
              tabIndex: 0,
              "aria-label": "Credits used on a day",
              "aria-valuemin": 1,
              "aria-valuemax": count,
              "aria-valuenow": index + 1,
              "aria-valuetext": `${dayLabel(day.date)}, ${value} credits${
                note && `, ${note}`
              }`,
              onPointerDown: choose,
              onPointerMove: choose,
              onPointerLeave: (e: PointerEvent) => {
                if (e.pointerType === "mouse") setChosen(null);
              },
              onKeyDown,
            }
          : { "aria-busy": true })}
      >
        <span
          aria-hidden
          className={cn("black-hole", styles.hole)}
          data-rest={onScreen ? undefined : ""}
        >
          <i className="glow" />
          <i className="halo" />
          <i className="core" />
        </span>
        <canvas ref={canvasRef} aria-hidden />
        {day && (
          <div
            className={styles.readout}
            // Long numbers get smaller, so they stay on the black hole.
            style={
              {
                "--fit": Math.min(7.4, 28 / Math.max(1, value.length)),
              } as CSSProperties
            }
          >
            <strong className="site-title">{value}</strong>
            <span>{dayLabel(day.date)}</span>
            {note && <span>{note}</span>}
          </div>
        )}
        {shownDays.map((d, i) => {
          if (i % 5 !== 0) return null;
          const angle = angleOf(i, count, 1);
          return (
            <span
              key={d.date}
              aria-hidden
              className={cn(styles.day, "text-xs text-muted-foreground")}
              style={{
                left: `${50 + Math.cos(angle) * labelsAt * 50}%`,
                top: `${50 + Math.sin(angle) * labelsAt * 50}%`,
              }}
            >
              {dayLabel(d.date)}
            </span>
          );
        })}
      </div>
    </div>
  );
}

function share(n: number) {
  return Math.min(1, Math.max(0, n));
}

function ease(t: number) {
  return 1 - (1 - share(t)) ** 4;
}

// reachOf is how many dots of an arm are lit. A little usage still shows.
function reachOf(value: number) {
  return value > 0.0005 ? Math.max(0.6, value * rows) : 0;
}

function circle(
  ctx: CanvasRenderingContext2D,
  x: number,
  y: number,
  r: number
) {
  ctx.beginPath();
  ctx.arc(x, y, r, 0, 2 * Math.PI);
  ctx.fill();
}

function readColors(el: Element) {
  const style = getComputedStyle(el);
  const token = (name: string, alpha = 1) =>
    `hsl(${style.getPropertyValue(name).trim()} / ${alpha})`;
  const accent = token("--primary");
  const bright = token("--foreground");
  return {
    accent,
    bright,
    crest: `color-mix(in oklab, ${accent} 45%, ${bright})`,
    dot: token("--dot"),
    line: token("--border"),
    ember: token("--ember"),
    emberGlow: token("--ember", 0.45),
    emberOut: token("--ember", 0),
  };
}
