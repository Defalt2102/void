import LandingPage, {
  LandingPageContent,
} from "@/components/landing/LandingPage";
import { noCodeFaq } from "@/components/landing/copy";
import { spamDemo } from "@/components/landing/landingDemos";
import { moderationDemo } from "@/components/site/demos";
import {
  EraserIcon,
  FilterIcon,
  HistoryIcon,
  ScanSearchIcon,
  ScrollTextIcon,
  SparklesIcon,
  UsersIcon,
} from "lucide-react";

const content: LandingPageContent = {
  title: "Make a free Discord moderation bot",
  description:
    "Make your own Discord moderation bot for free with Voidlink. Get /ban, /kick and /mute commands from a template and change them without writing code.",
  heading: "Make your own Discord moderation bot",
  intro:
    "Build a moderation bot with your own name and avatar for free. Start with the moderation template, then change the commands so they work the way your server needs. You don't need to write code.",
  secondaryAction: {
    label: "View the template",
    href: "/marketplace/moderation",
  },
  showcase: moderationDemo,
  sections: [
    {
      heading: "Start with the moderation template",
      body: "The template adds four slash commands to your bot. Only members with the right Discord permissions can use them.",
      points: [
        {
          title: "/ban",
          description: "Ban a member from the server, with a reason.",
        },
        {
          title: "/unban",
          description: "Unban a user, with a reason.",
        },
        {
          title: "/kick",
          description: "Kick a member from the server, with a reason.",
        },
        {
          title: "/mute",
          description:
            "Time out a member so they can't send messages for a while.",
        },
      ],
    },
    {
      heading: "Change it to fit your server",
      demo: spamDemo,
      points: [
        {
          icon: ScrollTextIcon,
          title: "Log every action",
          description:
            "Send a message to a log channel every time a moderator bans, kicks or mutes someone.",
        },
        {
          icon: EraserIcon,
          title: "Clear messages",
          description:
            "Add a /purge command that deletes up to 100 messages in a channel at once.",
        },
        {
          icon: FilterIcon,
          title: "Filter messages",
          description:
            "Listen for new messages, check them with conditions and delete the ones you don't allow.",
        },
        {
          icon: ScanSearchIcon,
          title: "Catch spam with AI",
          description:
            "Ask the AI Check block if a message is spam or an insult. Delete it when the AI is sure, and send the ones it's unsure about to your moderators.",
        },
        {
          icon: UsersIcon,
          title: "Manage roles",
          description:
            "Give or remove roles with a command, for example to add a warning role.",
        },
        {
          icon: HistoryIcon,
          title: "Server logs",
          description:
            "Post a message when members join or leave, or when messages are edited or deleted.",
        },
        {
          icon: SparklesIcon,
          title: "Let AI build it",
          description:
            "Describe the command you want, like a /warn command that counts warnings, and Claude or ChatGPT builds it when you connect them to Voidlink.",
        },
      ],
    },
  ],
  faqs: [
    {
      question: "Is the moderation bot free?",
      answer:
        "Yes. You can build and host your moderation bot on Voidlink for free. Most actions, like banning a member, cost 1 of your 999,999 free credits per month.",
    },
    {
      question: "Can normal members use the moderation commands?",
      answer:
        "No. The template only lets members use the commands if they have the matching Discord permission, like Ban Members. You can change the permissions for each command.",
    },
    {
      question: "Does Voidlink have automod?",
      answer:
        "Voidlink has no automod you can turn on, but you can build your own with a message event listener. Conditions catch messages that contain certain words, and the AI Check block catches spam and insults a word list misses. Each AI check costs 1 credit, so on busy servers only check messages from new members or in some channels.",
    },
    noCodeFaq,
  ],
};

export default function DiscordModerationBotPage() {
  return <LandingPage content={content} />;
}
