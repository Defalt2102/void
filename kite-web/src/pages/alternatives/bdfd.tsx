import ComparisonPage, {
  ComparisonPageContent,
} from "@/components/landing/ComparisonPage";
import {
  aiBuilderPoint,
  freeFaq,
  openSourcePoint,
} from "@/components/landing/copy";

const content: ComparisonPageContent = {
  title: "Free Bot Designer for Discord (BDFD) alternative",
  description:
    "Looking for a Bot Designer for Discord alternative? Voidlink hosts your Discord bot 24/7 for free, without earning hosting time or watching ads. Build it from visual blocks instead of BDScript.",
  competitor: "BDFD",
  lastChecked: "December 2026",
  heading: "A free Bot Designer for Discord alternative",
  intro:
    "A free Bot Designer for Discord (BDFD) bot only runs on hosting time you earn with a button or by watching ads. Voidlink keeps your bot online 24/7 for free. You build commands by connecting blocks instead of writing BDScript, so you don't need to learn a language. Voidlink is also open source.",
  chooseKite: [
    "You want your bot online 24/7 without earning hosting time",
    "You'd rather connect blocks than learn a scripting language",
    "You want to see every step of a command at once",
    "You build your bot on a computer",
  ],
  chooseCompetitor: [
    "You build your bot on your phone",
    "You already know BDScript",
  ],
  rows: [
    {
      feature: "Hosting (free)",
      kite: "24/7, no check-ins",
      competitor: "Hosting time you earn with a button or by watching ads",
    },
    {
      feature: "How you build commands",
      kite: "Connect blocks",
      competitor: "Write BDScript",
    },
    {
      feature: "Build with AI",
      kite: "From Claude or ChatGPT, with the MCP server",
      competitor: "Yes, an AI builder that writes BDScript",
    },
    {
      feature: "Web editor",
      kite: "Yes",
      competitor: "Yes",
    },
    {
      feature: "Phone app",
      kite: "No",
      competitor: "Android and iOS",
    },
  ],
  reasons: [
    {
      title: "Hosting without ads",
      description:
        "A free BDFD bot runs on hosting time you earn. A button adds 30 minutes while the bot is offline, and watching an ad adds 200 minutes. Voidlink hosts your bot 24/7 for free, without buttons or ads.",
    },
    {
      title: "Blocks instead of script",
      description:
        "You don't need to learn BDScript functions or syntax. You drag in blocks like Ban member or Send message and connect them.",
    },
    {
      title: "See how your command works",
      description:
        "Each command is shown as connected blocks, so you can see every step and every condition.",
    },
    aiBuilderPoint,
    openSourcePoint,
  ],
  faqs: [
    freeFaq,
    {
      question: "Can I import my BDScript code?",
      answer:
        "No. Voidlink doesn't use BDScript. You build your commands again with blocks, or describe them to Claude or ChatGPT when you connect them to Voidlink.",
    },
  ],
};

export default function BotDesignerForDiscordAlternativePage() {
  return <ComparisonPage content={content} />;
}
