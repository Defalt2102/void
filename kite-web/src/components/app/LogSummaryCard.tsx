import { useLogSummaryQuery } from "@/lib/api/queries";
import { useAppId } from "@/lib/hooks/params";
import { cn, formatNumber } from "@/lib/utils";
import {
  ArrowRightIcon,
  BugIcon,
  CircleXIcon,
  InfoIcon,
  TriangleAlertIcon,
} from "lucide-react";
import Link from "next/link";
import { OverviewBar, OverviewBlock, Placeholder } from "./AppOverviewBlock";

const levels = [
  {
    key: "total_errors",
    label: "Errors",
    icon: CircleXIcon,
    color: "hsl(var(--destructive))",
  },
  {
    key: "total_warnings",
    label: "Warnings",
    icon: TriangleAlertIcon,
    color: "oklch(0.64 0.13 90)",
  },
  {
    key: "total_infos",
    label: "Info",
    icon: InfoIcon,
    color: "oklch(0.62 0.17 250)",
  },
  {
    key: "total_debugs",
    label: "Debug",
    icon: BugIcon,
    color: "hsl(var(--muted-foreground))",
  },
] as const;

export default function LogSummaryCard() {
  const appId = useAppId();
  const { data, isPending } = useLogSummaryQuery(appId);
  const summary = data?.success ? data.data : undefined;

  return (
    <OverviewBlock
      title="Logs"
      busy={isPending}
      action={
        <Link
          href={{ pathname: "/apps/[appId]/logs", query: { appId } }}
          className="-mx-2 -my-1 flex items-center gap-1 rounded-[9px] px-2 py-1 text-sm text-muted-foreground outline-none transition-colors hover:text-primary focus-visible:ring-2 focus-visible:ring-ring"
        >
          View logs
          <ArrowRightIcon className="size-3.5" />
        </Link>
      }
    >
      {!isPending && !summary?.total_entries ? (
        <p className="text-sm text-muted-foreground">
          {summary
            ? "No logs in the last 24 hours."
            : "Logs can't be loaded right now."}
        </p>
      ) : (
        <>
          <p
            className={cn(
              "mb-4 flex min-h-9 flex-wrap gap-x-2 text-sm text-muted-foreground",
              summary ? "items-baseline" : "items-center"
            )}
          >
            {summary ? (
              <span className="site-title text-3xl text-foreground">
                {formatNumber(summary.total_entries)}
              </span>
            ) : (
              <Placeholder className="h-6 w-16" />
            )}
            in the last 24 hours
          </p>
          <ul className="grid gap-4">
            {levels.map(({ key, ...level }) => (
              <OverviewBar
                key={key}
                {...level}
                value={summary && formatNumber(summary[key])}
                share={summary && summary[key] / summary.total_entries}
              />
            ))}
          </ul>
        </>
      )}
    </OverviewBlock>
  );
}
