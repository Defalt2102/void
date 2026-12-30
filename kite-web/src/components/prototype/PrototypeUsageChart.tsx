import { Bar, BarChart, CartesianGrid, XAxis } from "recharts";

import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import {
  ChartConfig,
  ChartContainer,
  ChartTooltip,
  ChartTooltipContent,
} from "@/components/ui/chart";
import { PrototypeGetResponse } from "@/lib/types/wire.gen";
import { formatMonthlyResetDate, formatNumber } from "@/lib/utils";

const chartConfig = {
  credits_used: {
    label: "Credits used",
    color: "hsl(var(--primary))",
  },
} satisfies ChartConfig;

// A copy of UsageCreditsByDayChart, so trying things here doesn't change the
// dashboard.
export default function PrototypeUsageChart({
  usage,
}: {
  usage: PrototypeGetResponse;
}) {
  const chartData = usage.days.map((day) => ({
    date: new Date(day!.date).toLocaleDateString(undefined, {
      month: "short",
      day: "numeric",
      timeZone: "UTC",
    }),
    credits_used: day!.credits_used,
  }));

  return (
    <Card>
      <CardHeader>
        <CardDescription>Monthly usage (demo data)</CardDescription>
        <div className="flex items-end gap-2">
          <CardTitle className="text-4xl">
            {formatNumber(usage.credits_used)}
          </CardTitle>
          <p className="text-sm text-muted-foreground pb-1">
            of{" "}
            <span className="text-foreground">
              {formatNumber(usage.credits_per_month)}
            </span>{" "}
            credits used
          </p>
        </div>
        <p className="text-sm text-muted-foreground">
          Resets on {formatMonthlyResetDate()}
        </p>
      </CardHeader>
      <CardContent>
        <ChartContainer
          config={chartConfig}
          className="aspect-auto h-[150px] w-full sm:h-[225px]"
        >
          <BarChart accessibilityLayer data={chartData}>
            <ChartTooltip
              cursor={false}
              content={<ChartTooltipContent indicator="dashed" />}
            />
            <CartesianGrid vertical={false} />
            <XAxis
              dataKey="date"
              tickLine={false}
              tickMargin={10}
              axisLine={false}
            />
            <Bar
              dataKey="credits_used"
              fill="hsl(var(--primary))"
              radius={[4, 4, 0, 0]}
            />
          </BarChart>
        </ChartContainer>
      </CardContent>
    </Card>
  );
}
