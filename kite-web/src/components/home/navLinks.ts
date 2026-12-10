import {
  BookOpenIcon,
  CircleHelpIcon,
  LucideIcon,
  ScaleIcon,
  SparklesIcon,
  StoreIcon,
  WorkflowIcon,
} from "lucide-react";
import { externalTools, kiteTools, Tool } from "@/tools/registry";

export interface NavLink {
  title: string;
  description: string;
  href: string;
  icon: LucideIcon;
}

// Links shown under "Product" in the navbar and the mobile menu.
export const productLinks: NavLink[] = [
  {
    title: "Features",
    description: "Every block, template, and plan feature of Voidlink.",
    href: "/features",
    icon: SparklesIcon,
  },
  {
    title: "How it works",
    description: "See how you make a Discord bot without writing code.",
    href: "/#how-it-works",
    icon: WorkflowIcon,
  },
  {
    title: "Marketplace",
    description: "Ready-made commands and messages to start from.",
    href: "/marketplace",
    icon: StoreIcon,
  },
  {
    title: "Guides",
    description:
      "Step by step guides to make your bot in Voidlink, Claude, or ChatGPT.",
    href: "/guides",
    icon: BookOpenIcon,
  },
  {
    title: "Compare",
    description: "How Voidlink stacks up against other bot makers.",
    href: "/alternatives",
    icon: ScaleIcon,
  },
  {
    title: "FAQ",
    description: "Answers to common questions about Voidlink.",
    href: "/#faq",
    icon: CircleHelpIcon,
  },
];

// Voidlink's own tools and the message creator. All tools are listed on /tools.
export const navTools: Tool[] = [
  ...kiteTools,
  externalTools.find((t) => t.id === "message-creator")!,
];
