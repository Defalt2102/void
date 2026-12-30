import PlanCards from "@/components/common/PlanCards";
import PlanIntervalToggle from "@/components/common/PlanIntervalToggle";
import { Button } from "@/components/ui/button";
import { useBillingPlansQuery } from "@/lib/api/queries";
import type { Plans } from "@/lib/apiData";
import { BillingInterval, plansHaveYearly } from "@/lib/billing";
import { useBillingSale, useResponseData } from "@/lib/hooks/api";
import { BillingPlan } from "@/lib/types/wire.gen";
import Link from "next/link";
import { useState } from "react";
import { Section } from "../site/Section";

// usePublicPlans returns the plans that are shown. They come with the page on
// nuggetguild.com. The export for self-hosting, or a page built without the API,
// loads them in the browser.
export function usePublicPlans(initial: Plans) {
  const query = useBillingPlansQuery(!initial);
  const plans = (useResponseData(query) ?? initial)?.filter(
    (plan): plan is BillingPlan => !!plan && !plan.hidden
  );
  return { plans, loading: !plans && query.isPending };
}

// The cards of the plans, for self-hosted sites that sell some. With only a
// free plan there's nothing to choose, and PlanCompareSection has its limits.
export default function HomePricingSection({ initial }: { initial: Plans }) {
  const { plans } = usePublicPlans(initial);
  const sale = useBillingSale();
  const yearlyAvailable = !!plans && plansHaveYearly(plans);
  // Yearly while a sale runs, as the sale is only on yearly plans.
  const [chosenInterval, setBillingInterval] = useState<BillingInterval>();
  const interval: BillingInterval =
    chosenInterval ?? (sale && yearlyAvailable ? "yearly" : "monthly");

  if (!plans || plans.length < 2) return null;

  return (
    <Section id="pricing" className="pt-0 sm:pt-0">
      {yearlyAvailable && (
        <div className="mb-8">
          <PlanIntervalToggle
            plans={plans}
            value={interval}
            onChange={setBillingInterval}
            sale={sale}
          />
        </div>
      )}
      <PlanCards
        plans={plans}
        interval={interval}
        sale={sale}
        button={(plan) => (
          <Button
            asChild
            variant={plan.popular ? "default" : "outline"}
            className="w-full"
          >
            <Link href="/apps">
              {plan.price === 0 ? "Start for free" : `Get ${plan.title}`}
            </Link>
          </Button>
        )}
      />
    </Section>
  );
}
