import HomeCTASection from "@/components/home/HomeCTASection";
import HomeFAQSection, { FAQProps } from "@/components/home/HomeFAQSections";
import HomeFooter from "@/components/home/HomeFooter";
import HomeLayout from "@/components/home/HomeLayout";
import {
  MessageMockup,
  VariableMockup,
} from "@/components/home/HomeFeaturesSection";
import {
  ProfileMockup,
  rotatingStatuses,
} from "@/components/home/ProfileMockups";
import BlockList, { BlockCategory } from "@/components/site/BlockList";
import { askAiDemo, scheduleDemo, welcomeDemo } from "@/components/site/demos";
import FlowDemo from "@/components/site/FlowDemo";
import PageNav from "@/components/site/PageNav";
import Reveal from "@/components/site/Reveal";
import {
  ArrowLink,
  PageHero,
  Section,
  SectionHeading,
} from "@/components/site/Section";
import { Button } from "@/components/ui/button";
import { blockDefinitions } from "@/lib/blocks";
import { BlockDefinition } from "@/lib/blocks/types";
import env from "@/lib/env/client";
import { discordEventTypes } from "@/lib/flow/eventTypes";
import { faqJsonLd } from "@/lib/seo";
import { cn, formatInterval } from "@/lib/utils";
import { BillingPlan } from "@/lib/types/wire.gen";
import { fetchBundles, fetchPlans, withApiData } from "@/lib/apiData";
import {
  ArrowRightIcon,
  BotMessageSquareIcon,
  BrainIcon,
  CalculatorIcon,
  CircleDotIcon,
  ClockIcon,
  CoinsIcon,
  CookieIcon,
  DatabaseIcon,
  Gamepad2Icon,
  GiftIcon,
  GlobeIcon,
  HandHeartIcon,
  LayoutGridIcon,
  LayoutTemplateIcon,
  LucideIcon,
  MousePointerClickIcon,
  PlugIcon,
  Repeat2Icon,
  SendIcon,
  ServerIcon,
  ShieldIcon,
  SirenIcon,
  SplitIcon,
  SquareSlashIcon,
  TicketIcon,
  TrophyIcon,
  UserRoundIcon,
  UsersIcon,
  WebhookIcon,
  ZapIcon,
} from "lucide-react";
import { GetStaticProps } from "next";
import Link from "next/link";
import { ReactNode } from "react";

interface Point {
  title: string;
  description: string;
  href?: string;
  icon?: LucideIcon;
}

// What most people make, each linked to its template or landing page.
const starters: Point[] = [
  {
    title: "Moderation",
    description:
      "Ban, kick, and mute commands only your staff can use, plus AI that deletes spam.",
    href: "/discord-moderation-bot",
    icon: ShieldIcon,
  },
  {
    title: "AI chatbot",
    description:
      "Members ask your bot questions with /ask or by mentioning it.",
    href: "/ai-discord-bot",
    icon: BotMessageSquareIcon,
  },
  {
    title: "Welcome messages",
    description:
      "Greet new members in a channel you choose, and say goodbye when they leave.",
    href: "/discord-welcome-bot",
    icon: HandHeartIcon,
  },
  {
    title: "Leveling",
    description:
      "Members earn XP for chatting, with /rank, /leaderboard, and a reward role.",
    href: "/discord-leveling-bot",
    icon: TrophyIcon,
  },
  {
    title: "Economy",
    description:
      "Members collect coins with /daily and /work, and pay each other with /pay.",
    href: "/marketplace/economy",
    icon: CoinsIcon,
  },
  {
    title: "Giveaways",
    description:
      "A /giveaway command with an Enter button that picks random winners.",
    href: "/marketplace/giveaway",
    icon: GiftIcon,
  },
  {
    title: "Tickets and modmail",
    description: "Members open a ticket or DM your bot to reach your staff.",
    href: "/marketplace/categories/support",
    icon: TicketIcon,
  },
  {
    title: "ER:LC server",
    description:
      "Show your private server's players and run commands on it from Discord.",
    href: "/erlc-discord-bot",
    icon: SirenIcon,
  },
];

