import { cn } from "@/lib/utils";
import { ReactNode, useRef } from "react";
import { siteClasses } from "../site/fonts";
import { usePointerGlow } from "../site/motion";

// AppOverviewFrame gives the app overview the look of the public site: its
// colors, fonts, and dotted canvas. <body> doesn't get the classes, or the
// sidebar would change along with the page, so menus and dialogs opened from
// the page have to bring them.
export default function AppOverviewFrame({
  children,
}: {
  children: ReactNode;
}) {
  const canvasRef = useRef<HTMLDivElement>(null);
  const lensRef = useRef<HTMLDivElement>(null);
  usePointerGlow(canvasRef, lensRef);

  return (
    <div className={cn(siteClasses, "isolate flex-auto text-foreground")}>
      {/* Fixed, because the page is narrower than wide screens. The sidebar
          lies on top. */}
      <div
        ref={canvasRef}
        aria-hidden
        className="site-canvas fixed inset-0 -z-10 overflow-hidden"
      >
        <div ref={lensRef} className="site-lens" />
      </div>
      {children}
    </div>
  );
}
