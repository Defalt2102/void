import DiscordReplyMockup from "@/components/landing/DiscordReplyMockup";
import { cn } from "@/lib/utils";
import { RotateCcwIcon, WorkflowIcon } from "lucide-react";
import { useEffect, useRef, useState } from "react";
import type { Demo, DemoStep } from "./demos";
import { prefersReducedMotion, useOnScreen } from "./motion";
import SiteBlock from "./SiteBlock";

const kindColors: Record<DemoStep["kind"], string> = {
  entry: "bg-yellow-500/15 text-yellow-700 dark:text-yellow-400",
  action: "bg-blue-500/15 text-blue-700 dark:text-blue-400",
  control: "bg-green-500/15 text-green-700 dark:text-green-400",
};

const stepTime = 650;

// A flow that runs block by block and ends with the bot's message in Discord.
// Plain HTML instead of the editor's canvas, so it's in the page from the
// start and costs next to nothing. It runs once when it's scrolled to.
export default function FlowDemo({
  demo,
  wide,
  className,
}: {
  demo: Demo;
  // Discord next to the blocks instead of below them, from md up.
  wide?: boolean;
  className?: string;
}) {
  const ref = useRef<HTMLDivElement>(null);
  const onScreen = useOnScreen(ref);
  const last = demo.steps.length;
  // How many blocks have run. Discord answers one step after the last.
  const [ran, setRan] = useState(0);
  const done = ran > last;

  useEffect(() => setRan(0), [demo]);

  useEffect(() => {
    if (!onScreen || done) return;
    if (prefersReducedMotion()) {
      setRan(last + 1);
      return;
    }
    const timer = setTimeout(
      () => setRan((r) => r + 1),
      ran === last ? 900 : stepTime
    );
    return () => clearTimeout(timer);
  }, [onScreen, ran, done, last]);

  return (
    <div ref={ref} className={className}>
      <SiteBlock
        title={demo.command ? `/${demo.command}` : demo.label}
        icon={WorkflowIcon}
        className="h-full"
        bodyClassName={cn(
          "grid gap-5 p-5",
          wide && "md:grid-cols-[minmax(0,5fr)_minmax(0,6fr)] md:gap-8 md:p-7"
        )}
        actions={
          <button
            type="button"
            onClick={() => setRan(0)}
            disabled={!done}
            aria-label="Run it again"
            title="Run it again"
            className="ui-btn grid h-8 w-8 place-items-center rounded-[10px] text-muted-foreground outline-none hover:bg-accent hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring disabled:opacity-40"
          >
            <RotateCcwIcon className="h-4 w-4" />
          </button>
        }
      >
        <ol className="self-center">
          {demo.steps.map((step, i) => (
            <li key={i}>
              {i > 0 && (
                <div
                  className="flow-line ml-[29px] h-5"
                  data-on={ran >= i ? "" : undefined}
                />
              )}
              <div
                className={cn(
                  "flex items-center gap-3 rounded-xl border bg-background p-3 transition-colors duration-300",
                  ran > i && "border-primary/60"
                )}
              >
                <span
                  className={cn(
                    "grid h-9 w-9 flex-none place-items-center rounded-lg",
                    kindColors[step.kind]
                  )}
                >
                  <step.icon className="h-[18px] w-[18px]" />
                </span>
                <span className="min-w-0">
                  <span className="block truncate text-sm font-semibold">
                    {step.title}
                  </span>
                  <span className="block truncate text-xs text-muted-foreground">
                    {step.detail}
                  </span>
                </span>
              </div>
            </li>
          ))}
        </ol>

        {/* The answer always takes its space, so nothing jumps. */}
        <div className="relative self-center">
          <div
            className={cn(
              "absolute inset-0 rounded-lg border border-dashed transition-opacity duration-300",
              done && "opacity-0"
            )}
          />
          <div className={cn(done ? "site-pop" : "opacity-0")}>
            <DiscordReplyMockup
              command={demo.command}
              event={demo.event}
              content={demo.reply}
            />
          </div>
          {ran === last && (
            <div className="flow-typing absolute inset-x-0 bottom-0 flex items-center gap-1 p-4 text-xs text-muted-foreground">
              <i />
              <i />
              <i />
              <span className="ml-2">My Bot is typing</span>
            </div>
          )}
        </div>
      </SiteBlock>
    </div>
  );
}
