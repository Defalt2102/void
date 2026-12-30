import HomeCTASection from "@/components/home/HomeCTASection";
import HomeFAQSection from "@/components/home/HomeFAQSections";
import HomeFooter from "@/components/home/HomeFooter";
import HomeLayout from "@/components/home/HomeLayout";
import HomePricingSection from "@/components/home/HomePricingSection";
import PlanCompareSection from "@/components/home/PlanCompareSection";
import CreditCalculator from "@/components/home/CreditCalculator";
import Reveal from "@/components/site/Reveal";
import { PageHero, Section, SectionHeading } from "@/components/site/Section";
import { aiChatCompletion } from "@/lib/blocks/aiChatCompletion";
import { aiScore } from "@/lib/blocks/aiScore";
import { aiTranslate, aiTranslateStepLength } from "@/lib/blocks/aiTranslate";
import { aiWebSearch } from "@/lib/blocks/aiWebSearch";
import { controlAiCheck } from "@/lib/blocks/controlAiCheck";
import { controlConditionAiChoice } from "@/lib/blocks/controlConditionAiChoice";
import { httpRequest } from "@/lib/blocks/httpRequest";
import { BlockDefinition } from "@/lib/blocks/types";
import env from "@/lib/env/client";
import {
  aiInputStepLength,
  aiModelTiers,
  aiOutputStepTokens,
} from "@/lib/flow/aiModels";
import { CalculatorTemplate } from "@/lib/creditCalculator";
import { getCalculatorTemplates } from "@/lib/creditCalculatorTemplates";
import { faqJsonLd } from "@/lib/seo";
import { fetchBundles, fetchPlans, Plans, withApiData } from "@/lib/apiData";
import { templateFromBundle } from "@/lib/flow/templates";
import { cn } from "@/lib/utils";
import { CalculatorIcon, ChevronDownIcon } from "lucide-react";
import { GetStaticProps } from "next";

interface Props {
  creditCosts: { name: string; credits: string }[];
  calculatorTemplates: CalculatorTemplate[];
  plans: Plans;
}

// The credit costs come from the block definitions on the server, which keeps
// them out of the page's bundle.
export const getStaticProps: GetStaticProps<Props> = async () => {
  const [bundles, plans] = await Promise.all([fetchBundles(), fetchPlans()]);
  const official = (bundles ?? []).filter((b) => b.official);
  const tierCredits = (kind: "chat" | "search") =>
    aiModelTiers.map((t) => `${t.credits[kind]} (${t.label})`).join(", ");

  return withApiData({
    creditCosts: [
      {
        name: "Most actions, like sending a message or banning a member",
        credits: "1",
      },
      { name: "Conditions and loops", credits: "Free" },
      {
        name: "Getting servers, channels, members, messages and stored variables",
        credits: "Free",
      },
      ...[httpRequest, controlConditionAiChoice, controlAiCheck, aiScore].map(
        (block) => ({ name: block.title, credits: fixedCredits(block) })
      ),
      {
        name: `${
          aiTranslate.title
        }, for each ${aiTranslateStepLength.toLocaleString(
          "en-US"
        )} characters`,
        credits: fixedCredits(aiTranslate),
      },
      { name: aiChatCompletion.title, credits: tierCredits("chat") },
      { name: aiWebSearch.title, credits: tierCredits("search") },
      {
        name: `${aiChatCompletion.title} and ${
          aiWebSearch.title
        }, for each ${aiInputStepLength.toLocaleString(
          "en-US"
        )} bytes of prompt or ${aiOutputStepTokens} tokens of answer after the first`,
        credits: tierCredits("chat"),
      },
    ],
    calculatorTemplates: getCalculatorTemplates(
      official.flatMap((b) => templateFromBundle(b) ?? [])
    ),
    plans,
  });
};

function fixedCredits(block: BlockDefinition) {
  if (typeof block.credits !== "number") {
    throw new Error(`${block.type} has no fixed credit cost`);
  }
  return block.credits.toString();
}

