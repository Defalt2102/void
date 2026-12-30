import MCPClientSetup from "@/components/app/MCPClientSetup";
import HomeCTASection from "@/components/home/HomeCTASection";
import HomeFAQSection, { FAQProps } from "@/components/home/HomeFAQSections";
import HomeFooter from "@/components/home/HomeFooter";
import HomeLayout from "@/components/home/HomeLayout";
import DiscordIcon from "@/components/icons/DiscordIcon";
import DiscordReplyMockup from "@/components/landing/DiscordReplyMockup";
import ConnectionMockup from "@/components/landing/ConnectionMockup";
import MCPSessionMockup, {
  MCPSession,
} from "@/components/landing/MCPSessionMockup";
import HeroActions, { Tags } from "@/components/landing/HeroActions";
import Points from "@/components/landing/Points";
import { StepList } from "@/components/landing/Steps";
import { welcomeDemo } from "@/components/site/demos";
import FlowDemo from "@/components/site/FlowDemo";
import Reveal from "@/components/site/Reveal";
import { PageHero, Section, SectionHeading } from "@/components/site/Section";
import SiteBlock from "@/components/site/SiteBlock";
import env from "@/lib/env/client";
import { faqJsonLd } from "@/lib/seo";
import {
  CheckIcon,
  CodeIcon,
  HistoryIcon,
  LayoutTemplateIcon,
  PencilLineIcon,
  PlugIcon,
  SparklesIcon,
  UserRoundIcon,
  WrenchIcon,
  XIcon,
} from "lucide-react";
import Link from "next/link";
import { ComponentType } from "react";
import { toast } from "sonner";

const session: MCPSession = {
  prompt:
    "When someone joins, give them the Member role and welcome them in #welcome.",
  calls: [
    { tool: "list_roles", result: "Found @Member" },
    { tool: "list_channels", result: "Found #welcome" },
    { tool: "get_blocks", result: "Looked up 3 blocks" },
    { tool: "create_event_listener", result: "Created Welcome new members" },
  ],
  answer:
    "Added an event listener that gives new members @Member and welcomes them in #welcome. It's live in your server.",
};

const clients = [
  "Claude",
  "ChatGPT",
  "Claude Code",
  "Codex",
  "Cursor",
  "VS Code",
];

const steps = [
  {
    title: "Add Voidlink to your client",
    description:
      "Paste Voidlink's URL into Claude, ChatGPT, Claude Code, or Codex. Cursor and a few others use an API token instead.",
  },
  {
    title: "Sign in and pick its access",
    description:
      "Choose which apps the client can use, and whether it can change them or only read them.",
  },
  {
    title: "Describe your bot",
    description:
      "Ask for a command or an event in plain words. The client builds the flow, Voidlink checks it, and it goes live in your server.",
  },
];

const examples: {
  icon: ComponentType<{ className?: string }>;
  label: string;
  prompt: string;
  description: string;
}[] = [
  {
    icon: SparklesIcon,
    label: "Build",
    prompt:
      "Add a /poll command with a question and up to four options, and buttons to vote.",
    description:
      "Creates the command, the message with its buttons, and a flow for each button.",
  },
  {
    icon: WrenchIcon,
    label: "Fix",
    prompt: "Why does my /ticket command fail? Check the logs and fix it.",
    description:
      "Reads your app's logs, finds the block that failed, and fixes its settings.",
  },
  {
    icon: PencilLineIcon,
    label: "Change",
    prompt: "Make all of my moderation commands log to #mod-log.",
    description:
      "Looks up your channels and changes every flow that needs it, in one go.",
  },
  {
    icon: DiscordIcon,
    label: "Discord API",
    prompt: "Create an #announcements channel that only @Staff can post in.",
    description:
      "With an API token, it sends the requests to Discord as your bot, for things that don't need a flow.",
  },
];

const comparison = [
  {
    feature: "Hosting",
    code: "A server you pay for and keep running",
    kite: "24/7 on Voidlink's servers",
  },
  {
    feature: "Changes",
    code: "Edit the code and deploy it again",
    kite: "Ask the client, or edit the flow yourself",
  },
  {
    feature: "Buttons, modals, and variables",
    code: "Code the client writes and you debug",
    kite: "Built-in blocks that Voidlink checks",
  },
  {
    feature: "When it breaks",
    code: "Logs on your server, if you set them up",
    kite: "Logs in the dashboard that the client can read",
  },
];

