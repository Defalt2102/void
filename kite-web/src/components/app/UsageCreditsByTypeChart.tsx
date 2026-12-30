import { useUsageCreditsByTypeQuery } from "@/lib/api/queries";
import { useAppId } from "@/lib/hooks/params";
import { formatNumber } from "@/lib/utils";
import { OverviewBar, OverviewBlock } from "./AppOverviewBlock";

// The hues are the series of the Voidsuite style, in its order.
const types: Record<string, { label: string; hue: number }> = {
  command_flow_execution: { label: "Commands", hue: 300 },
  event_listener_flow_execution: { label: "Event listeners", hue: 210 },
  message_flow_execution: { label: "Messages", hue: 150 },
  webhook_flow_execution: { label: "Webhooks", hue: 60 },
  schedule_flow_execution: { label: "Scheduled tasks", hue: 12 },
};

const seriesColor = (hue: number) => `oklch(0.62 0.17 ${hue})`;

function formatPercent(share: number) {
  const percent = share * 100;
  return percent > 0 && percent < 1 ? "<1%" : `${Math.round(percent)}%`;
}

export default function UsageCreditsByTypeChart() {
  const { data, isPending } = useUsageCreditsByTypeQuery(useAppId());

  return (
    <OverviewBlock title="Usage by type" busy={isPending}>
      {isPending ? (
        <ul className="grid gap-4">
          {Object.entries(types).map(([type, { label, hue }]) => (
            <OverviewBar key={type} label={label} color={seriesColor(hue)} />
          ))}
        </ul>
      ) : data?.success ? (
        <Types credits={data.data.map((c) => c!)} />
      ) : (
        <p className="text-sm text-muted-foreground">
          Usage by type can&apos;t be loaded right now.
        </p>
      )}
    </OverviewBlock>
  );
}

function Types({
  credits,
}: {
  credits: { type: string; credits_used: number }[];
}) {
  const total = credits.reduce((sum, c) => sum + c.credits_used, 0);

  if (total <= 0) {
    return (
      <p className="text-sm text-muted-foreground">
        Nothing used yet this month.
      </p>
    );
  }

  return (
    <ul className="grid gap-4">
      {[...credits]
        .sort((a, b) => b.credits_used - a.credits_used)
        .map(({ type, credits_used }) => (
          <OverviewBar
            key={type}
            label={types[type]?.label ?? type}
            color={seriesColor(types[type]?.hue ?? 335)}
            share={credits_used / total}
            value={
              <>
                <span className="mr-2 text-muted-foreground">
                  {formatNumber(credits_used)}{" "}
                  <span className="sr-only">credits</span>
                </span>
                {formatPercent(credits_used / total)}
              </>
            }
          />
        ))}
    </ul>
  );
}
