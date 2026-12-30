import {
  BookOpenIcon,
  CircleHelpIcon,
  HistoryIcon,
  LucideIcon,
  ScaleIcon,
  SparklesIcon,
  WorkflowIcon,
} from "lucide-react";
import env from "@/lib/env/client";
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
    title: "What's new",
    description: "The latest changes to Voidlink, newest first.",
    href: "/changelog",
    icon: HistoryIcon,
  },
  {
    title: "FAQ",
    description: "Answers to common questions about Voidlink.",
    href: "/#faq",
    icon: CircleHelpIcon,
  },
];

// Links next to the menus.
export const mainLinks = {
  showcase: { title: "Showcase", href: "/showcase" },
  marketplace: { title: "Marketplace", href: "/marketplace" },
  pricing: { title: "Pricing", href: "/pricing" },
  docs: { title: "Docs", href: env.NEXT_PUBLIC_DOCS_LINK },
};

// Voidlink's own tools and the message creator. All tools are listed on /tools.
export const navTools: Tool[] = [
  ...kiteTools,
  externalTools.find((t) => t.id === "message-creator")!,
];

export interface LinkGroup {
  title: string;
  links: { title: string; href: string; keywords?: string }[];
}

// The footer, which has every page of the site. The search uses it too, with
// the keywords as other words people look for.
export const footerGroups: LinkGroup[] = [
  {
    title: "Product",
    links: [
      { title: "Features", href: "/features", keywords: "blocks" },
      { title: "Showcase", href: "/showcase", keywords: "examples demo" },
      {
        title: "Marketplace",
        href: "/marketplace",
        keywords: "templates ready-made",
      },
      {
        title: "Pricing",
        href: "/pricing",
        keywords: "free plan credits cost",
      },
      { title: "Discord tools", href: "/tools" },
      {
        title: "What's new",
        href: "/changelog",
        keywords: "changelog updates",
      },
    ],
  },
  {
    title: "Discord bots",
    links: [
      { title: "Bot hosting", href: "/discord-bot-hosting", keywords: "24/7" },
      {
        title: "Moderation bot",
        href: "/discord-moderation-bot",
        keywords: "ban kick mute",
      },
      {
        title: "Welcome bot",
        href: "/discord-welcome-bot",
        keywords: "join role greet",
      },
      {
        title: "Leveling bot",
        href: "/discord-leveling-bot",
        keywords: "xp rank",
      },
      { title: "AI bot", href: "/ai-discord-bot", keywords: "chatbot ask" },
      { title: "AI bot maker", href: "/ai-discord-bot-maker" },
      { title: "ER:LC bot", href: "/erlc-discord-bot", keywords: "erlc" },
      { title: "Roblox ranking bot", href: "/roblox-ranking-bot" },
      {
        title: "MCP server",
        href: "/discord-mcp-server",
        keywords: "claude chatgpt cursor",
      },
      {
        title: "Cookie API bot",
        href: "/cookie-api",
        keywords: "ticket transcript",
      },
    ],
  },
  {
    title: "Learn",
    links: [
      {
        title: "Documentation",
        href: env.NEXT_PUBLIC_DOCS_LINK,
        keywords: "docs help reference",
      },
      { title: "All guides", href: "/guides" },
      {
        title: "Make your first bot",
        href: "/guides/how-to-make-a-discord-bot",
        keywords: "how to start",
      },
      {
        title: "Build with Claude",
        href: "/guides/make-a-discord-bot-with-claude",
      },
      {
        title: "Build with ChatGPT",
        href: "/guides/make-a-discord-bot-with-chatgpt",
      },
    ],
  },
  {
    title: "Compare",
    links: [
      { title: "Best free bot makers", href: "/alternatives" },
      { title: "vs. BotGhost", href: "/alternatives/botghost" },
      { title: "vs. MEE6 Bot Maker", href: "/alternatives/mee6-bot-maker" },
      { title: "vs. inventor.bot", href: "/alternatives/inventor" },
      { title: "vs. BotWiz", href: "/alternatives/botwiz" },
      { title: "vs. BDFD", href: "/alternatives/bdfd" },
    ],
  },
  {
    title: "Get in touch",
    links: [
      {
        title: "Discord",
        href: env.NEXT_PUBLIC_DISCORD_LINK,
        keywords: "help support server",
      },
      {
        title: "GitHub",
        href: env.NEXT_PUBLIC_GITHUB_LINK,
        keywords: "open source",
      },
      {
        title: "Email",
        href: `mailto:${env.NEXT_PUBLIC_CONTACT_EMAIL}`,
        keywords: "contact",
      },
    ],
  },
];

export const legalLinks: LinkGroup["links"] = [
  { title: "Terms of Service", href: "/terms" },
  { title: "Privacy Policy", href: "/privacy" },
  { title: "Refund Policy", href: "/refund" },
  { title: "Legal Notice", href: "/imprint", keywords: "imprint" },
];

export const isExternal = (href: string) => /^(https?|mailto):/.test(href);
