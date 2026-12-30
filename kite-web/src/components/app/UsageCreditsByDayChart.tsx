import {
  useUsageCreditsByDayQuery,
  useUsageCreditsQuery,
} from "@/lib/api/queries";
import env from "@/lib/env/client";
import { useAppFeature, useMoreCreditsPlan } from "@/lib/hooks/api";
import { useAppId } from "@/lib/hooks/params";
import { forecastUsage } from "@/lib/usageForecast";
import {
  cn,
  formatMonthlyResetDate,
  formatNumber,
  formatUTCDay,
} from "@/lib/utils";
import { ArrowRightIcon, CircleHelpIcon } from "lucide-react";
import Link from "next/link";
import { useMemo } from "react";
import { PlansLink } from "./PlanLimit";
import {
  dayLabel,
  highlights,
  projectDays,
  scaleMax,
} from "./usage-galaxy/geometry";
import UsageGalaxy from "./usage-galaxy/UsageGalaxy";
import styles from "./usage-galaxy/UsageGalaxy.module.css";

export default function UsageCreditsByDayChart() {
  const appId = useAppId();
  const credits = useUsageCreditsQuery(appId);
  const byDay = useUsageCreditsByDayQuery(appId);
  const failed = [credits, byDay].some(
    (query) => query.isError || query.data?.success === false
  );
  const used = credits.data?.success
    ? credits.data.data.credits_used
    : undefined;
  const usedByDay = byDay.data?.success ? byDay.data.data : undefined;

  // 0 is without a limit.
  const limit = useAppFeature((f) => f.usage_credits_per_month || 0);
  const morePlan = useMoreCreditsPlan();

  const { days, forecast } = useMemo(() => {
    if (!usedByDay) return { days: undefined, forecast: null };
    const known = usedByDay.map((day) => day!);
    const forecast =
      used !== undefined && limit !== undefined
        ? forecastUsage(known, used, limit)
        : null;
    return { days: projectDays(known, forecast), forecast };
  }, [usedByDay, used, limit]);

  const ready = !failed && days && used !== undefined && limit !== undefined;
  const { busiest, quietest } = highlights(days ?? []);
  const ranOut = ready && limit > 0 && used >= limit;

  return (
    <section
      id="usage"
      aria-labelledby="usage-title"
      className={cn("site-card overflow-hidden", styles.block)}
    >
      <div className={styles.layout}>
        <div className={cn("min-w-0", styles.numbers)}>
          <h2
            id="usage-title"
            className="flex items-center gap-2 text-[15px] font-semibold"
          >
            Monthly usage
            <Link
              href={`${env.NEXT_PUBLIC_DOCS_LINK}/reference/credit-system`}
              target="_blank"
              aria-label="How credits work"
              className="text-muted-foreground hover:text-foreground"
            >
              <CircleHelpIcon className="size-4" />
            </Link>
          </h2>

          {failed ? (
            <p className="mt-3 text-sm text-muted-foreground" role="status">
              Usage can&apos;t be loaded right now.
            </p>
          ) : !ready ? (
            // About as high as the numbers, so little jumps.
            <div aria-busy className="h-[140px]" />
          ) : (
            <>
              <p className="site-title mt-3 text-5xl">{formatNumber(used)}</p>
              <p className="mt-3 text-sm text-muted-foreground">
                {limit > 0 ? (
                  <>
                    <span className="font-semibold text-foreground">
                      {percent(used / limit)}
                    </span>{" "}
                    of {formatNumber(limit)} credits used.
                  </>
                ) : (
                  "Credits used."
                )}{" "}
                Resets on {formatMonthlyResetDate()}.
              </p>
              {ranOut ? (
                <p className="mt-2 text-sm font-medium text-ember">
                  All credits are used up, so commands and events pause until
                  then.
                </p>
              ) : (
                forecast && (
                  <p
                    className={cn(
                      "mt-2 text-sm",
                      forecast.runsOutAt
                        ? "font-medium text-ember"
                        : "text-muted-foreground"
                    )}
                  >
                    {forecast.runsOutAt
                      ? `At this rate, credits run out around ${formatUTCDay(
                          forecast.runsOutAt
                        )}.`
                      : `At this rate, about ${formatNumber(
                          forecast.projected
                        )} by the end of the month.`}
                  </p>
                )
              )}
              {(ranOut || forecast?.runsOutAt) && morePlan && (
                <PlansLink
                  from="usage_forecast"
                  className="mt-2 inline-flex items-center gap-1 text-sm font-medium text-primary hover:underline"
                >
                  {formatNumber(morePlan.feature_usage_credits_per_month)} with
                  Voidlink {morePlan.title}
                  <ArrowRightIcon className="size-3.5" />
                </PlansLink>
              )}
            </>
          )}
        </div>
        <UsageGalaxy days={failed ? undefined : days} className={styles.dial} />
        {!failed && !ready && <div className="h-[150px]" />}
        {ready && (
          <div className={cn("min-w-0", styles.facts)}>
            {busiest === null ? (
              <p className="max-w-xs text-sm text-muted-foreground">
                No credits used yet this month. Days light up once your bot
                runs.
              </p>
            ) : (
              <>
                <dl className="max-w-sm text-sm">
                  <Fact name="Busiest day" day={days[busiest]} star />
                  {quietest !== null && (
                    <Fact name="Quietest day" day={days[quietest]} />
                  )}
                </dl>
                <p className="mt-3 max-w-sm text-sm text-muted-foreground">
                  The further out a day glows, the more credits it used. The
                  outer ring is {formatNumber(scaleMax(days))}, the inner one{" "}
                  {formatNumber(scaleMax(days) / 2)}.
                  {forecast && " Faint dots are what's expected."}
                </p>
              </>
            )}
          </div>
        )}
      </div>

      {ready && (
        <table className="sr-only">
          <caption>Credits used per day</caption>
          <tbody>
            {days.map((day) => (
              <tr key={day.date}>
                <th scope="row">{dayLabel(day.date)}</th>
                <td>
                  {formatNumber(day.credits_used)}
                  {!!day.projected &&
                    `, about ${formatNumber(day.projected)} more expected`}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </section>
  );
}

function Fact({
  name,
  day,
  star,
}: {
  name: string;
  day: { date: string; credits_used: number };
  star?: boolean;
}) {
  return (
    <div className="flex items-center justify-between gap-4 border-t py-2.5">
      <dt className="flex items-center gap-2 text-muted-foreground">
        {name}
        {star && (
          <i
            aria-hidden
            className="size-2 rounded-full bg-[hsl(var(--ember))]"
          />
        )}
      </dt>
      <dd>
        <span className="text-muted-foreground">{dayLabel(day.date)}</span>
        <span className="ml-3 font-semibold">
          {formatNumber(day.credits_used)}
        </span>
      </dd>
    </div>
  );
}

// A little usage isn't 0%, and 100% is only when everything is used.
function percent(share: number) {
  if (share > 0 && share < 0.01) return "Less than 1%";
  return `${Math.min(100, Math.floor(share * 100))}%`;
}
