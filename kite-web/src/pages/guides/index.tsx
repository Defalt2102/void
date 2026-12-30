import HomeCTASection from "@/components/home/HomeCTASection";
import HomeFooter from "@/components/home/HomeFooter";
import HomeLayout from "@/components/home/HomeLayout";
import Reveal from "@/components/site/Reveal";
import {
  ArrowLink,
  PageHero,
  Section,
  SectionHeading,
  siteWidth,
} from "@/components/site/Section";
import env from "@/lib/env/client";
import { cn } from "@/lib/utils";
import {
  ArrowRightIcon,
  BlocksIcon,
  BotIcon,
  Gamepad2Icon,
  MessageCircleIcon,
  PlugIcon,
  ShieldIcon,
  SparklesIcon,
  TrophyIcon,
  UserPlusIcon,
  UserSearchIcon,
  WandSparklesIcon,
} from "lucide-react";
import Link from "next/link";

const guides = [
  {
    icon: BlocksIcon,
    title: "How to make a Discord bot without coding",
    description:
      "Create a Discord application, add it to Voidlink and build your first slash command in the editor.",
    href: "/guides/how-to-make-a-discord-bot",
  },
  {
    icon: SparklesIcon,
    title: "How to make a Discord bot with Claude",
    description:
      "Connect Claude to Voidlink and let it build the commands and events of your bot.",
    href: "/guides/make-a-discord-bot-with-claude",
  },
  {
    icon: BotIcon,
    title: "How to make a Discord bot with ChatGPT",
    description:
      "Connect ChatGPT to Voidlink and describe your bot instead of copying code.",
    href: "/guides/make-a-discord-bot-with-chatgpt",
  },
];

const bots = [
  {
    title: "Moderation bot",
    href: "/discord-moderation-bot",
    icon: ShieldIcon,
  },
  { title: "Welcome bot", href: "/discord-welcome-bot", icon: UserPlusIcon },
  { title: "Leveling bot", href: "/discord-leveling-bot", icon: TrophyIcon },
  { title: "AI bot", href: "/ai-discord-bot", icon: MessageCircleIcon },
  {
    title: "AI bot maker",
    href: "/ai-discord-bot-maker",
    icon: WandSparklesIcon,
  },
  { title: "ER:LC bot", href: "/erlc-discord-bot", icon: Gamepad2Icon },
  {
    title: "Roblox ranking bot",
    href: "/roblox-ranking-bot",
    icon: UserSearchIcon,
  },
  { title: "Discord MCP server", href: "/discord-mcp-server", icon: PlugIcon },
];

export default function GuidesPage() {
  return (
    <HomeLayout
      title="Discord bot guides"
      description="Step-by-step guides for making your own Discord bot for free. Build it without code, or let Claude or ChatGPT build it."
    >
      <PageHero
        title="Discord bot guides"
        intro="Make your own Discord bot, step by step. Build it in Voidlink's editor, or let Claude or ChatGPT build it for you."
      />

      <ul className={cn(siteWidth, "grid gap-4 pb-14 md:grid-cols-3")}>
        {guides.map((guide) => (
          <li key={guide.href}>
            <Link
              href={guide.href}
              className="site-card site-card-link group flex h-full flex-col p-6 outline-none focus-visible:ring-2 focus-visible:ring-ring"
            >
              <guide.icon className="h-7 w-7 text-primary" />
              <h2 className="mt-5 text-xl font-semibold">{guide.title}</h2>
              <p className="mt-2 flex-auto text-muted-foreground">
                {guide.description}
              </p>
              <span className="mt-6 flex items-center gap-1.5 font-medium text-primary">
                Read the guide
                <ArrowRightIcon className="h-4 w-4 transition-transform group-hover:translate-x-1" />
              </span>
            </Link>
          </li>
        ))}
      </ul>

      <Section>
        <SectionHeading
          title="What you can build next"
          action={
            <ArrowLink href={env.NEXT_PUBLIC_DOCS_LINK}>
              Read the documentation
            </ArrowLink>
          }
        >
          Each page shows the templates and blocks for one kind of bot. The
          documentation covers how every block and feature works.
        </SectionHeading>
        <Reveal
          as="ul"
          stagger
          className="grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-4"
        >
          {bots.map((bot) => (
            <li key={bot.href}>
              <Link
                href={bot.href}
                className="site-card site-card-link group flex items-center gap-3 px-4 py-4 font-medium outline-none focus-visible:ring-2 focus-visible:ring-ring"
              >
                <bot.icon className="h-5 w-5 flex-none text-primary" />
                {bot.title}
                <ArrowRightIcon className="ml-auto h-4 w-4 flex-none text-muted-foreground transition-transform group-hover:translate-x-1" />
              </Link>
            </li>
          ))}
        </Reveal>
      </Section>

      <HomeCTASection light />
      <HomeFooter />
    </HomeLayout>
  );
}
