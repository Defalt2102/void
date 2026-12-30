import HomeCTASection from "@/components/home/HomeCTASection";
import HomeFooter from "@/components/home/HomeFooter";
import HomeLayout from "@/components/home/HomeLayout";
import { PageHero, Section } from "@/components/site/Section";
import { changelog, ChangelogEntry } from "@/lib/changelog";
import { ArrowRightIcon, ChevronDownIcon } from "lucide-react";
import Link from "next/link";
import { ReactNode } from "react";

function formatDate(date: string, options: Intl.DateTimeFormatOptions) {
  return new Date(`${date}T00:00:00Z`).toLocaleDateString("en-US", {
    timeZone: "UTC",
    ...options,
  });
}

// Groups items next to each other with the same key, keeping their order.
function groupBy<T>(items: T[], key: (item: T) => string) {
  const groups: { key: string; items: T[] }[] = [];
  for (const item of items) {
    const k = key(item);
    const last = groups[groups.length - 1];
    if (last?.key === k) {
      last.items.push(item);
    } else {
      groups.push({ key: k, items: [item] });
    }
  }
  return groups;
}

// The newest months are open, older ones show how many changes they had
// until they're opened.
const openMonths = 2;

function EntryTitle({ entry }: { entry: ChangelogEntry }) {
  if (!entry.href) return <>{entry.title}</>;
  return (
    <Link href={entry.href} className="hover:text-primary transition-colors">
      {entry.title}
      <ArrowRightIcon className="inline w-4 h-4 ml-1 -mt-0.5" />
    </Link>
  );
}

// One row per day, with the changes that have a description first and the
// small ones in a list below them.
function MonthEntries({ entries }: { entries: ChangelogEntry[] }) {
  return (
    <ol>
      {groupBy(entries, (e) => e.date).map(({ key: date, items }) => {
        const small = items.filter((e) => !e.description);
        return (
          <li
            key={date}
            className="border-t py-5 first:border-t-0 grid grid-cols-1 sm:grid-cols-[7rem_1fr] gap-x-6 gap-y-2"
          >
            <time
              dateTime={date}
              className="text-sm text-muted-foreground pt-1"
            >
              {formatDate(date, { month: "short", day: "numeric" })}
            </time>
            <div className="space-y-4">
              {items
                .filter((e) => e.description)
                .map((entry) => (
                  <div key={entry.title}>
                    <h3 className="font-semibold text-lg">
                      <EntryTitle entry={entry} />
                    </h3>
                    <p className="text-muted-foreground mt-1">
                      {entry.description}
                    </p>
                  </div>
                ))}
              {small.length > 0 && (
                <ul className="list-disc pl-5 space-y-1 marker:text-muted-foreground">
                  {small.map((entry) => (
                    <li key={entry.title}>
                      <EntryTitle entry={entry} />
                    </li>
                  ))}
                </ul>
              )}
            </div>
          </li>
        );
      })}
    </ol>
  );
}

// The month stays next to its changes while they scroll by.
function MonthRow({ title, children }: { title: string; children: ReactNode }) {
  return (
    <div className="grid gap-x-8 gap-y-5 lg:grid-cols-[14rem_minmax(0,1fr)]">
      <h2 className="site-title self-start text-2xl md:text-3xl lg:sticky lg:top-24">
        {title}
      </h2>
      {children}
    </div>
  );
}

export default function ChangelogPage() {
  const months = groupBy(changelog, (e) =>
    formatDate(e.date, { month: "long", year: "numeric" })
  );

  return (
    <HomeLayout
      title="Changelog: what's new in Voidlink"
      description={`New blocks, templates, and plan changes in Voidlink, the free Discord bot maker. Last update on ${formatDate(
        changelog[0].date,
        { month: "long", day: "numeric", year: "numeric" }
      )}.`}
    >
      <PageHero
        title={<>What&apos;s new in Voidlink</>}
        intro="New blocks, templates, and improvements, newest first. Voidlink opened to everyone in September 2024."
      />

      <Section className="space-y-12 pt-0 sm:pt-0">
        {months.slice(0, openMonths).map(({ key: month, items }) => (
          <MonthRow key={month} title={month}>
            <div className="site-card px-5 sm:px-7">
              <MonthEntries entries={items} />
            </div>
          </MonthRow>
        ))}

        {months.length > openMonths && (
          <MonthRow title="Earlier">
            <div className="space-y-3">
              {months.slice(openMonths).map(({ key: month, items }) => (
                <details key={month} className="site-card group">
                  <summary className="flex cursor-pointer list-none items-center gap-3 rounded-[18px] px-5 py-4 outline-none focus-visible:ring-2 focus-visible:ring-ring sm:px-7 [&::-webkit-details-marker]:hidden">
                    <h3 className="text-lg font-semibold">{month}</h3>
                    <span className="text-sm text-muted-foreground">
                      {items.length} {items.length === 1 ? "change" : "changes"}
                    </span>
                    <ChevronDownIcon className="ml-auto h-5 w-5 text-muted-foreground transition-transform duration-500 [transition-timing-function:var(--spring)] group-open:rotate-180" />
                  </summary>
                  <div className="border-t px-5 sm:px-7">
                    <MonthEntries entries={items} />
                  </div>
                </details>
              ))}
            </div>
          </MonthRow>
        )}
      </Section>

      <HomeCTASection light />
      <HomeFooter />
    </HomeLayout>
  );
}
