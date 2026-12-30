import {
  Command,
  CommandEmpty,
  CommandGroup,
  CommandInput,
  CommandItem,
  CommandList,
} from "@/components/ui/command";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogTitle,
} from "@/components/ui/dialog";
import {
  footerGroups,
  isExternal,
  legalLinks,
} from "@/components/home/navLinks";
import { externalTools, kiteTools } from "@/tools/registry";
import { ArrowRightIcon, ArrowUpRightIcon } from "lucide-react";
import { useRouter } from "next/router";
import { voidsyncUrl } from "./VoidSyncLink";

const groups = [
  ...footerGroups.slice(0, 3),
  {
    title: "Tools",
    links: [...kiteTools, ...externalTools].map((t) => ({
      title: t.title,
      href: t.href,
      keywords: t.description,
    })),
  },
  ...footerGroups.slice(3),
  {
    title: "More",
    links: [
      { title: "Your bots", href: "/apps", keywords: "dashboard app log in" },
      ...(voidsyncUrl
        ? [{ title: "VoidSync", href: voidsyncUrl, keywords: "canvas" }]
        : []),
      ...legalLinks,
    ],
  },
];

// Every word has to be in there somewhere. The fuzzy matching of cmdk finds
// "ban" in nearly everything. What has them in its title comes first.
function match(value: string, search: string, keywords: string[] = []) {
  const words = search.toLowerCase().split(/\s+/).filter(Boolean);
  const title = value.toLowerCase();
  if (words.every((w) => title.includes(w))) return 1;
  const all = `${title} ${keywords.join(" ").toLowerCase()}`;
  return words.every((w) => all.includes(w)) ? 0.5 : 0;
}

// Finds every page of the site. Loaded when it's opened the first time.
export default function SiteSearch({
  open,
  onOpenChange,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
}) {
  const router = useRouter();

  const go = (href: string) => {
    onOpenChange(false);
    if (/^https?:/.test(href)) window.open(href, "_blank", "noopener");
    else if (isExternal(href)) window.location.href = href;
    else router.push(href);
  };

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="top-[12vh] max-w-xl translate-y-0 gap-0 overflow-hidden p-0">
        <DialogTitle className="sr-only">Search</DialogTitle>
        <DialogDescription className="sr-only">
          Find a page, guide, or tool
        </DialogDescription>
        <Command className="bg-card" filter={match}>
          <CommandInput
            placeholder="Find a page, guide, or tool"
            className="h-14 text-base"
          />
          <CommandList className="max-h-[min(60vh,440px)] p-2">
            <CommandEmpty>
              Nothing found. Try another word, or ask in the Discord server.
            </CommandEmpty>
            {groups.map((group) => (
              <CommandGroup key={group.title} heading={group.title}>
                {group.links.map((link) => (
                  <CommandItem
                    key={link.href}
                    value={`${group.title} ${link.title} ${link.href}`}
                    keywords={
                      "keywords" in link && link.keywords
                        ? link.keywords.split(" ")
                        : undefined
                    }
                    onSelect={() => go(link.href)}
                    className="group/item cursor-pointer rounded-lg px-3 py-2.5"
                  >
                    <span className="flex-1">{link.title}</span>
                    {isExternal(link.href) ? (
                      <ArrowUpRightIcon className="h-4 w-4 text-muted-foreground" />
                    ) : (
                      <ArrowRightIcon className="h-4 w-4 text-primary opacity-0 group-data-[selected=true]/item:opacity-100" />
                    )}
                  </CommandItem>
                ))}
              </CommandGroup>
            ))}
          </CommandList>
        </Command>
      </DialogContent>
    </Dialog>
  );
}
