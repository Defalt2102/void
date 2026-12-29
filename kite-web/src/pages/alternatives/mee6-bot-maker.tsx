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
  title: "Free MEE6 Bot Maker alternative",
  description:
    "Looking for a MEE6 Bot Maker alternative? Voidlink is a free, open source Discord bot maker. Your own bot runs 24/7 on up to 100 servers for free, with no 3-day limit.",
  competitor: "MEE6 Bot Maker",
  lastChecked: "December 2026",
  heading: "A free MEE6 Bot Maker alternative",
  intro:
    "MEE6 Bot Maker is free to build with. Running your modules on a server costs €19.99 a month after 3 days. Voidlink runs your own Discord bot for free on up to 100 servers, with no time limit. Connect the blocks yourself, or describe your bot to Claude or ChatGPT.",
  chooseKite: [
    "You want your bot to keep running without a subscription",
    "Your bot should be in more than 1 server without paying €49.99 a month",
    "You want your own bot with its own name, avatar, and status",
    "Your bot needs to get data from other websites",
    "You want to change every step yourself without a paid plan",
    "You want a tool that is open source",
  ],
  chooseCompetitor: [
    "Your server already uses MEE6, and your modules should give Levels XP or Economy coins",
    "You want to build only by chatting with an AI, with about 700 requests a month on a paid plan",
    "You want to try ready-made modules in a simulated server before you add them",
  ],
  rows: [
    {
      feature: "Run on a server (free)",
      kite: "Yes, with no time limit",
      competitor: "For 3 days, then it needs a Bot Maker plan",
    },
    {
      feature: "Servers (free)",
      kite: "100 per bot",
      competitor: "1, for the 3 days",
    },
    {
      feature: "Paid plans",
      kite: "None, everything is on the free plan",
      competitor: "€19.99 a month for 1 server, €49.99 for 5",
    },
    {
      feature: "How you build",
      kite: "Blocks in a visual editor, or describe it to Claude or ChatGPT",
      competitor: "Describe it to an AI that writes the code",
    },
    {
      feature: "Building with AI (free)",
      kite: "From Claude or ChatGPT, with the MCP server",
      competitor: "250 credits once, about 8 requests",
    },
    {
      feature: "Change it by hand",
      kite: "Every block",
      competitor: "The code, on paid plans only",
    },
    {
      feature: "Your own bot",
      kite: "Yes, with its own name, avatar, and status",
      competitor: "Modules run on the MEE6 bot",
    },
    {
      feature: "Get data from other websites",
      kite: "Yes, with the HTTP Request block",
      competitor: "No",
    },
    {
      feature: "AI checks in a running bot",
      kite: "1 credit each with AI Check and AI Choice, from 999,999 free credits a month",
      competitor: "100,000 a month with Bot Maker, 2,000 in the 3-day trial",
    },
    {
      feature: "MEE6 Levels XP and Economy coins",
      kite: "No",
      competitor: "Yes",
    },
    {
      feature: "Ready-made features",
      kite: "15+ templates, including leveling and economy",
      competitor: "158 modules you can try in a simulated server",
    },
    {
      feature: "Open source",
      kite: "Yes",
      competitor: "No",
    },
  ],
  reasons: [
    {
      title: "Run your bot for free",
      description:
        "On MEE6 Bot Maker, building and testing in the browser are free. You can run your modules on 1 server for 3 days. After that, running them needs Bot Maker at €19.99 a month. Voidlink's free plan keeps your bot online 24/7 on up to 100 servers, with no time limit and no credit card.",
    },
    {
      title: "More servers for free",
      description:
        "Bot Maker runs your modules on 1 server, and Bot Maker Plus on 5 for €49.99 a month. Voidlink's free plan includes up to 100 servers per bot.",
    },
    {
      title: "Your own bot",
      description:
        "MEE6 modules run on the MEE6 bot, next to MEE6's plugins. On Voidlink you make your own bot in the Discord Developer Portal, so it has its own name, avatar, and status. Setting your own status is free.",
    },
    {
      title: "Connect other websites",
      description:
        "MEE6 says Bot Maker can't connect to other websites. Voidlink's HTTP Request block gets data from other websites, like a Google Sheet or a GIF site, for free.",
    },
    {
      title: "AI checks on the free plan",
      description:
        "Both let your bot ask the AI about a message, like whether it's a scam or the right answer to a quiz. On MEE6 that needs a Bot Maker plan after the 3-day trial. On Voidlink the AI Check and AI Choice blocks cost 1 credit each, and the free plan has 999,999 credits a month.",
    },
    aiBuilderPoint,
    openSourcePoint,
  ],
  faqs: [
    freeFaq,
    noCodeFaq,
    {
      question: "Can I move my MEE6 Bot Maker modules to Voidlink?",
      answer:
        "Not automatically. MEE6 modules are code, and Voidlink bots are built from blocks. Describe the module to Claude or ChatGPT when you connect them to Voidlink, or start from a template like honeypot or suggestions and change it.",
    },
    {
      question: "Can I use Voidlink and MEE6 in the same server?",
      answer:
        "Yes. Your Voidlink bot is its own bot and runs next to MEE6 and its plugins.",
    },
  ],
};

export default function MEE6BotMakerAlternativePage() {
  return <ComparisonPage content={content} />;
}