export default function PricingPage({
  creditCosts,
  calculatorTemplates,
  plans,
}: Props) {
  const faqs = [
    {
      question: "Is Voidlink free?",
      answer:
        "Yes. Every bot starts on the free plan, with 24/7 hosting, 999,999 credits per month, and up to 100 servers. You don't need a credit card, and the free plan has no time limit. There are no paid plans.",
    },
    {
      question: "How many bots can I create?",
      answer:
        "You can create up to 10 bots with one account. Each bot has its own credits and limits.",
    },
    {
      question: "What happens when my bot runs out of credits?",
      answer:
        "The dashboard shows when your bot will run out of credits at its current rate, and warns you once it has used 80% of them. If it uses all of them, it stays online, but its commands and events pause and anyone who uses it is told why. Your bot also sends you a direct message at 80% and when it pauses. It runs again by itself when the next month begins.",
    },
    {
      question: "Does Voidlink have AI features?",
      answer: `Yes. Your bot can use AI blocks, like Ask AI to answer questions or AI Check to answer yes or no questions, which cost credits. You can also build your bot from Claude or ChatGPT with Voidlink's MCP server.`,
    },
  ];

  return (
    <HomeLayout
      title="Pricing: a free Discord bot maker"
      description="Voidlink's pricing: make a Discord bot for free with 999,999 credits per month, up to 100 servers and 250 commands per bot. No credit card and no paid plans. See the limits and the credit costs."
      jsonLd={[faqJsonLd(faqs)]}
    >
      <PageHero
        title="Limits and credits"
        intro="Voidlink is free, and there are no paid plans. The limits below are the same for every bot."
      />
      <HomePricingSection initial={plans} />
      <PlanCompareSection initial={plans} />

      <Section id="credits" className="pt-0 sm:pt-0">
        <SectionHeading title="How credits work">
          Every time a block in a command or event listener runs, your bot uses
          the credits below. When a bot has used all of its credits, its
          commands and events pause until the next month begins.
        </SectionHeading>
        <Reveal className="site-card px-5 py-2 md:px-7">
          <table className="w-full text-left">
            <thead>
              <tr className="border-b">
                <th className="py-3 pr-4 font-semibold">Block</th>
                <th className="py-3 text-right font-semibold">
                  Credits per run
                </th>
              </tr>
            </thead>
            <tbody>
              {creditCosts.map((cost) => (
                <tr key={cost.name} className="border-b last:border-0">
                  <td className="py-3 pr-4">{cost.name}</td>
                  <td
                    className={cn(
                      "py-3 text-right tabular-nums",
                      cost.credits === "Free"
                        ? "font-medium text-primary"
                        : "text-muted-foreground"
                    )}
                  >
                    {cost.credits}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </Reveal>
        <p className="mt-6 text-muted-foreground">
          Ask AI and Search the Web cost more with smarter models.{" "}
          <a
            href={`${env.NEXT_PUBLIC_DOCS_LINK}/reference/credit-system`}
            className="underline hover:text-foreground"
          >
            About credits
          </a>
        </p>

        {/* Folded away, since most servers never get near the limit. */}
        <details id="calculator" className="group mt-6 scroll-mt-24">
          <summary className="site-card flex cursor-pointer list-none items-center gap-3 p-5 font-semibold outline-none focus-visible:ring-2 focus-visible:ring-ring [&::-webkit-details-marker]:hidden">
            <CalculatorIcon className="h-5 w-5 flex-none text-primary" />
            Estimate the credits your server would use
            <ChevronDownIcon className="ml-auto h-5 w-5 flex-none text-muted-foreground transition-transform duration-300 group-open:rotate-180" />
          </summary>
          <div className="mt-5">
            <CreditCalculator templates={calculatorTemplates} />
          </div>
        </details>
      </Section>

      <HomeFAQSection faqs={faqs} />
      <HomeCTASection light />
      <HomeFooter />
    </HomeLayout>
  );
}
