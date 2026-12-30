import { useStatsQuery } from "@/lib/api/queries";
import { useResponseData } from "@/lib/hooks/api";
import { Stats } from "@/lib/apiData";
import Reveal from "../site/Reveal";
import { Section } from "../site/Section";

// Rounds down, so the numbers never claim more than is true.
function formatCount(value: number) {
  if (value >= 1_000_000) {
    return `${Math.floor(value / 100_000) / 10} million`;
  }
  return `${(Math.floor(value / 1000) * 1000).toLocaleString("en-US")}+`;
}

// The stats come with the page on nuggetguild.com. The export for self-hosting, or a
// page built without the API, loads them in the browser.
export default function HomeStatsSection({ initial }: { initial: Stats }) {
  const query = useStatsQuery(!initial);
  const stats = useResponseData(query) ?? initial;

  // Nothing to show if the API can't be reached.
  if (!stats && (query.isError || query.isSuccess)) return null;

  const items = stats && [
    { value: stats.users, label: "bot builders" },
    {
      value: stats.commands + stats.event_listeners,
      label: "commands and events",
    },
    {
      value: stats.executions_last_month,
      label: "flow runs last month",
    },
  ];

  return (
    <Section className="py-6 sm:py-8">
      <Reveal className="site-card grid grid-cols-1 divide-y sm:grid-cols-3 sm:divide-x sm:divide-y-0">
        {(items ?? Array(3).fill(undefined)).map((item, i) => (
          <div key={i} className="px-5 py-6 text-center sm:py-8">
            {item ? (
              <>
                {/* deploy/indexnow.mjs doesn't count new numbers as a change */}
                <div
                  className="site-title text-3xl md:text-4xl"
                  data-indexnow-ignore
                >
                  {formatCount(item.value)}
                </div>
                <div className="mt-2 text-sm text-muted-foreground md:text-base">
                  {item.label}
                </div>
              </>
            ) : (
              // Keeps the height while loading, so the page doesn't jump.
              <div className="h-[3.75rem] md:h-[4.5rem]" />
            )}
          </div>
        ))}
      </Reveal>
    </Section>
  );
}
