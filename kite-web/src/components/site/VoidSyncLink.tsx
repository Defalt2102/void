import env from "@/lib/env/client";
import { cn } from "@/lib/utils";
import { ArrowUpRightIcon } from "lucide-react";
import BlackHole from "./BlackHole";

// Undefined if whoever hosts Voidlink doesn't want the links.
export const voidsyncUrl = env.NEXT_PUBLIC_VOIDSYNC_LINK || undefined;

// The way to VoidSync, as a pill with its black hole.
export default function VoidSyncLink({ className }: { className?: string }) {
  if (!voidsyncUrl) return null;
  return (
    <a
      href={voidsyncUrl}
      target="_blank"
      rel="noopener"
      title="VoidSync, a live canvas for art, streams, and friends"
      className={cn(
        "group/vs ui-btn inline-flex h-9 items-center gap-3 overflow-hidden rounded-[11px] border bg-background pl-3.5 pr-2.5 text-sm font-medium outline-none hover:border-primary focus-visible:ring-2 focus-visible:ring-ring",
        className
      )}
    >
      <BlackHole
        size={13}
        className="transition-transform duration-500 group-hover/vs:scale-125"
      />
      VoidSync
      <ArrowUpRightIcon className="-ml-1.5 h-3.5 w-3.5 text-muted-foreground transition-transform group-hover/vs:-translate-y-0.5 group-hover/vs:translate-x-0.5" />
    </a>
  );
}
