import { Button } from "@/components/ui/button";
import { ArrowLeftIcon } from "lucide-react";
import Link from "next/link";
import { ReactNode } from "react";

// The buttons at the top of a page: starting, and one other way to go on.
export default function HeroActions({
  secondary,
}: {
  secondary?: { label: string; href: string };
}) {
  return (
    <>
      <Button size="lg" asChild>
        <Link href="/apps">Start building</Link>
      </Button>
      {secondary && (
        <Button size="lg" variant="outline" asChild>
          <a href={secondary.href}>{secondary.label}</a>
        </Button>
      )}
    </>
  );
}

// The way back to the list a page is from, above its title.
export function BackLink({
  href,
  children,
}: {
  href: string;
  children: ReactNode;
}) {
  return (
    <Link
      href={href}
      className="group inline-flex items-center gap-1.5 rounded-md text-sm font-medium text-muted-foreground outline-none transition-colors hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring"
    >
      <ArrowLeftIcon className="h-4 w-4 transition-transform group-hover:-translate-x-1" />
      {children}
    </Link>
  );
}

// Small labels in a row, like the clients that work with Voidlink.
export function Tags({ label, tags }: { label?: string; tags: string[] }) {
  return (
    <div className="mt-8 flex flex-wrap items-center gap-2 text-sm text-muted-foreground">
      {label && <span>{label}</span>}
      {tags.map((tag) => (
        <span
          key={tag}
          className="rounded-lg border bg-card px-2.5 py-1 font-medium text-foreground"
        >
          {tag}
        </span>
      ))}
    </div>
  );
}
