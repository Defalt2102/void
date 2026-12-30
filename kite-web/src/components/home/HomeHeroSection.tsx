import { Button } from "@/components/ui/button";
import env from "@/lib/env/client";
import { cn } from "@/lib/utils";
import { UsersIcon, VariableIcon } from "lucide-react";
import Link from "next/link";
import { PointerEvent, ReactNode, useRef } from "react";
import { helloDemo } from "../site/demos";
import FlowDemo from "../site/FlowDemo";
import { ArrowLink, siteWidth } from "../site/Section";
import SiteBlock from "../site/SiteBlock";

export default function HomeHeroSection() {
  return (
    <section
      className={cn(
        siteWidth,
        "grid grid-cols-1 items-center gap-12 pb-12 pt-14 md:pt-20 lg:grid-cols-[minmax(0,1.05fr)_minmax(0,1fr)]"
      )}
    >
      <div className="min-w-0 text-center lg:text-start">
        <h1 className="site-title text-[2.6rem] sm:text-6xl lg:text-[4.1rem]">
          Make <span className="text-primary">Discord bots</span> with Voidlink
        </h1>

        <p className="mx-auto mt-6 max-w-xl text-pretty text-lg text-muted-foreground md:text-xl lg:mx-0">
          Voidlink is a free Discord bot maker. Build your own bot with slash
          commands, buttons, events, and AI in a visual editor, without writing
          code. We host it for you 24/7, even on quiet days.
        </p>

        <div className="mt-8 flex flex-col justify-center gap-3 sm:flex-row lg:justify-start">
          <Button size="lg" asChild>
            <Link href="/apps">Start building</Link>
          </Button>
          <Button size="lg" variant="outline" asChild>
            <a href="#how-it-works">See how it works</a>
          </Button>
        </div>

        <ArrowLink href={env.NEXT_PUBLIC_GITHUB_LINK} className="mt-6 text-sm">
          Open source on GitHub
        </ArrowLink>
      </div>

      <div className="min-w-0 space-y-4">
        <Draggable>
          <FlowDemo demo={helloDemo} />
        </Draggable>
        <div className="hidden gap-4 sm:grid sm:grid-cols-2">
          <Draggable>
            <SiteBlock title="Members" icon={UsersIcon} className="h-full">
              <ul className="space-y-2.5 text-sm">
                {members.map((m) => (
                  <li key={m.name} className="flex items-center gap-2.5">
                    <span className="grid h-7 w-7 flex-none place-items-center rounded-full bg-muted text-sm">
                      {m.emoji}
                    </span>
                    <span className="flex-1 truncate font-medium">
                      {m.name}
                    </span>
                    <span className="truncate text-xs text-muted-foreground">
                      {m.detail}
                    </span>
                  </li>
                ))}
              </ul>
            </SiteBlock>
          </Draggable>
          <Draggable>
            <SiteBlock
              title="Stored variables"
              icon={VariableIcon}
              className="h-full"
            >
              <dl className="space-y-2.5 text-sm">
                {variables.map((v) => (
                  <div
                    key={v.name}
                    className="flex h-7 items-center justify-between gap-3"
                  >
                    <dt className="truncate font-mono text-xs">{v.name}</dt>
                    <dd className="rounded-lg bg-muted px-2 py-0.5 text-xs font-medium tabular-nums">
                      {v.value}
                    </dd>
                  </div>
                ))}
              </dl>
            </SiteBlock>
          </Draggable>
        </div>
      </div>
    </section>
  );
}

const members = [
  { name: "My Bot", emoji: "🤖", detail: "Online 24/7" },
  { name: "Alex", emoji: "🦊", detail: "Level 3" },
  { name: "Sam", emoji: "🐼", detail: "New" },
];

const variables = [
  { name: "greetings", value: "128" },
  { name: "xp", value: "1,240" },
  { name: "tickets", value: "7" },
];

// Can be picked up with the mouse like a block in VoidSync, and springs back
// when let go. Writes to the element directly, so nothing renders on a move.
function Draggable({ children }: { children: ReactNode }) {
  const ref = useRef<HTMLDivElement>(null);
  const start = useRef<{ x: number; y: number } | null>(null);

  const onPointerDown = (e: PointerEvent) => {
    // A finger has to scroll the page.
    if (e.pointerType !== "mouse" || e.button !== 0) return;
    if ((e.target as Element).closest("button, a")) return;
    start.current = { x: e.clientX, y: e.clientY };
    ref.current?.setPointerCapture(e.pointerId);
    ref.current?.setAttribute("data-held", "");
  };
  const onPointerMove = (e: PointerEvent) => {
    if (!start.current || !ref.current) return;
    const x = e.clientX - start.current.x;
    const y = e.clientY - start.current.y;
    ref.current.style.transform = `translate(${x}px, ${y}px) rotate(${Math.max(
      -4,
      Math.min(4, x / 60)
    )}deg) scale(1.02)`;
  };
  const drop = () => {
    if (!start.current || !ref.current) return;
    start.current = null;
    ref.current.removeAttribute("data-held");
    ref.current.style.transform = "";
  };

  return (
    <div
      ref={ref}
      onPointerDown={onPointerDown}
      onPointerMove={onPointerMove}
      onPointerUp={drop}
      onPointerCancel={drop}
      onLostPointerCapture={drop}
      className="relative transition-transform duration-700 [transition-timing-function:var(--spring)] data-[held]:z-20 data-[held]:transition-none [@media(hover:hover)]:cursor-grab [@media(hover:hover)]:select-none [@media(hover:hover)]:data-[held]:cursor-grabbing"
    >
      {children}
    </div>
  );
}
