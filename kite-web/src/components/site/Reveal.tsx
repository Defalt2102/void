import { ReactNode, useEffect, useRef } from "react";
import { observe, prefersReducedMotion } from "./motion";

// Lets its content rise into place when it's scrolled to. Without JavaScript,
// for crawlers, and for what's on the screen at first, it's just there.
export default function Reveal({
  children,
  className,
  stagger,
  as: Tag = "div",
}: {
  children: ReactNode;
  className?: string;
  // The children appear one after another, like the cards of a grid.
  stagger?: boolean;
  as?: "div" | "ul" | "ol" | "section";
}) {
  const ref = useRef<HTMLElement>(null);

  useEffect(() => {
    const el = ref.current;
    if (!el || prefersReducedMotion()) return;

    let timer: ReturnType<typeof setTimeout> | undefined;
    const stop = observe(el, (entry) => {
      if (el.dataset.reveal === "wait") {
        if (!entry.isIntersecting) return;
        el.dataset.reveal = "in";
        stop();
        // Gives the children their own transitions back.
        timer = setTimeout(() => delete el.dataset.reveal, 1500);
      } else if (entry.boundingClientRect.top >= window.innerHeight) {
        el.dataset.reveal = "wait";
      } else {
        stop();
      }
    });
    return () => {
      stop();
      clearTimeout(timer);
      delete el.dataset.reveal;
    };
  }, []);

  return (
    <Tag
      ref={ref as never}
      className={className}
      data-stagger={stagger ? "" : undefined}
    >
      {children}
    </Tag>
  );
}
