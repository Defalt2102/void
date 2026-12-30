import Reveal from "@/components/site/Reveal";
import { useOnScreen } from "@/components/site/motion";
import SiteBlock from "@/components/site/SiteBlock";
import { cn } from "@/lib/utils";
import { ListOrderedIcon } from "lucide-react";
import { ReactNode, useEffect, useRef, useState } from "react";
import { StepNumber } from "./Steps";

// Text of a guide. Links and code get the colors of the site.
export const guideProse =
  "prose max-w-none text-foreground dark:prose-invert prose-a:text-primary prose-a:underline-offset-4 prose-code:rounded-md prose-code:bg-muted prose-code:px-1.5 prose-code:py-0.5 prose-code:font-medium prose-code:text-foreground prose-code:before:content-none prose-code:after:content-none prose-pre:rounded-xl prose-pre:border prose-pre:bg-card [&_pre_code]:bg-transparent [&_pre_code]:p-0";

// A numbered step of a guide, with its text next to a visual. The steps are
// connected by a line that fills when the next one is reached, so the last one
// needs `last`.
export default function GuideStep({
  number,
  title,
  visual,
  last,
  children,
}: {
  number: number;
  title: string;
  visual: ReactNode;
  last?: boolean;
  children: ReactNode;
}) {
  const end = useRef<HTMLDivElement>(null);
  const endOnScreen = useOnScreen(end);
  const [read, setRead] = useState(false);
  useEffect(() => {
    if (endOnScreen) setRead(true);
  }, [endOnScreen]);

  return (
    <section
      id={`step-${number}`}
      className={cn(
        "relative scroll-mt-24 sm:pl-16",
        last ? "pb-6" : "pb-14 md:pb-20"
      )}
    >
      {!last && (
        <div
          aria-hidden
          data-on={read ? "" : undefined}
          className="flow-line !absolute bottom-2 left-[19px] top-12 hidden after:!duration-1000 sm:block"
        />
      )}
      <div className="flex items-start gap-4">
        <StepNumber number={number} className="sm:absolute sm:left-0" />
        <h2 className="site-title pt-1 text-2xl md:text-3xl">{title}</h2>
      </div>
      <div className="mt-5 grid grid-cols-1 gap-8 lg:grid-cols-2 lg:gap-12">
        <div className={guideProse}>{children}</div>
        <Reveal className="min-w-0 self-start lg:sticky lg:top-24">
          {visual}
        </Reveal>
      </div>
      <div ref={end} className="absolute bottom-0 h-px w-px" />
    </section>
  );
}

// The table of contents at the top of a guide, linking to its steps.
export function GuideContents({ steps }: { steps: string[] }) {
  return (
    <SiteBlock title="In this guide" icon={ListOrderedIcon} bodyClassName="p-2">
      <nav aria-label="In this guide">
        <ol>
          {steps.map((title, i) => (
            <li key={title}>
              <a
                href={`#step-${i + 1}`}
                className="flex items-center gap-4 rounded-xl px-3 py-3 font-medium outline-none transition-colors hover:bg-accent focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-ring"
              >
                <span className="grid h-8 w-8 flex-none place-items-center rounded-lg bg-primary/15 text-sm font-semibold text-primary">
                  {i + 1}
                </span>
                {title}
              </a>
            </li>
          ))}
        </ol>
      </nav>
    </SiteBlock>
  );
}