const extras = [
  {
    icon: LayoutTemplateIcon,
    title: "Templates to start from",
    description:
      "Add verification, modmail, or giveaways from the Marketplace and ask the client to change it for your server.",
  },
  {
    icon: UserRoundIcon,
    title: "Your own bot",
    description:
      "The bot is your own Discord application with your name and avatar. You can replace Voidlink's default status with your own.",
  },
  {
    icon: CodeIcon,
    title: "Open source",
    description:
      "Voidlink's code is on GitHub. You can see how your bot runs, or host Voidlink yourself.",
  },
];

const controls = [
  {
    title: "Read-only access",
    description:
      "The client can look at your apps and logs without changing anything.",
  },
  {
    title: "Only some apps",
    description:
      "Give a client only the apps you pick. It doesn't see the rest.",
  },
  {
    title: "Every change logged",
    description:
      "Requests to Discord with an API token show up in your app's logs and the server's audit log with the token's name.",
  },
];

const faqs: FAQProps[] = [
  {
    question: "What is an MCP server?",
    answer:
      "MCP, the Model Context Protocol, is a standard way for AI clients to use tools of other apps. Voidlink's MCP server gives clients tools to read and build your Discord bot, like listing your commands or adding a block to a flow.",
  },
  {
    question: "Which AI clients work with Voidlink?",
    answer:
      "Claude, ChatGPT, Claude Code, Codex, and VS Code connect by signing in to Voidlink. Cursor, OpenCode, Antigravity, Gemini CLI, Devin Desktop and other clients that connect to remote MCP servers use an API token instead.",
  },
  {
    question: "Does it cost anything?",
    answer:
      "No. Voidlink hosts your bot 24/7 for free, and the MCP server works on every plan without using credits. The flows it builds use credits when they run, like any other flow, and the free plan has 999,999 a month.",
  },
  {
    question: "Why not have Claude Code or Codex write a discord.js bot?",
    answer:
      "You can, but then you host the bot yourself and keep it running, and only someone who reads the code can change it. With Voidlink, the bot runs on Voidlink's servers for free, and anyone on your team can open what the client built in the editor and change it.",
  },
  {
    question: "Is it safe to let an AI change my bot?",
    answer:
      "You choose what each client can do, and every change can be undone from the history. Voidlink tells the client to only delete or disable things you asked for. If you use an API token, keep it private, because anyone who has it can control your bot.",
  },
  {
    question: "Do I need to host the bot myself?",
    answer:
      "No. Voidlink runs your bot 24/7. The AI client only builds and changes it, so the bot keeps running when you close the client.",
  },
];

function copy(text: string) {
  navigator.clipboard
    .writeText(text)
    .then(() => toast.success("Copied to clipboard!"))
    .catch(() => toast.error("Failed to copy, use ctrl + c instead"));
}

