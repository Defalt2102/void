import LandingPage, {
  LandingPageContent,
} from "@/components/landing/LandingPage";
import { noCodeFaq } from "@/components/landing/copy";
import { robloxJoinDemo } from "@/components/landing/landingDemos";
import { robloxDemo } from "@/components/site/demos";
import env from "@/lib/env/client";
import {
  LayersIcon,
  MilestoneIcon,
  ScrollTextIcon,
  SparklesIcon,
  UserRoundIcon,
  UsersIcon,
} from "lucide-react";

const content: LandingPageContent = {
  title: "Make a free Roblox ranking bot for Discord",
  description:
    "Make your own Roblox ranking bot for Discord with Voidlink. Rank group members, show their rank, and accept join requests from Discord, without a cookie and without writing code.",
  heading: "Make your own Roblox ranking bot",
  intro:
    "Connect your Roblox group to a Discord bot with your own name and avatar. Staff rank members with a slash command, and members verified with Bloxlink let themselves into the group. You don't need to write code or give the bot your cookie.",
  secondaryAction: {
    label: "Read the guide",
    href: `${env.NEXT_PUBLIC_DOCS_LINK}/guides/roblox-ranking`,
  },
  showcase: robloxDemo,
  sections: [
    {
      heading: "Start with the Roblox Ranking template",
      body: "Enable Bloxlink and Roblox Open Cloud with their keys, enter your group's ID, and add the template. Your bot gets three slash commands.",
      link: {
        label: "View the template",
        href: "/marketplace/roblox-ranking",
      },
      points: [
        {
          title: "/setrank",
          description:
            "Change a member's role to the one you name or its rank number. Only staff with Manage Roles can use it.",
        },
        {
          title: "/getrank",
          description: "Show anyone's role and rank in the group.",
        },
        {
          title: "/joingroup",
          description:
            "Accept a verified member's request to join the group, so you don't have to do it on Roblox.",
        },
      ],
    },
    {
      heading: "Build the bot your group needs",
      demo: robloxJoinDemo,
      points: [
        {
          icon: MilestoneIcon,
          title: "Ranks for milestones",
          description:
            "Rank members when they reach a goal you track in Voidlink, like a number of messages or events attended.",
        },
        {
          icon: UsersIcon,
          title: "Discord roles from ranks",
          description:
            "Give members the Discord role that matches their rank in the group.",
        },
        {
          icon: LayersIcon,
          title: "Several roles per member",
          description:
            "Give or take single roles and keep the others, for groups that use more than one role per member.",
        },
        {
          icon: ScrollTextIcon,
          title: "Rank logs",
          description:
            "Post every rank change with who made it to a staff channel.",
        },
        {
          icon: UserRoundIcon,
          title: "Your group's name and avatar",
          description:
            "Give the bot your group's name and avatar, and send replies as embeds in your colors.",
        },
        {
          icon: SparklesIcon,
          title: "Let AI build it",
          description:
            "Describe the command you want, like a /verify command that gives verified members the Member role in the group, and Claude or ChatGPT builds it when you connect them to Voidlink.",
        },
      ],
    },
  ],
  faqs: [
    {
      question: "Is the ranking bot free?",
      answer:
        "Yes. You can build and host your ranking bot on Voidlink for free. Looking up a member with Bloxlink and changing their role cost 1 credit each, out of 999,999 free credits a month.",
    },
    {
      question: "Do I need to give the bot my Roblox cookie?",
      answer:
        "No. Voidlink uses an Open Cloud API key, which you create on Roblox's Creator Hub with only the group permissions. Voidlink stores it encrypted and only sends it to Roblox. Roblox only lets the key give roles below the highest role of the account it belongs to.",
    },
    {
      question: "Why do members need Bloxlink?",
      answer:
        "Roblox doesn't know which Discord account belongs to whom. Bloxlink does, once members have verified with it, so the bot asks Bloxlink for their Roblox account.",
    },
    {
      question: "Is Voidlink made by Roblox?",
      answer:
        "No. Voidlink is a third-party app that uses Roblox's and Bloxlink's APIs and isn't affiliated with either. For help with your Voidlink bot, ask in Voidlink's Discord server.",
    },
    noCodeFaq,
  ],
};

export default function RobloxRankingBotPage() {
  return <LandingPage content={content} />;
}
