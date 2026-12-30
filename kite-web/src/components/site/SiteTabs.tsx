import { cn } from "@/lib/utils";
import { LucideIcon } from "lucide-react";
import { KeyboardEvent, useEffect, useRef } from "react";

export interface SiteTab {
  id: string;
  label: string;
  icon?: LucideIcon;
}

// A row of choices with a thumb that springs to the chosen one. Scrolls
// sideways on phones. The panel it controls needs id={`${name}-panel`}.
export default function SiteTabs({
  name,
  label,
  tabs,
  value,
  onChange,
  className,
}: {
  name: string;
  // For screen readers, what is chosen here.
  label: string;
  tabs: SiteTab[];
  value: string;
  onChange: (id: string) => void;
  className?: string;
}) {
  const list = useRef<HTMLDivElement>(null);
  const thumb = useRef<HTMLSpanElement>(null);

  useEffect(() => {
    const el = list.current;
    if (!el) return;
    const place = () => {
      const tab = el.querySelector<HTMLElement>("[aria-selected=true]");
      if (!tab || !thumb.current) return;
      thumb.current.style.width = `${tab.offsetWidth}px`;
      thumb.current.style.transform = `translateX(${tab.offsetLeft}px)`;
      // Not scrollIntoView, which would move the page too.
      el.scrollTo({
        left: tab.offsetLeft - (el.clientWidth - tab.offsetWidth) / 2,
        behavior: "smooth",
      });
    };
    place();
    const resize = new ResizeObserver(place);
    resize.observe(el);
    return () => resize.disconnect();
  }, [value, tabs]);

  const onKeyDown = (e: KeyboardEvent) => {
    const step = { ArrowRight: 1, ArrowLeft: -1 }[e.key];
    if (!step) return;
    e.preventDefault();
    const index = tabs.findIndex((t) => t.id === value);
    const next = tabs[(index + step + tabs.length) % tabs.length];
    onChange(next.id);
    document.getElementById(`${name}-${next.id}`)?.focus();
  };

  return (
    <div
      ref={list}
      role="tablist"
      aria-label={label}
      onKeyDown={onKeyDown}
      className={cn(
        "no-scrollbar relative flex w-fit max-w-full overflow-x-auto rounded-2xl border bg-card p-1",
        className
      )}
    >
      <span
        ref={thumb}
        aria-hidden
        className="absolute left-0 top-1 h-[calc(100%-8px)] rounded-xl bg-primary transition-[transform,width] duration-500 [transition-timing-function:var(--spring)]"
      />
      {tabs.map((tab) => (
        <button
          key={tab.id}
          id={`${name}-${tab.id}`}
          type="button"
          role="tab"
          aria-selected={tab.id === value}
          aria-controls={`${name}-panel`}
          tabIndex={tab.id === value ? 0 : -1}
          onClick={() => onChange(tab.id)}
          className={cn(
            "relative flex flex-none items-center gap-2 rounded-xl px-4 py-2 text-sm font-medium outline-none transition-colors focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-ring",
            tab.id === value
              ? "text-primary-foreground"
              : "text-muted-foreground hover:text-foreground"
          )}
        >
          {tab.icon && <tab.icon className="h-4 w-4" />}
          {tab.label}
        </button>
      ))}
    </div>
  );
}
