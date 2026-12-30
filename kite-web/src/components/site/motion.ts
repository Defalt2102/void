import { RefObject, useEffect, useState } from "react";

type Callback = (entry: IntersectionObserverEntry) => void;

// One observer for the whole page, so many small effects stay cheap.
let observer: IntersectionObserver | undefined;
const callbacks = new WeakMap<Element, Callback>();

// Calls back once right away with the first measurement, and then whenever the
// element enters or leaves the screen. Never forces a layout.
export function observe(el: Element, callback: Callback) {
  observer ??= new IntersectionObserver(
    (entries) => entries.forEach((e) => callbacks.get(e.target)?.(e)),
    { rootMargin: "0px 0px -8% 0px" }
  );
  callbacks.set(el, callback);
  observer.observe(el);
  return () => {
    callbacks.delete(el);
    observer?.unobserve(el);
  };
}

export function prefersReducedMotion() {
  return window.matchMedia("(prefers-reduced-motion: reduce)").matches;
}

// Whether the element is on the screen. Use it to stop what never ends, like
// timers and looping animations, while nobody sees it.
export function useOnScreen(ref: RefObject<Element | null>) {
  const [onScreen, setOnScreen] = useState(false);
  useEffect(() => {
    if (!ref.current) return;
    return observe(ref.current, (e) => setOnScreen(e.isIntersecting));
  }, [ref]);
  return onScreen;
}

// Moves the light of the .site-card under the pointer, and the lit dots of the
// canvas. HomeLayout runs it once for the page, so cards need nothing but the
// class.
export function usePointerGlow(
  canvasRef: RefObject<HTMLElement | null>,
  lensRef: RefObject<HTMLElement | null>
) {
  useEffect(() => {
    if (!window.matchMedia("(hover: hover)").matches) return;

    let frame = 0;
    let last: PointerEvent;
    const paint = () => {
      frame = 0;
      // Both are measured before anything is written.
      const card =
        last.target instanceof Element &&
        last.target.closest<HTMLElement>(".site-card");
      const cardRect = card && card.getBoundingClientRect();
      const canvasRect = canvasRef.current?.getBoundingClientRect();

      if (card && cardRect) {
        card.style.setProperty("--mx", `${last.clientX - cardRect.left}px`);
        card.style.setProperty("--my", `${last.clientY - cardRect.top}px`);
      }
      const lens = lensRef.current;
      if (lens && canvasRect) {
        const x = Math.round(last.clientX - canvasRect.left);
        const y = Math.round(last.clientY - canvasRect.top);
        lens.style.transform = `translate(${x}px, ${y}px)`;
        // Keeps its dots on those of the canvas.
        lens.style.backgroundPosition = `${-((x - 170) % 28)}px ${-(
          (y - 170) %
          28
        )}px`;
        lens.toggleAttribute("data-on", !card);
      }
    };
    const onMove = (e: PointerEvent) => {
      last = e;
      frame ||= requestAnimationFrame(paint);
    };

    document.addEventListener("pointermove", onMove, { passive: true });
    return () => {
      document.removeEventListener("pointermove", onMove);
      cancelAnimationFrame(frame);
    };
  }, [canvasRef, lensRef]);
}
