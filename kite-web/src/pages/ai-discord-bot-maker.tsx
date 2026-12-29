import LandingPage, {
  LandingPageContent,
} from "@/components/landing/LandingPage";
import { freeFaq, openSourcePoint } from "@/components/landing/copy";
import { banFlow } from "@/components/landing/flows";
import env from "@/lib/env/client";

const content: LandingPageContent = {
  title: "AI Discord bot maker: describe your bot and AI builds it",
  description:
    "Make a Discord bot by describing it. Connect Claude or ChatGPT to Voidlink and it builds the commands and events for you. Free hosting, no code.",
  heading: "Describe your Discord bot and AI builds it",
  intro:
    "Connect Claude or ChatGPT to Voidlink and describe what your bot should do. They can build whole bots. Whatever they build runs on Voidlink 24/7, and you can open every flow and change it yourself.",
  secondaryAction: {
    label: "Read the AI guide",
    href: `${env.NEXT_PUBLIC_DOCS_LINK}/guides/mcp`,
  },
  showcase: {
    flow: banFlow,
    command: "ban",
    reply: "Banned @Sam: Spamming invites",
  },
  sections: [
    {
      heading: "Build with the AI you already use",
      body: "Claude, ChatGPT, and coding agents like Claude Code, Codex, and Cursor connect through Voidlink's MCP server and use their own model.",
      points: [
        {
          title: "Claude",
          description:
            "Add Voidlink as a connector, even on Claude's free plan, and ask for commands, events, and messages in a chat.",
          href: "/guides/make-a-discord-bot-with-claude",
        },
        {
          title: "ChatGPT",
          description:
            "Add Voidlink as a custom MCP server and describe your bot instead of copying code from the chat.",
          href: "/guides/make-a-discord-bot-with-chatgpt",
        },
      ],
    },
    {
      heading: "Voidlink runs what the AI builds",
      body: "Many AI bot makers write code that you then have to host. Here the AI builds flows of blocks, and Voidlink runs them on its own servers.",
      points: [
        {
          title: "Hosted 24/7",
          description:
            "Your bot runs on Voidlink's servers for free, with your own name and avatar. Nothing to deploy or keep online.",
        },
        {
          title: "Checked before saving",
          description:
            "Voidlink checks every flow the AI builds, like missing settings or blocks in the wrong place, before it goes live.",
        },
        {
          title: "Change it yourself",
          description:
            "Open what the AI built in the editor and change a message or add a block, without reading code.",
        },
        {
          title: "Undo any change",
          description:
            "Every change is kept in the history of the command, so you can restore an earlier version.",
        },
        {
          title: "Fix errors from the logs",
          description:
            "When a command fails, the logs show which block failed and why. Claude and ChatGPT can read them and fix it.",
        },
        openSourcePoint,
      ],
    },
    {
      heading: "Want your bot to use AI too?",
      body: "Your bot can use AI while it runs, too, like answering questions in your server.",
      points: [
        {
          title: "AI Discord bot",
          description:
            "Add an /ask command and replies when someone mentions the bot, with your own personality and no API key.",
          href: "/ai-discord-bot",
        },
        {
          title: "AI decisions",
          description:
            "Let AI decide what your bot does, like whether a message is spam or which team a question goes to, for 1 credit each.",
        },
        {
          title: "Templates",
          description:
            "Start from verification, modmail, or giveaways in the Marketplace and ask the AI to change them for your server.",
          href: "/marketplace",
        },
      ],
    },
  ],
  faqs: [
    {
      question: "Can AI make a Discord bot for me?",
      answer:
        "Yes. Connect Claude or ChatGPT to Voidlink and describe what the bot should do. They can build whole bots with several commands and events.",
    },
    {
      question: "Is the AI Discord bot maker free?",
      answer:
        "Yes. Voidlink hosts your bot for free. Connecting Claude or ChatGPT to it is free too, and they use their own model.",
    },
    {
      question: "Do I need to know how to code?",
      answer:
        "No. The AI builds flows of blocks like Ban member or Send message, and you can read and change them in the editor without code.",
    },
    {
      question: "What can Claude and ChatGPT do in Voidlink?",
      answer:
        "They connect through Voidlink's MCP server. They can create several commands, events, and messages in one go, look at your logs, and add templates.",
    },
    freeFaq,
  ],
};

export default function AIDiscordBotMakerPage() {
  return <LandingPage content={content} />;
}
