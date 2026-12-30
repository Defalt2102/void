import { ReactNode, useEffect, useRef, useState } from "react";
import HomeNavbar from "./HomeNavbar";
import HomeSaleBanner from "./HomeSaleBanner";
import BaseLayout from "../common/BaseLayout";
import { siteClasses } from "../site/fonts";
import { useOnScreen, usePointerGlow } from "../site/motion";
import { cn } from "@/lib/utils";

// Every page brings its own layout, so this remembers whether it's the first
// page of the visit.
let visited = false;

export default function HomeLayout({
  children,
  ...props
}: {
  children: ReactNode;
  title?: string;
  description?: string;
  noindex?: boolean;
  jsonLd?: object[];
  image?: string;
  embedButtons?: { label: string; path: string }[];
}) {
  const canvasRef = useRef<HTMLDivElement>(null);
  const lensRef = useRef<HTMLDivElement>(null);
  const skyRef = useRef<HTMLDivElement>(null);
  const skyOnScreen = useOnScreen(skyRef);
  const [enter] = useState(visited);
  usePointerGlow(canvasRef, lensRef);

  useEffect(() => {
    visited = true;
    // Dialogs and menus are drawn in the body, outside of the page.
    document.body.classList.add(...siteClasses);
    return () => document.body.classList.remove(...siteClasses);
  }, []);

  return (
    <BaseLayout {...props}>
      {/* overflow-x-clip instead of overflow-hidden, so the sticky navbar works */}
      <div
        ref={canvasRef}
        className={cn(
          siteClasses,
          "site-canvas relative isolate flex min-h-[100dvh] flex-col overflow-x-clip text-foreground"
        )}
      >
        <div
          ref={skyRef}
          aria-hidden
          className="site-sky -z-10"
          data-rest={skyOnScreen ? undefined : ""}
        >
          <i />
          <i />
          <i />
        </div>
        <div className="absolute inset-0 -z-10 overflow-hidden" aria-hidden>
          <div ref={lensRef} className="site-lens" />
        </div>
        <HomeSaleBanner />
        <HomeNavbar />
        <div className={cn("flex-auto", enter && "site-enter")}>{children}</div>
      </div>
    </BaseLayout>
  );
}
