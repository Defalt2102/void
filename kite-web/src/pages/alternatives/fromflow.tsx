import ComparisonPage, {
  ComparisonPageContent,
} from "@/components/landing/ComparisonPage";
import {
  aiBuilderPoint,
  freeFaq,
  noCodeFaq,
  openSourcePoint,
} from "@/components/landing/copy";

const content: ComparisonPageContent = {
  title: "Free FromFlow alternative",
  description:
    "Looking for a FromFlow alternative? Voidlink is a free, open source Discord bot maker with a visual editor, AI help and 24/7 hosting. No trial and no credit card.",
  competitor: "FromFlow",
  lastChecked: "December 2026",
  heading: "A free FromFlow alternative",
  intro:
    "FromFlow has a 3-day trial and then costs $4.99 a month. Voidlink has a free plan that doesn't run out. Both let you build a Discord bot in a visual editor. On Voidlink, Claude or ChatGPT can build commands for you too. Voidlink is also open source.",
  chooseKite: [
    "You want a free plan with no time limit",
    "You don't want to add a card to get started",
    "You want a tool that is open source",
  ],
  chooseCompetitor: [
    "You want ready-made apps like tickets, giveaways, and music",
    "You'd rather pay once for lifetime access",
    "You need more than 250 commands per bot and are fine with paying",
  ],
  rows: [
    {
      feature: "Free plan",
      kite: "Yes, no time limit",
      competitor: "3-day trial",
    },
    {
      feature: "Card needed to start",
      kite: "No",
      competitor: "Yes, $1 card check",
    },
    {
      feature: "Visual editor",
      kite: "Yes",
      competitor: "Yes",
    },
    {
      feature: "Build with AI",
      kite: "From Claude or ChatGPT, with the MCP server",
      competitor: "Yes",
    },
    {
      feature: "Commands per bot",
      kite: "250 free",
      competitor: "Unlimited on Pro",
    },
    {
      feature: "Ready-made features",
      kite: "15+ templates, including leveling and economy",
      competitor: "Apps for tickets, leveling, music and more",
    },
  ],
  reasons: [
    {
      title: "Free, not a trial",
      description:
        "FromFlow's trial lasts 3 days and starts with a $1 card check. After that, Pro costs $4.99 a month. Voidlink's free plan keeps your bot online with no time limit.",
    },
    {
      title: "Up to 10 free bots",
      description:
        "You can make up to 10 bots on Voidlink without paying. Each one gets 24/7 hosting.",
    },
    aiBuilderPoint,
    openSourcePoint,
  ],
  faqs: [freeFaq, noCodeFaq],
};

export default function FromFlowAlternativePage() {
  return <ComparisonPage content={content} />;
}