interface Props {
  blockCount: number;
  eventCount: number;
  categories: BlockCategory[];
  paidBlocks: string[];
  templates: {
    count: number;
    official: number;
    top: {
      id: string;
      name: string;
      description: string;
      installs: number;
    }[];
  } | null;
  // The limits of the free plan, or null when the page is built without the
  // plans.
  free: {
    servers: number;
    credits: number;
    collaborators: number;
    scheduleSeconds: number;
    // The cheapest plan that runs scheduled tasks more often.
    fasterSchedule: { plan: string; seconds: number } | null;
  } | null;
}

// The blocks come from their definitions, so the page lists every block the
// editor has without adding them to the page's bundle.
export const getStaticProps: GetStaticProps<Props> = async () => {
  const [bundles, plans] = await Promise.all([fetchBundles(), fetchPlans()]);

  const freePlan = (plans ?? []).find((p) => p?.default);
  // The export is built without the plans. Set status is the only block with
  // premium_feature that the free plan of nuggetguild.com has.
  const inFreePlan = (block: BlockDefinition) => {
    if (!block.premium_feature) return true;
    if (!freePlan) return block.premium_feature === "rotating_status";
    const key = `feature_${block.premium_feature}` as keyof BillingPlan;
    return freePlan[key] === true;
  };
  const paidPlans = (plans ?? [])
    .flatMap((p) => (p && !p.hidden && !p.default ? [p] : []))
    .sort((a, b) => a.price - b.price);
  const planFor = (block: BlockDefinition) => {
    if (!block.premium_feature || inFreePlan(block)) return null;
    const key = `feature_${block.premium_feature}` as keyof BillingPlan;
    const plan = paidPlans.find((p) => p[key] === true);
    if (!plan) return null;
    return plan === paidPlans[paidPlans.length - 1]
      ? plan.title
      : `${plan.title} and up`;
  };

  const fasterSchedule =
    freePlan &&
    paidPlans.find(
      (p) =>
        p.feature_min_schedule_interval_seconds <
        freePlan.feature_min_schedule_interval_seconds
    );
  const free: Props["free"] = freePlan
    ? {
        servers: freePlan.feature_max_guilds,
        credits: freePlan.feature_usage_credits_per_month,
        collaborators: freePlan.feature_max_collaborators,
        scheduleSeconds: freePlan.feature_min_schedule_interval_seconds,
        fasterSchedule: fasterSchedule
          ? {
              plan: fasterSchedule.title,
              seconds: fasterSchedule.feature_min_schedule_interval_seconds,
            }
          : null,
      }
    : null;

  // Blocks without a category are only created with other blocks, like the
  // branches of a condition, and aren't in the block list of the editor.
  const listed = blockDefinitions.filter((b) => b.category);
  const categories: Props["categories"] = [];
  for (const block of listed) {
    let category = categories.find((c) => c.title === block.category);
    if (!category) {
      category = { title: block.category!, blocks: [] };
      categories.push(category);
    }
    category.blocks.push({
      title: block.title,
      description: sentence(block.description),
      href: `${env.NEXT_PUBLIC_DOCS_LINK}/reference/blocks/${docsFolder(
        block.type
      )}/${block.type}`,
      plan: planFor(block),
    });
  }

  // Only Voidlink's own templates are listed by name, since the text of the
  // others is up to their authors.
  const templates = bundles && {
    count: bundles.length,
    official: bundles.filter((b) => b.official).length,
    top: bundles
      .filter((b) => b.official)
      .sort((a, b) => b.install_count - a.install_count)
      .slice(0, 6)
      .map((b) => ({
        id: b.id,
        name: b.listing?.name ?? b.name,
        description: b.listing?.description ?? b.description,
        installs: b.install_count,
      })),
  };

  return withApiData({
    blockCount: listed.length,
    eventCount: discordEventTypes.length,
    categories,
    paidBlocks: listed.filter((b) => !inFreePlan(b)).map((b) => b.title),
    templates,
    free,
  });
};

