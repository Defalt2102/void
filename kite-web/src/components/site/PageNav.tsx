import { cn } from "@/lib/utils";
import { useEffect, useRef, useState } from "react";

// The menu of a long page. It marks the section that is being read, and stays
// below the navbar on wide screens. The items are the ids of the sections.
export default function PageNav({
  items,
}: {
  items: { id: string; label: string }[];
}) {
  const [current, setCurrent] = useState<string>();
  const list = useRef<HTMLDivElement>(null);
  const ids = items.map((i) => i.id).join(" ");

  useEffect(() => {
    // A thin line in the upper part of the screen. The section on it is the one
    // being read.
    const observer = new IntersectionObserver(
      (entries) => {
        const entry = entries.find((e) => e.isIntersecting);
        if (entry) setCurrent(entry.target.id);
        // None is, above the first and below the last.
        else
          setCurrent((id) =>
            entries.some((e) => e.target.id === id) ? undefined : id
          );
      },
      { rootMargin: "-30% 0px -69% 0px" }
    );
    for (const id of ids.split(" ")) {
      const section = document.getElementById(id);
      if (section) observer.observe(section);
    }
    return () => observer.disconnect();
  }, [ids]);

  useEffect(() => {
    const el = list.current;
    const link = el?.querySelector<HTMLElement>("[aria-current]");
    if (!el || !link) return;
    el.scrollTo({
      left: link.offsetLeft - (el.clientWidth - link.offsetWidth) / 2,
      behavior: "smooth",
    });
  }, [current]);

  return (
    <nav
      aria-label="On this page"
      className="z-40 px-5 lg:sticky lg:top-[76px] lg:px-3"
    >
      <div
        ref={list}
        className="no-scrollbar relative mx-auto flex w-fit max-w-full overflow-x-auto rounded-2xl border bg-card p-1"
      >
        {items.map((item) => (
          <a
            key={item.id}
            href={`#${item.id}`}
            aria-current={item.id === current ? "true" : undefined}
            className={cn(
              "flex-none rounded-xl px-3.5 py-1.5 text-sm font-medium outline-none transition-colors focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-ring",
              item.id === current
                ? "bg-primary text-primary-foreground"
                : "text-muted-foreground hover:text-foreground"
            )}
          >
            {item.label}
          </a>
        ))}
      </div>
    </nav>
  );
}
