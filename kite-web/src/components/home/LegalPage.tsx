import { Children, isValidElement, ReactNode } from "react";
import { PageHero, siteWidth } from "../site/Section";
import { cn } from "@/lib/utils";
import HomeFooter from "./HomeFooter";
import HomeLayout from "./HomeLayout";

function textOf(node: ReactNode): string {
  if (typeof node === "string" || typeof node === "number") return `${node}`;
  return Array.isArray(node) ? node.map(textOf).join("") : "";
}

// The layout of the terms, the policies, and the legal notice. Headings that
// are direct children and have an id are listed next to the text.
export default function LegalPage({
  title,
  heading,
  updated,
  noindex,
  children,
}: {
  title: string;
  // The title on the page, if it's not the same.
  heading?: string;
  updated?: string;
  noindex?: boolean;
  children: ReactNode;
}) {
  const contents = Children.toArray(children).flatMap((child) =>
    isValidElement<{ id?: string; children?: ReactNode }>(child) &&
    child.type === "h2" &&
    child.props.id
      ? [{ id: child.props.id, text: textOf(child.props.children) }]
      : []
  );
  const links = (
    <ul className="space-y-0.5 text-sm">
      {contents.map(({ id, text }) => (
        <li key={id}>
          <a
            href={`#${id}`}
            className="block rounded-lg px-3 py-1.5 text-muted-foreground outline-none transition-colors hover:bg-accent hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring"
          >
            {text}
          </a>
        </li>
      ))}
    </ul>
  );

  return (
    <HomeLayout title={title} noindex={noindex}>
      <PageHero
        title={heading ?? title}
        intro={updated && `Last updated: ${updated}`}
      />
      <div
        className={cn(
          siteWidth,
          "pb-20",
          contents.length > 0 &&
            "grid items-start gap-6 lg:grid-cols-[17rem_minmax(0,1fr)]"
        )}
      >
        {contents.length > 0 && (
          <>
            <nav
              aria-label="On this page"
              className="no-scrollbar sticky top-24 hidden max-h-[calc(100dvh-7rem)] overflow-y-auto lg:block"
            >
              {links}
            </nav>
            <details className="site-card group lg:hidden">
              <summary className="cursor-pointer px-5 py-4 font-semibold">
                On this page
              </summary>
              <div className="px-2 pb-3">{links}</div>
            </details>
          </>
        )}
        <main className="site-card min-w-0 p-6 md:p-10">
          <div className="prose max-w-3xl break-words text-foreground dark:prose-invert prose-headings:scroll-mt-24 prose-headings:font-semibold prose-a:text-primary [&>:first-child]:mt-0 [&>:last-child]:mb-0">
            {children}
          </div>
        </main>
      </div>
      <HomeFooter />
    </HomeLayout>
  );
}
