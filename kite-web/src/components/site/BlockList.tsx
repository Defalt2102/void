import { Input } from "@/components/ui/input";
import { SearchIcon } from "lucide-react";
import { useState } from "react";
import Reveal from "./Reveal";

export interface Block {
  title: string;
  description: string;
  href: string;
  // The cheapest plan that has the block, or null for every plan.
  plan: string | null;
}

export interface BlockCategory {
  title: string;
  blocks: Block[];
}

// Every block in the groups of the editor. A search shows the matching ones
// with what they do.
export default function BlockList({
  categories,
}: {
  categories: BlockCategory[];
}) {
  const [search, setSearch] = useState("");
  const words = search.toLowerCase().split(/\s+/).filter(Boolean);
  const found = categories
    .flatMap((c) => c.blocks.map((block) => ({ block, category: c.title })))
    .filter(({ block, category }) => {
      const text =
        `${block.title} ${block.description} ${category}`.toLowerCase();
      return words.every((word) => text.includes(word));
    });

  return (
    <div>
      <div className="relative max-w-md">
        <SearchIcon className="pointer-events-none absolute left-4 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
        <Input
          type="search"
          value={search}
          onChange={(e) => setSearch(e.target.value)}
          placeholder="Search blocks, like role or message"
          aria-label="Search blocks"
          className="h-12 rounded-xl bg-card pl-11"
        />
      </div>
      <p aria-live="polite" className="sr-only">
        {words.length > 0 && `${found.length} blocks found`}
      </p>

      {words.length > 0 ? (
        // Tall enough that the page doesn't jump up while typing.
        <div className="mt-6 min-h-[60vh]">
          {found.length === 0 && (
            <p className="text-muted-foreground">
              No block is called that. Send API Request and Discord API Request
              can do what has no block yet.
            </p>
          )}
          <ul className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
            {found.map(({ block, category }) => (
              <li key={block.href}>
                <a
                  href={block.href}
                  className="site-card site-card-link block h-full p-4 outline-none focus-visible:ring-2 focus-visible:ring-ring"
                >
                  <span className="flex items-baseline justify-between gap-3">
                    <span className="font-semibold">{block.title}</span>
                    <span className="flex-none text-xs text-muted-foreground">
                      {block.plan ?? category}
                    </span>
                  </span>
                  <span className="mt-1 block text-sm text-muted-foreground">
                    {block.description}
                  </span>
                </a>
              </li>
            ))}
          </ul>
        </div>
      ) : (
        <Reveal className="mt-6 columns-1 gap-4 md:columns-2 lg:columns-3">
          {categories.map((category) => (
            <div
              key={category.title}
              className="site-card mb-4 break-inside-avoid p-5"
            >
              <h3 className="flex items-baseline justify-between gap-3 font-semibold">
                {category.title}
                <span className="text-sm font-normal text-muted-foreground">
                  {category.blocks.length}
                </span>
              </h3>
              <ul className="mt-3 flex flex-wrap gap-2">
                {category.blocks.map((block) => (
                  <li key={block.title}>
                    <a
                      href={block.href}
                      title={block.description}
                      className="inline-flex items-center gap-1.5 rounded-lg border bg-background px-2.5 py-1 text-sm outline-none transition-colors hover:border-primary hover:text-primary focus-visible:ring-2 focus-visible:ring-ring"
                    >
                      {block.title}
                      {/* The tooltip is only for the mouse. This way screen
                          readers and crawlers get the description too. */}
                      <span className="sr-only">: {block.description}</span>
                      {block.plan && (
                        <span className="text-xs font-medium text-primary">
                          {block.plan}
                        </span>
                      )}
                    </a>
                  </li>
                ))}
              </ul>
            </div>
          ))}
        </Reveal>
      )}
    </div>
  );
}
