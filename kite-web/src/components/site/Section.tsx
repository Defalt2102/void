import { cn } from "@/lib/utils";
import { ArrowRightIcon, ArrowUpRightIcon } from "lucide-react";
import Link from "next/link";
import { ReactNode } from "react";
import Reveal from "./Reveal";

// The width and side padding of everything on the site, the navbar included.
export const siteWidth = "mx-auto w-full max-w-6xl px-5 sm:px-8";

export function Section({
  id,
  className,
  children,
}: {
  id?: string;
  className?: string;
  children: ReactNode;
}) {
  return (
    <section
      id={id}
      className={cn(siteWidth, "scroll-mt-20 py-14 sm:py-20", className)}
    >
      {children}
    </section>
  );
}

export function SectionHeading({
  title,
  children,
  center,
  action,
}: {
  title: ReactNode;
  // One or two sentences below the title.
  children?: ReactNode;
  center?: boolean;
  // A link or button, on the right from md up.
  action?: ReactNode;
}) {
  return (
    <Reveal
      className={cn(
        "mb-8 md:mb-12",
        center
          ? "text-center"
          : action && "md:flex md:items-end md:justify-between md:gap-8"
      )}
    >
      <div>
        <h2 className="site-title text-3xl md:text-[2.6rem]">{title}</h2>
        {children && (
          <p
            className={cn(
              "mt-4 max-w-2xl text-lg text-muted-foreground text-pretty",
              center && "mx-auto"
            )}
          >
            {children}
          </p>
        )}
      </div>
      {action && <div className="mt-5 flex-none md:mt-0">{action}</div>}
    </Reveal>
  );
}

// The top of every page but the homepage.
export function PageHero({
  title,
  intro,
  above,
  actions,
  center,
  aside,
}: {
  title: ReactNode;
  intro?: ReactNode;
  // Small things above the title, like breadcrumbs.
  above?: ReactNode;
  actions?: ReactNode;
  center?: boolean;
  // Shown next to the title from lg up, like a FlowDemo.
  aside?: ReactNode;
}) {
  return (
    <header
      className={cn(
        siteWidth,
        "py-12 md:py-20",
        aside && "grid grid-cols-1 items-center gap-12 lg:grid-cols-2"
      )}
    >
      <div className={cn("min-w-0", center && "text-center")}>
        {above && <div className="mb-5">{above}</div>}
        <h1 className="site-title text-4xl md:text-[3.4rem]">{title}</h1>
        {intro && (
          <p
            className={cn(
              "mt-5 max-w-2xl text-lg text-muted-foreground text-pretty md:text-xl",
              center && "mx-auto"
            )}
          >
            {intro}
          </p>
        )}
        {actions && (
          <div
            className={cn(
              "mt-8 flex flex-col gap-3 sm:flex-row sm:flex-wrap",
              center && "sm:justify-center"
            )}
          >
            {actions}
          </div>
        )}
      </div>
      {aside && <div className="min-w-0">{aside}</div>}
    </header>
  );
}

// A link in a sentence of its own. Other sites open in a new tab.
export function ArrowLink({
  href,
  className,
  children,
}: {
  href: string;
  className?: string;
  children: ReactNode;
}) {
  const external = /^https?:/.test(href);
  const Icon = external ? ArrowUpRightIcon : ArrowRightIcon;
  return (
    <Link
      href={href}
      target={external ? "_blank" : undefined}
      rel={external ? "noopener" : undefined}
      className={cn(
        "group/arrow inline-flex items-center gap-1.5 rounded-md font-medium text-primary outline-none focus-visible:ring-2 focus-visible:ring-ring",
        className
      )}
    >
      {children}
      <Icon className="h-4 w-4 transition-transform group-hover/arrow:translate-x-1" />
    </Link>
  );
}
