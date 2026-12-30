import LandingPage, {
  LandingPageContent,
} from "@/components/landing/LandingPage";
import { noCodeFaq } from "@/components/landing/copy";
import { erlcCommandDemo } from "@/components/landing/landingDemos";
import { erlcDemo } from "@/components/site/demos";
import env from "@/lib/env/client";
import {
  ActivityIcon,
  Gamepad2Icon,
  ScrollTextIcon,
  ShieldIcon,
  SparklesIcon,
  UserRoundIcon,
} from "lucide-react";

const content: LandingPageContent = {
  title: "Make a free ER:LC Discord bot",
  description:
    "Make your own ER:LC Discord bot for free with Voidlink. Show your private server's status and players, run in-game commands from Discord and log game events, without writing code.",
  heading: "Make your own ER:LC Discord bot",
  intro:
    "Connect your Emergency Response: Liberty County private server to a Discord bot with your own name and avatar. Start with the ER:LC template, then build the commands your community needs. You don't need to write code.",
  secondaryAction: {
    label: "Read the guide",
    href: `${env.NEXT_PUBLIC_DOCS_LINK}/guides/erlc`,
  },
  showcase: erlcDemo,
  sections: [
    {
      heading: "Start with the ER:LC template",
      body: "Enable ER:LC with your server key and add the template. Your bot gets three slash commands.",
      link: { label: "View the template", href: "/marketplace/erlc" },
      points: [
        {
          title: "/status",
          description:
            "Show the server's name, how many players are in it and its join code.",
        },
        {
          title: "/players",
          description: "List everyone in the server with their team.",
        },
        {
          title: "/announce",
          description:
            "Show a message to everyone in the game. Only staff with Manage Server can use it.",
        },
      ],
    },
    {
      heading: "Build the bot your server needs",
      demo: erlcCommandDemo,
      points: [
        {
          icon: ShieldIcon,
          title: "Staff commands",
          description:
            "Kick players, send hints or run any other in-game command from Discord, only for your staff.",
        },
        {
          icon: ActivityIcon,
          title: "Live server info",
          description:
            "Count the police online, show the queue or list the staff in the server.",
        },
        {
          icon: ScrollTextIcon,
          title: "Logs in Discord",
          description:
            "Post join logs, kill logs, command logs and mod calls to your staff channels.",
        },
        {
          icon: Gamepad2Icon,
          title: "In-game commands",
          description:
            "React to emergency calls and to chat messages starting with ; in the game, through ER:LC's event webhooks.",
        },
        {
          icon: UserRoundIcon,
          title: "Your server's name and avatar",
          description:
            "Give the bot your server's name and avatar, and send replies as embeds in your colors. You can replace Voidlink's default status with your own.",
        },
        {
          icon: SparklesIcon,
          title: "Let AI build it",
          description:
            "Describe the command you want, like a /police command that lists the officers on duty, and Claude or ChatGPT builds it when you connect them to Voidlink.",
        },
      ],
    },
  ],
  faqs: [
    {
      question: "Is the ER:LC bot free?",
      answer:
        "Yes. You can build and host your ER:LC bot on Voidlink for free. Getting the server's status or running a command costs 1 of your 999,999 free credits per month.",
    },
    {
      question: "What do I need to connect my server?",
      answer:
        "The server key from your private server's settings. You enter it under Integrations in your app, where Voidlink stores it encrypted and only sends it to ER:LC. To run commands, the server owner also authorizes Voidlink once on ER:LC's page.",
    },
    {
      question: "Can I use it next to other ER:LC bots?",
      answer:
        "Yes. Your Voidlink bot is its own Discord bot, so it runs next to any other bot in your server. Use it for the commands the others don't have.",
    },
    {
      question: "Is Voidlink made by ER:LC?",
      answer:
        "No. Voidlink is a third-party app that uses the ER:LC API and isn't affiliated with ER:LC or Police Roleplay Community. For help with your Voidlink bot, ask in Voidlink's Discord server.",
    },
    noCodeFaq,
  ],
};

export default function ERLCDiscordBotPage() {
  return <LandingPage content={content} />;
}
