import HomeCTASection from "@/components/home/HomeCTASection";
import HomeFAQSection from "@/components/home/HomeFAQSections";
import HomeFooter from "@/components/home/HomeFooter";
import HomeLayout from "@/components/home/HomeLayout";
import HomePricingSection from "@/components/home/HomePricingSection";
import PlanCompareSection from "@/components/home/PlanCompareSection";
import CreditCalculator from "@/components/home/CreditCalculator";
import {
  customStatus,
  ProfileMockup,
  rotatingStatuses,
  StatusMockup,
} from "@/components/home/ProfileMockups";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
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

const profileFeatures = [
  {
    title: "Custom status",
    description:
      "Your bot can show your own status and activity instead of the default one, like Watching #support.",
    mockup: <StatusMockup statuses={[customStatus]} />,
  },
  {
    title: "Rotating status",
    description:
      "Your bot rotates through up to 10 statuses every minute, and flows can change its status with the Set status block.",
    mockup: <StatusMockup statuses={rotatingStatuses} />,
  },
  {
    title: "Animated avatar and banner",
    description:
      "Your bot's avatar and banner can be animated GIFs or WebPs. Change them in the settings of your bot.",
    mockup: <ProfileMockup />,
  },
];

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
      <HomePricingSection
        initial={plans}
        header={
          <div className="text-center">
            <h1 className="text-4xl md:text-5xl font-bold">Voidlink pricing</h1>
            <p className="text-xl text-muted-foreground mt-6 max-w-3xl mx-auto">
              Voidlink is a free Discord bot maker. Every bot starts on the free
              plan and is hosted 24/7 with your own name, avatar and status.
              There are no paid plans.
            </p>
          </div>
        }
      />
      <ProfileFeaturesSection />

      <section className="container max-w-3xl py-12 md:py-16">
        <h2 className="text-3xl md:text-4xl font-bold text-center">
          How credits work
        </h2>
        <p className="text-lg text-muted-foreground mt-4 text-center">
          Every time a block in a command or event listener runs, your bot uses
          the credits below. When a bot has used all of its credits, its
          commands and events pause until the next month begins.
        </p>
        <table className="w-full mt-10 text-left">
          <thead>
            <tr className="border-b">
              <th className="py-3 pr-4 font-semibold">Block</th>
              <th className="py-3 font-semibold">Credits per run</th>
            </tr>
          </thead>
          <tbody>
            {creditCosts.map((cost) => (
              <tr key={cost.name} className="border-b">
                <td className="py-3 pr-4">{cost.name}</td>
                <td className="py-3 text-muted-foreground">{cost.credits}</td>
              </tr>
            ))}
          </tbody>
        </table>
        <p className="text-muted-foreground mt-6 text-center">
          Ask AI and Search the Web cost more with smarter models.{" "}
          <a
            href={`${env.NEXT_PUBLIC_DOCS_LINK}/reference/credit-system`}
            className="underline hover:text-foreground"
          >
            About credits
          </a>
        </p>
      </section>

      <section className="container max-w-3xl py-12 md:py-16">
        <h2 className="text-3xl md:text-4xl font-bold text-center">
          Estimate your usage
        </h2>
        <p className="text-lg text-muted-foreground mt-4 text-center">
          Pick what your bot will do and how big your server is to see if the
          free plan is enough. The costs come from Voidlink&apos;s templates.
        </p>
        <CreditCalculator templates={calculatorTemplates} />
      </section>

      <PlanCompareSection initial={plans} />

      <HomeFAQSection faqs={faqs} />
      <HomeCTASection />
      <HomeFooter />
    </HomeLayout>
  );
}

function ProfileFeaturesSection() {
  return (
    <section className="container py-12 md:py-16">
      <h2 className="text-3xl md:text-4xl font-bold text-center">
        Status and profile features
      </h2>
      <p className="text-lg text-muted-foreground mt-4 max-w-3xl mx-auto text-center">
        Every bot has its own name, avatar, banner and status on the free plan.
      </p>
      <div className="grid grid-cols-1 md:grid-cols-3 gap-6 mt-10">
        {profileFeatures.map((feature) => (
          <Card key={feature.title} className="bg-muted/50 flex flex-col">
            <CardHeader>
              <CardTitle className="text-xl">{feature.title}</CardTitle>
            </CardHeader>
            <CardContent className="flex flex-1 flex-col gap-6 text-muted-foreground">
              <p>{feature.description}</p>
              <div className="mt-auto text-foreground">{feature.mockup}</div>
            </CardContent>
          </Card>
        ))}
      </div>
    </section>
  );
}
