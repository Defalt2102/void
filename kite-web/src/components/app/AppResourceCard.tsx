import { formatNumber } from "@/lib/utils";
import { ArrowRightIcon } from "lucide-react";
import Link from "next/link";
import { Url } from "url";
import { Placeholder } from "./AppOverviewBlock";

// AppResourceCard is a tile that links to what it counts. It follows its own
// width, since three of them share a row even on a phone.
export default function AppResourceCard({
  title,
  count,
  limit,
  actionTitle,
  actionHref,
}: {
  title: string;
  // Undefined while it's loading.
  count: number | undefined;
  // The plan's limit, 0 or undefined when there is none.
  limit?: number;
  actionTitle: string;
  actionHref: Partial<Url> | string;
}) {
  return (
    <div className="h-full min-w-0 [container-type:inline-size]">
      <Link
        href={actionHref}
        className="site-card site-card-link group flex h-full flex-col p-3 outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:ring-offset-background [@container_(min-width:200px)]:p-5"
      >
        <span className="flex min-h-7 flex-wrap items-baseline gap-x-1.5 [@container_(min-width:200px)]:min-h-10">
          {count === undefined ? (
            <Placeholder className="h-5 w-10 self-center" />
          ) : (
            <span className="site-title text-2xl [@container_(min-width:200px)]:text-4xl">
              {formatNumber(count)}
            </span>
          )}
          {count !== undefined && !!limit && (
            <span className="text-xs leading-none text-muted-foreground [@container_(min-width:200px)]:text-base [@container_(min-width:200px)]:leading-none">
              / {formatNumber(limit)}
            </span>
          )}
        </span>
        <span className="mt-1 text-[13px] font-semibold leading-tight [@container_(min-width:200px)]:text-[15px]">
          {title}
        </span>
        <span className="sr-only [@container_(min-width:200px)]:not-sr-only">
          <span className="mt-3 flex items-center gap-1 text-sm text-muted-foreground transition-colors group-hover:text-primary">
            {actionTitle}
            <ArrowRightIcon className="size-3.5" />
          </span>
        </span>
      </Link>
    </div>
  );
}