// The folders of the block reference in kite-docs.
function docsFolder(type: string) {
  if (type.startsWith("control_") || type.startsWith("suspend_wait_"))
    return "controls";
  if (type.startsWith("entry_")) return "entries";
  if (type.startsWith("option_")) return "options";
  return "actions";
}

function sentence(text: string) {
  return /[.!?]$/.test(text) ? text : `${text}.`;
}

function list(items: string[]) {
  if (items.length < 3) return items.join(" and ");
  return `${items.slice(0, -1).join(", ")}, and ${items[items.length - 1]}`;
}

export default function FeaturesPage({
  blockCount,
  eventCount,
  categories,
  paidBlocks,
  templates,
  free,
}: Props) {
  const every = (seconds: number) =>
    seconds === 60 ? "every minute" : `every ${formatInterval(seconds)}`;

  const sections: {
    // The anchor of the section, and its name in the page's own menu.
    id: string;
    label: string;
    heading: string;
    body?: string;
    points: Point[];
    visual?: ReactNode;
    more?: { label: string; href: string };
  }[] = [
    {
      id: "triggers",
      label: "Triggers",
      heading: "Start a flow from a command, a button, or an event",
      visual: <FlowDemo demo={scheduleDemo} />,
      body: "Each command and event listener is a flow of blocks. It starts when one of these happens.",
      points: [
        {
          title: "Slash commands",
          icon: SquareSlashIcon,
          description:
            "Commands take arguments, like a user, role, channel, number, text, or file. You decide who can use each command, where it works, and how long the cooldown is.",
        },
        {
          title: "Buttons, select menus, and modals",
          icon: MousePointerClickIcon,
          description:
            "Add them to a message and run a flow when a member uses one. Modals ask members to fill in a form.",
        },
        {
          title: `${eventCount} Discord events`,
          icon: ZapIcon,
          description:
            "Run a flow without a command when messages are sent, edited, or deleted, when members join or leave, on reactions, boosts, direct messages, and audit log entries, and when your bot joins or leaves a server.",
        },
        {
          title: "Scheduled tasks",
          icon: ClockIcon,
          description:
            "Run a flow on a schedule, like a daily reminder." +
            (free
              ? ` The free plan runs them ${every(
                  free.scheduleSeconds
                )} at most${
                  free.fasterSchedule
                    ? `, and Voidlink ${free.fasterSchedule.plan} ${every(
                        free.fasterSchedule.seconds
                      )}`
                    : ""
                }.`
              : ""),
        },
        {
          title: "Webhooks",
          icon: WebhookIcon,
          description:
            "Start a flow from another website or service, like a store that tells your bot about a new order.",
        },
      ],
    },
    {
      id: "messages",
      label: "Messages",
      heading: "Design messages and see them the way Discord shows them",
      body: "The message editor shows your message as it will look in Discord while you build it.",
      visual: <MessageMockup />,
      points: [
        {
          title: "Embeds and placeholders",
          icon: LayoutTemplateIcon,
          description:
            "Titles, colors, images, and fields. Placeholders fill in things like the member's name when the bot sends it.",
        },
        {
          title: "Discord's newer layouts",
          icon: LayoutGridIcon,
          description:
            "Containers, sections, and image galleries, next to classic embeds.",
        },
        {
          title: "Send it from anywhere",
          icon: SendIcon,
          description:
            "A command or event sends it, or you post it to a channel or forum from the dashboard.",
        },
      ],
    },
    {
      id: "logic",
      label: "Logic",
      heading: "Conditions, loops, and stored variables for the logic",
      visual: <VariableMockup />,
      body: "Conditions and loops cost no credits, and neither does getting servers, channels, members, messages, or stored variables.",
      points: [
        {
          title: "Conditions",
          icon: SplitIcon,
          description:
            "If, comparison, role, user, and channel conditions run other blocks depending on who used the command and what they entered.",
        },
        {
          title: "Loops",
          icon: Repeat2Icon,
          description:
            "Run a set of blocks a number of times, and exit the loop early once you're done.",
        },
        {
          title: "Stored variables",
          icon: DatabaseIcon,
          description:
            "Keep points, counts, and settings for each member or server between runs. One block sets a value, adds to it, or subtracts from it.",
        },
        {
          title: "Math, random values, and tables",
          icon: CalculatorIcon,
          description:
            "Calculate Value does math, Generate Random Value picks a number or an item from a list, and Lookup Value finds a value in a table.",
        },
      ],
    },
    {
      id: "ai",
      label: "AI",
      heading: "AI your bot can use, and AI that can build it",
      visual: <FlowDemo demo={askAiDemo} />,
      points: [
        {
          title: "AI blocks",
          icon: BrainIcon,
          description:
            "Ask AI answers questions, Search the Web looks things up, and AI Translate translates messages. AI Check, AI Choice, and AI Score sort messages, like spam or questions for your staff. They cost credits.",
          href: "/ai-discord-bot",
        },
        {
          title: "MCP server",
          icon: PlugIcon,
          description:
            "Build and change your bot from Claude, ChatGPT, Codex, Cursor, or VS Code.",
          href: "/discord-mcp-server",
        },
      ],
    },
    {
      id: "integrations",
      label: "Integrations",
      heading: "Blocks for ER:LC, Roblox, and other services",
      points: [
        {
          title: "ER:LC",
          icon: SirenIcon,
          description:
            "Get the players and status of your private server and run commands on it, with your server key.",
          href: "/erlc-discord-bot",
        },
        {
          title: "Roblox",
          icon: Gamepad2Icon,
          description:
            "Look up Roblox users, rank members of your Roblox group, answer join requests, and find who verified with Bloxlink.",
          href: "/roblox-ranking-bot",
        },
        {
          title: "Cookie API",
          icon: CookieIcon,
          description:
            "Make transcripts of channels, captchas, cards, and QR codes, and check Minecraft players.",
          href: "/cookie-api",
        },
        {
          title: "Any other website",
          icon: GlobeIcon,
          description:
            "Send API Request gets data from another website or sends it there. Discord API Request does anything Discord allows that has no block yet.",
        },
      ],
    },
    {
      id: "hosting",
      label: "Hosting",
      heading: "Hosted 24/7 with your bot's own name and status",
      more: { label: "Limits and credits", href: "/pricing" },
      visual: (
        <div className="mx-auto max-w-sm">
          <ProfileMockup statuses={rotatingStatuses} />
        </div>
      ),
      points: [
        {
          title: "Always online",
          icon: ServerIcon,
          description:
            "Voidlink hosts your bot 24/7, whether it's used or not." +
            (free
              ? ` On the free plan, it can be in up to ${free.servers.toLocaleString(
                  "en-US"
                )} servers.`
              : ""),
          href: "/discord-bot-hosting",
        },
        {
          title: "Your own status",
          icon: CircleDotIcon,
          description:
            'Replace the default "Powered by nuggetguild.com" status with your own on every plan.',
        },
        {
          title: "Rotating status and animated avatar",
          icon: UserRoundIcon,
          description:
            "Rotate through up to 10 statuses, and give your bot an animated avatar and banner. Both are part of the free plan.",
        },
        {
          title: "Collaborators",
          icon: UsersIcon,
          description: free
            ? `Up to ${free.collaborators} people, including you, can edit the same bot on the free plan.`
            : "Invite others to edit the same bot with you.",
        },
      ],
    },
  ];

  const faqs: FAQProps[] = [
    {
      question: "How many blocks does Voidlink have?",
      answer: `${blockCount}. They're all listed on this page, grouped like in the editor, and each one has a page in the docs.`,
    },
    {
      question: "Does Voidlink have variables, conditions, and loops?",
      answer:
        "Yes. Stored variables keep data for each member or server between runs. Conditions and loops are blocks like any other, and they cost no credits.",
    },
    {
      question: "Can I make a leveling or economy bot with Voidlink?",
      answer:
        "Yes. The Leveling template in the Marketplace gives members XP for chatting, with level-up messages, a reward role, /rank, and /leaderboard. The Economy template adds coins with /daily, /work, /pay, and /richest.",
    },
    {
      question: "Can I make a ticket bot with Voidlink?",
      answer:
        "Yes. Build a button that creates a channel for each ticket. Or add the Modmail template, which lets members DM your bot to reach your staff.",
    },
    {
      question: "Which features are free?",
      answer: `Every block works on the free plan except ${list(
        paidBlocks
      )}. Most actions cost 1 credit${
        free
          ? `, and the free plan has ${free.credits.toLocaleString(
              "en-US"
            )} credits a month`
          : ""
      }.`,
    },
    {
      question: "Is Voidlink open source?",
      answer:
        "Yes. Voidlink's code is on GitHub under the AGPL-3.0 license, so you can see how your bot runs or host Voidlink yourself.",
    },
  ];

  const nav = [
    { id: "starters", label: "Popular bots" },
    ...sections.slice(0, 4),
    ...(templates ? [{ id: "templates", label: "Templates" }] : []),
    ...sections.slice(4),
    { id: "blocks", label: "All blocks" },
  ].map(({ id, label }) => ({ id, label }));

  return (
    <HomeLayout
      title="Voidlink features: every block of the free Discord bot maker"
      description={`Voidlink has ${blockCount} blocks for Discord bot commands and events, with conditions, loops, stored variables, AI, and ${
        templates ? `${templates.count} ` : ""
      }templates. See what the free plan includes.`}
      jsonLd={[faqJsonLd(faqs)]}
    >
      <PageHero
        title="What your Discord bot can do with Voidlink"
        intro={`Voidlink has ${blockCount} blocks that you connect into commands and event listeners. They send messages, manage members and roles, use AI, and keep data between runs. Your bot is online 24/7.`}
        actions={
          <>
            <Button asChild size="lg">
              <Link href="/apps">Start building</Link>
            </Button>
            <Button asChild size="lg" variant="outline">
              <Link href="/showcase">See examples</Link>
            </Button>
          </>
        }
        aside={<FlowDemo demo={welcomeDemo} />}
      />

      {/* The menu stays next to these sections and leaves with them. */}
      <div>
        <PageNav items={nav} />

        <Section id="starters">
          <SectionHeading
            title="Start with the bot you need"
            action={<ArrowLink href="/marketplace">Browse templates</ArrowLink>}
          >
            Most people start with one of these. Each one links to a template
            you can add in a few clicks, or a page that shows how to build it.
          </SectionHeading>
          <Reveal
            stagger
            className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4"
          >
            {starters.map((starter) => (
              <LinkCard key={starter.title} point={starter} />
            ))}
          </Reveal>
        </Section>

        {sections.slice(0, 4).map((section, i) => (
          <PointsSection key={section.id} {...section} flip={i % 2 === 1} />
        ))}

        {templates && (
          <Section id="templates">
            <SectionHeading
              title="Templates to start from instead of an empty bot"
              action={
                <ArrowLink href="/marketplace">
                  Browse all {templates.count} templates
                </ArrowLink>
              }
            >
              {templates.official < templates.count
                ? `The Marketplace has ${templates.count} templates, ${
                    templates.official
                  } made by Voidlink and ${
                    templates.count - templates.official
                  } from the community.`
                : `The Marketplace has ${templates.count} templates made by Voidlink.`}{" "}
              Adding one gives you normal commands and event listeners that you
              can change. These are added the most.
            </SectionHeading>
            <Reveal
              stagger
              className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3"
            >
              {templates.top.map((t) => (
                <LinkCard
                  key={t.id}
                  point={{
                    title: t.name,
                    description: sentence(t.description),
                    href: `/marketplace/${t.id}`,
                  }}
                />
              ))}
            </Reveal>
          </Section>
        )}

        {sections.slice(4).map((section) => (
          <PointsSection key={section.id} {...section} />
        ))}

        <Section id="blocks">
          <SectionHeading title={`All ${blockCount} blocks`}>
            Every block of the editor, in the groups of its block list. Search
            for what you need, or click a block for its page in the docs.
          </SectionHeading>
          <BlockList categories={categories} />
        </Section>
      </div>

      <HomeFAQSection faqs={faqs} />
      <HomeCTASection light />
      <HomeFooter />
    </HomeLayout>
  );
}

