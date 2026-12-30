import { cn } from "@/lib/utils";
import { LucideIcon } from "lucide-react";
import { ReactNode } from "react";

// The parts that the blocks of the app overview share. They need the site's
// tokens, which AppOverviewFrame puts on the page.

export function OverviewBlock({
  title,
  action,
  busy,
  children,
}: {
  title: string;
  // Shown next to the title, like a link to the page with more.
  action?: ReactNode;
  busy?: boolean;
  children: ReactNode;
}) {
  return (
    <section
      className="site-card flex h-full min-w-0 flex-col p-5 sm:p-6"
      aria-busy={busy}
    >
      <div className="mb-4 flex min-h-6 items-center justify-between gap-3">
        <h2 className="text-[15px] font-semibold">{title}</h2>
        {action}
      </div>
      {children}
    </section>
  );
}

// OverviewBar is a name with its number and share of the total. Without a
// value it's still loading and keeps its place.
export function OverviewBar({
  label,
  icon: Icon,
  color,
  value,
  share,
}: {
  label: string;
  icon?: LucideIcon;
  // A CSS color, for the bar and the icon or dot before the name.
  color: string;
  value?: ReactNode;
  // From 0 to 1.
  share?: number;
}) {
  return (
    <li>
      <div className="flex items-center gap-2 text-sm">
        {Icon ? (
          <Icon className="size-4 flex-none" style={{ color }} aria-hidden />
        ) : (
          <span
            className="size-2.5 flex-none rounded-full"
            style={{ backgroundColor: color }}
          />
        )}
        <span className="min-w-0 truncate">{label}</span>
        <span className="ml-auto flex-none tabular-nums">
          {value ?? <Placeholder className="h-3 w-10" />}
        </span>
      </div>
      <div className="mt-2 h-1.5 overflow-hidden rounded-full bg-muted">
        {!!share && (
          <div
            className="h-full rounded-full"
            style={{
              backgroundColor: color,
              width: `max(6px, ${share * 100}%)`,
            }}
          />
        )}
      </div>
    </li>
  );
}

// Placeholder holds the place of a text or number that's loading.
export function Placeholder({ className }: { className?: string }) {
  return (
    <span
      className={cn(
        "inline-block animate-pulse rounded-full bg-muted align-middle",
        className
      )}
      aria-hidden
    />
  );
}
