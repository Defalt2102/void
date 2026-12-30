import Reveal from "@/components/site/Reveal";
import { cn } from "@/lib/utils";
import { ArrowRightIcon, LucideIcon } from "lucide-react";
import Link from "next/link";

export interface Point {
  title: string;
  description: string;
  icon?: LucideIcon;
  // Links to a page that tells more, like a guide.
  href?: string;
}

// How wide a point is out of 6 columns, so the rows are always full: three in
// a row, with rows of two for what's left over.
function span(i: number, count: number) {
  const rest = count % 3;
  const pairs = rest === 1 ? 4 : rest;
  return i >= count - pairs ? "md:col-span-3" : "md:col-span-2";
}

// Points that belong together, in one card with lines between them.
export default function Points({ points }: { points: Point[] }) {
  return (
    <Reveal>
      <ul className="site-card grid grid-cols-1 gap-px overflow-hidden bg-border md:grid-cols-6">
        {points.map((point, i) => (
          <li
            key={point.title}
            className={cn(
              "bg-card p-6",
              span(i, points.length),
              point.href &&
                "group relative transition-colors focus-within:bg-accent hover:bg-accent"
            )}
          >
            {point.icon && <point.icon className="mb-4 h-6 w-6 text-primary" />}
            <h3 className="text-lg font-semibold">
              {point.href ? (
                // The whole cell is the link.
                <Link
                  href={point.href}
                  className="flex items-center justify-between gap-3 rounded-md outline-none after:absolute after:inset-0 focus-visible:ring-2 focus-visible:ring-ring"
                >
                  {point.title}
                  <ArrowRightIcon className="h-5 w-5 flex-none text-primary transition-transform duration-300 group-hover:translate-x-1" />
                </Link>
              ) : (
                point.title
              )}
            </h3>
            <p className="mt-2 text-muted-foreground">{point.description}</p>
          </li>
        ))}
      </ul>
    </Reveal>
  );
}