// A card that is a link as a whole.
function LinkCard({ point }: { point: Point }) {
  return (
    <Link
      href={point.href!}
      className="site-card site-card-link group/card flex flex-col p-5 outline-none focus-visible:ring-2 focus-visible:ring-ring"
    >
      <span className="flex items-center gap-3">
        {point.icon && (
          <span className="grid h-9 w-9 flex-none place-items-center rounded-lg bg-primary/10 text-primary">
            <point.icon className="h-5 w-5" />
          </span>
        )}
        <span className="font-semibold">{point.title}</span>
        <ArrowRightIcon className="ml-auto h-4 w-4 flex-none text-muted-foreground transition-transform group-hover/card:translate-x-1 group-hover/card:text-primary" />
      </span>
      <span className="mt-3 text-sm text-muted-foreground">
        {point.description}
      </span>
    </Link>
  );
}

// With a visual, the points are a list next to it. Without one, they're cards.
function PointsSection({
  id,
  heading,
  body,
  points,
  visual,
  more,
  flip,
}: {
  id: string;
  heading: string;
  body?: string;
  points: Point[];
  visual?: ReactNode;
  // A page that tells more, linked below the points.
  more?: { label: string; href: string };
  // The visual goes on the left.
  flip?: boolean;
}) {
  const moreLink = more && (
    <ArrowLink href={more.href} className="mt-7">
      {more.label}
    </ArrowLink>
  );
  return (
    <Section id={id}>
      <SectionHeading title={heading}>{body}</SectionHeading>
      {visual ? (
        <div
          className={cn(
            "grid grid-cols-1 items-center gap-10 lg:gap-14",
            flip
              ? "lg:grid-cols-[minmax(0,2fr)_minmax(0,3fr)]"
              : "lg:grid-cols-[minmax(0,3fr)_minmax(0,2fr)]"
          )}
        >
          <div>
            <PointList points={points} />
            {moreLink}
          </div>
          <Reveal
            className={cn("mx-auto w-full max-w-lg", flip && "lg:order-first")}
          >
            {visual}
          </Reveal>
        </div>
      ) : (
        <>
          <Reveal
            stagger
            className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4"
          >
            {points.map((point) =>
              point.href ? (
                <LinkCard key={point.title} point={point} />
              ) : (
                <div key={point.title} className="site-card p-5">
                  <h3 className="flex items-center gap-3 font-semibold">
                    {point.icon && (
                      <span className="grid h-9 w-9 flex-none place-items-center rounded-lg bg-primary/10 text-primary">
                        <point.icon className="h-5 w-5" />
                      </span>
                    )}
                    {point.title}
                  </h3>
                  <p className="mt-3 text-sm text-muted-foreground">
                    {point.description}
                  </p>
                </div>
              )
            )}
          </Reveal>
          {moreLink}
        </>
      )}
    </Section>
  );
}

function PointList({ points }: { points: Point[] }) {
  return (
    <Reveal
      as="ul"
      stagger
      className={cn(
        "grid grid-cols-1 gap-x-8 gap-y-7",
        points.length > 2 && "sm:grid-cols-2"
      )}
    >
      {points.map((point) => (
        <li key={point.title} className="flex gap-4">
          {point.icon && (
            <span className="grid h-9 w-9 flex-none place-items-center rounded-lg bg-primary/10 text-primary">
              <point.icon className="h-5 w-5" />
            </span>
          )}
          <div className="min-w-0">
            <h3 className="pt-1.5 font-semibold leading-6">
              {point.href ? (
                <ArrowLink href={point.href}>{point.title}</ArrowLink>
              ) : (
                point.title
              )}
            </h3>
            <p className="text-muted-foreground">{point.description}</p>
          </div>
        </li>
      ))}
    </Reveal>
  );
}
