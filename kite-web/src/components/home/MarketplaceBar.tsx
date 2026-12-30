import { Input } from "@/components/ui/input";
import {
  categoryPath,
  TemplateCategory,
  templateCategories,
} from "@/lib/flow/templates";
import { cn } from "@/lib/utils";
import { SearchIcon, StoreIcon } from "lucide-react";
import Link from "next/link";
import { useRouter } from "next/router";
import { useEffect, useRef, useState } from "react";
import { siteWidth } from "../site/Section";

// MarketplaceBar is on every page of the public marketplace, so they feel
// like one place: a link to it, its categories and a search that opens it.
// The marketplace itself has its own search.
export default function MarketplaceBar({
  category,
  search = true,
}: {
  // The one to highlight, like the category of a template, or null for All.
  category?: TemplateCategory | null;
  search?: boolean;
}) {
  const router = useRouter();
  const [query, setQuery] = useState("");
  const [searching, setSearching] = useState(false);

  // On phones the highlighted category can be outside of the row.
  const navRef = useRef<HTMLElement>(null);
  useEffect(() => {
    const nav = navRef.current;
    const active = nav?.querySelector<HTMLElement>("[aria-current]");
    if (!nav || !active) return;
    nav.scrollLeft =
      active.offsetLeft - (nav.clientWidth - active.offsetWidth) / 2;
  }, [category]);

  const links = [
    { value: null, label: "All", href: "/marketplace" },
    ...templateCategories.map((c) => ({
      value: c.value,
      label: c.label,
      href: categoryPath(c.value),
    })),
  ];

  return (
    <div className={cn(siteWidth, "pt-5")}>
      <div className="flex h-12 items-center gap-3 rounded-2xl border bg-card pl-4 pr-1.5">
        <Link
          href="/marketplace"
          aria-label="Marketplace"
          className="flex flex-none items-center gap-2 rounded-md text-sm font-semibold outline-none focus-visible:ring-2 focus-visible:ring-ring"
        >
          <StoreIcon className="h-4 w-4 text-primary" />
          <span className="hidden sm:inline">Marketplace</span>
        </Link>
        <div className="h-5 w-px bg-border flex-none" />
        <nav
          ref={navRef}
          aria-label="Template categories"
          className="no-scrollbar relative flex min-w-0 flex-1 gap-1 overflow-x-auto"
        >
          {links.map((link) => (
            <Link
              key={link.label}
              href={link.href}
              aria-current={category === link.value ? "page" : undefined}
              className={cn(
                "flex-none rounded-[10px] px-3 py-1.5 text-sm outline-none transition-colors focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-ring",
                category === link.value
                  ? "bg-primary font-medium text-primary-foreground"
                  : "text-muted-foreground hover:bg-accent hover:text-foreground"
              )}
            >
              {link.label}
            </Link>
          ))}
        </nav>
        {/* Only a button until it's used, so the categories fit next to it. */}
        {search && !searching && (
          <button
            onClick={() => setSearching(true)}
            className="ui-btn hidden md:flex flex-none h-9 w-9 items-center justify-center rounded-[10px] text-muted-foreground hover:text-foreground hover:bg-muted transition-colors"
            aria-label="Search templates"
          >
            <SearchIcon className="h-4 w-4" />
          </button>
        )}
        {search && searching && (
          <form
            className="relative hidden md:block w-56 flex-none"
            onSubmit={(e) => {
              e.preventDefault();
              router.push({
                pathname: "/marketplace",
                query: query.trim() ? { q: query.trim() } : {},
              });
            }}
          >
            <SearchIcon className="absolute left-2.5 top-1/2 -translate-y-1/2 h-4 w-4 text-muted-foreground" />
            <Input
              value={query}
              onChange={(e) => setQuery(e.target.value)}
              onBlur={() => !query.trim() && setSearching(false)}
              placeholder="Search templates"
              className="h-9 rounded-[10px] bg-background pl-8 text-sm"
              autoFocus
            />
          </form>
        )}
      </div>
    </div>
  );
}
