import PlanDetails from "@/components/common/PlanDetails";
import PlanIntervalToggle from "@/components/common/PlanIntervalToggle";
import type { Plans } from "@/lib/apiData";
import { BillingInterval, plansHaveYearly } from "@/lib/billing";
import { planLimits } from "@/lib/planLimits";
import { BillingPlan } from "@/lib/types/wire.gen";
import { CheckIcon } from "lucide-react";
import { useState } from "react";
import { Section, SectionHeading } from "../site/Section";
import { usePublicPlans } from "./HomePricingSection";

// Every limit of every plan, with its own billing interval so it can be
// anywhere on the page.
export default function PlanCompareSection({ initial }: { initial: Plans }) {
  const { plans, loading } = usePublicPlans(initial);
  const [interval, setBillingInterval] = useState<BillingInterval>("monthly");

  if (loading) {
    // Keeps the height while loading, so the page doesn't jump.
    return (
      <Section id="compare" className="pt-0 sm:pt-0">
        <div className="site-card h-[600px] sm:h-[436px]" />
      </Section>
    );
  }
  if (!plans) return null;
  const several = plans.length > 1;

  return (
    <Section id="compare" className={several ? undefined : "pt-0 sm:pt-0"}>
      {several && (
        <SectionHeading
          title="Compare the plans"
          action={
            plansHaveYearly(plans) && (
              <PlanIntervalToggle
                plans={plans}
                value={interval}
                onChange={setBillingInterval}
              />
            )
          }
        />
      )}
      {several ? (
        <PlanDetails plans={plans} interval={interval} />
      ) : (
        plans.map((plan) => <PlanLimits key={plan.id} plan={plan} />)
      )}
    </Section>
  );
}

// The limits of the only plan, first the numbers and then what it has or not.
function PlanLimits({ plan }: { plan: BillingPlan }) {
  const limits = planLimits.map(({ label, value }) => ({
    label,
    value: value(plan),
  }));
  const included = limits.filter((l) => l.value === true);
  const missing = limits
    // The site doesn't bring up Flow AI when no plan has it.
    .filter((l) => l.value === false && !l.label.includes("Flow AI"))
    .map((l) => l.label);

  return (
    <div className="site-card p-6 md:p-8">
      <h2 className="mb-6 text-lg font-semibold">Limits of each bot</h2>
      <dl className="grid grid-cols-2 gap-x-6 gap-y-6 sm:grid-cols-3">
        {limits
          .filter((l) => typeof l.value === "string")
          .map((l) => (
            <div key={l.label}>
              <dt className="text-sm text-muted-foreground">{l.label}</dt>
              <dd className="mt-0.5 text-lg font-semibold tabular-nums">
                {l.value}
              </dd>
            </div>
          ))}
      </dl>
      {included.length > 0 && (
        <ul className="mt-7 flex flex-wrap gap-x-8 gap-y-3 border-t pt-6">
          {included.map((l) => (
            <li key={l.label} className="flex items-center gap-2">
              <CheckIcon className="h-4 w-4 flex-none text-primary" />
              {l.label}
            </li>
          ))}
        </ul>
      )}
      {missing.length > 0 && (
        <p className="mt-6 text-sm text-muted-foreground">
          Not included: {missing.join(" · ")}
        </p>
      )}
    </div>
  );
}
