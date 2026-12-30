import Reveal from "@/components/site/Reveal";
import { cn } from "@/lib/utils";
import { ReactNode } from "react";

export interface Step {
  title: string;
  description: ReactNode;
}

export function StepNumber({
  number,
  className,
}: {
  number: number;
  className?: string;
}) {
  return (
    <span
      className={cn(
        "grid h-10 w-10 flex-none place-items-center rounded-xl bg-primary font-semibold text-primary-foreground",
        className
      )}
    >
      {number}
    </span>
  );
}

// Steps to follow, as cards next to each other from md up.
export function StepCards({ steps }: { steps: Step[] }) {
  return (
    <Reveal as="ol" stagger className="grid grid-cols-1 gap-4 md:grid-cols-3">
      {steps.map((step, i) => (
        <li key={step.title} className="site-card p-6">
          <StepNumber number={i + 1} />
          <h3 className="mt-5 text-lg font-semibold">{step.title}</h3>
          <p className="mt-2 text-muted-foreground">{step.description}</p>
        </li>
      ))}
    </Reveal>
  );
}

// Steps to follow, below each other, for next to a mockup.
export function StepList({ steps }: { steps: Step[] }) {
  return (
    <ol>
      {steps.map((step, i) => (
        <li key={step.title} className="relative flex gap-5 pb-8 last:pb-0">
          {i < steps.length - 1 && (
            <span
              aria-hidden
              className="absolute bottom-1 left-[19px] top-11 w-0.5 rounded-full bg-border"
            />
          )}
          <StepNumber number={i + 1} />
          <div className="pt-1.5">
            <h3 className="text-lg font-semibold">{step.title}</h3>
            <p className="mt-1 text-muted-foreground">{step.description}</p>
          </div>
        </li>
      ))}
    </ol>
  );
}