export default function DiscordMCPServerPage() {
  return (
    <HomeLayout
      title="Discord MCP server for Claude, ChatGPT, Claude Code, and Codex"
      description="Connect Claude, ChatGPT, Claude Code, or Codex to Voidlink's MCP server and let AI build the commands and events of your Discord bot. Voidlink hosts the bot for you."
      jsonLd={[faqJsonLd(faqs)]}
    >
      <PageHero
        title="Build your Discord bot from Claude or ChatGPT"
        intro="Connect your AI client to Voidlink, describe what your bot should do, and it builds the commands, event listeners, and messages. Voidlink runs the bot 24/7, so there's nothing to deploy or host."
        actions={
          <>
            <HeroActions
              secondary={{
                label: "Read the MCP guide",
                href: `${env.NEXT_PUBLIC_DOCS_LINK}/guides/mcp`,
              }}
            />
            <div className="w-full [&>*]:mt-2">
              <Tags label="Works with" tags={clients} />
            </div>
          </>
        }
        aside={
          <>
            <MCPSessionMockup session={session} />
            <div className="ml-auto mt-3 max-w-sm">
              <div className="flex items-center gap-2 pb-3 pl-6 text-sm text-muted-foreground">
                <DiscordIcon className="size-4 text-[#5865f2]" />A minute later,
                in your server
              </div>
              <DiscordReplyMockup
                event="Alex joined the server."
                content="Welcome to the server, @Alex!"
              />
            </div>
          </>
        }
      />

      <Section
        id="setup"
        className="grid grid-cols-1 items-center gap-12 lg:grid-cols-[2fr_3fr]"
      >
        <div>
          <SectionHeading title="Set it up in two minutes" />
          <StepList steps={steps} />
        </div>
        <Reveal className="min-w-0">
          <SiteBlock
            title="Connect your client"
            icon={PlugIcon}
            bodyClassName="p-5"
          >
            <MCPClientSetup
              url={`${env.NEXT_PUBLIC_SITE_URL}/api/mcp`}
              copy={copy}
            />
            <p className="mt-4 border-t pt-4 text-sm text-muted-foreground">
              For clients that need a token, Voidlink shows their setup when you
              create one under API tokens. New to this? Follow the guide for{" "}
              <Link
                href="/guides/make-a-discord-bot-with-claude"
                className="text-primary hover:underline"
              >
                Claude
              </Link>{" "}
              or{" "}
              <Link
                href="/guides/make-a-discord-bot-with-chatgpt"
                className="text-primary hover:underline"
              >
                ChatGPT
              </Link>
              .
            </p>
          </SiteBlock>
        </Reveal>
      </Section>

      <Section>
        <SectionHeading title="Ask for anything your bot should do">
          The client sees your commands, logs, channels, and roles, and looks up
          how each block works before it uses it.
        </SectionHeading>
        <Reveal
          as="ul"
          stagger
          className="grid grid-cols-1 gap-4 md:grid-cols-2"
        >
          {examples.map((example) => (
            <li key={example.label} className="site-card p-6">
              <h3 className="flex items-center gap-2.5 font-semibold">
                <example.icon className="size-5 text-primary" />
                {example.label}
              </h3>
              <p className="mt-4 rounded-xl rounded-tl-sm bg-muted px-4 py-3 font-medium">
                {example.prompt}
              </p>
              <p className="mt-3 text-muted-foreground">
                {example.description}
              </p>
            </li>
          ))}
        </Reveal>
        <div className="mt-6 flex flex-col gap-3 text-muted-foreground md:flex-row md:gap-10">
          <div className="flex items-center gap-2">
            <HistoryIcon className="size-5 flex-none text-primary" />
            Every change is kept in the history, so you can restore it.
          </div>
          <div className="flex items-center gap-2">
            <SparklesIcon className="size-5 flex-none text-primary" />
            Uses your client&apos;s model, not your credits.
          </div>
        </div>
      </Section>

      <Section>
        <SectionHeading title="Why not have it write code?">
          Claude Code and Codex can write a discord.js or discord.py bot too.
          Then you need a server that runs it, and every change goes through the
          code. On Voidlink, the client builds flows that Voidlink runs, and you
          can open them in the editor and change them yourself.
        </SectionHeading>
        <div className="grid grid-cols-1 items-start gap-4 lg:grid-cols-2">
          <Reveal className="site-card overflow-hidden">
            <div className="grid grid-cols-2 border-b font-semibold">
              <div className="px-5 py-3 text-muted-foreground">
                A bot in code
              </div>
              <div className="bg-primary/10 px-5 py-3 text-primary">
                Voidlink
              </div>
            </div>
            {comparison.map((row) => (
              <div key={row.feature} className="border-b last:border-b-0">
                <h3 className="px-5 pt-4 text-sm font-semibold">
                  {row.feature}
                </h3>
                <div className="grid grid-cols-2">
                  <div className="flex gap-2 px-5 pb-4 pt-2 text-muted-foreground">
                    <XIcon className="mt-1 size-4 flex-none" />
                    {row.code}
                  </div>
                  <div className="flex gap-2 px-5 pb-4 pt-2">
                    <CheckIcon className="mt-1 size-4 flex-none text-primary" />
                    {row.kite}
                  </div>
                </div>
              </div>
            ))}
          </Reveal>
          <Reveal className="min-w-0">
            <FlowDemo demo={welcomeDemo} />
            <p className="mt-3 flex items-center gap-2 text-sm text-muted-foreground">
              <PencilLineIcon className="size-4 flex-none text-primary" />
              What the client built, as the blocks you see in Voidlink&apos;s
              editor
            </p>
          </Reveal>
        </div>
        <div className="mt-4">
          <Points points={extras} />
        </div>
      </Section>

      <Section className="grid grid-cols-1 items-center gap-12 lg:grid-cols-2">
        <div>
          <SectionHeading title="You decide what it can touch">
            Each client has its own access, so it only gets what you give it.
            Disconnect it under API tokens and it loses access right away.
          </SectionHeading>
          <ul className="space-y-4">
            {controls.map((control) => (
              <li key={control.title} className="flex gap-3">
                <CheckIcon className="mt-0.5 size-5 flex-none text-primary" />
                <span>
                  <span className="font-semibold">{control.title}.</span>{" "}
                  <span className="text-muted-foreground">
                    {control.description}
                  </span>
                </span>
              </li>
            ))}
          </ul>
        </div>
        <Reveal className="min-w-0">
          <ConnectionMockup client="Claude" origin="claude.ai" />
        </Reveal>
      </Section>

      <HomeFAQSection faqs={faqs} />
      <HomeCTASection light />
      <HomeFooter />
    </HomeLayout>
  );
}
