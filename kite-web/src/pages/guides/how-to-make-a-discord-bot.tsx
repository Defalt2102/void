import YouTubeEmbed from "@/components/common/YouTubeEmbed";
import HomeCTASection from "@/components/home/HomeCTASection";
import HomeFAQSection from "@/components/home/HomeFAQSections";
import HomeFooter from "@/components/home/HomeFooter";
import HomeLayout from "@/components/home/HomeLayout";
import CreateAppMockup from "@/components/landing/CreateAppMockup";
import DevPortalMockup from "@/components/landing/DevPortalMockup";
import DiscordReplyMockup from "@/components/landing/DiscordReplyMockup";
import { GuideProse } from "@/components/landing/AIClientGuide";
import GuideHero from "@/components/landing/GuideHero";
import GuideStep from "@/components/landing/GuideStep";
import Points from "@/components/landing/Points";
import { helloDemo } from "@/components/site/demos";
import FlowDemo from "@/components/site/FlowDemo";
import { Section, SectionHeading } from "@/components/site/Section";
import { Button } from "@/components/ui/button";
import env from "@/lib/env/client";
import { faqJsonLd } from "@/lib/seo";
import { ShieldIcon, SparklesIcon, UserPlusIcon } from "lucide-react";
import Link from "next/link";

const steps = [
  "Create a Discord application",
  "Add your bot to Voidlink",
  "Build your first command",
  "Try it in Discord",
];

const faqs = [
  {
    question: "Can I make a Discord bot for free?",
    answer:
      "Yes. Creating a Discord application is free, and Voidlink builds and hosts your bot for free. The free plan includes 999,999 credits per month and up to 100 servers.",
  },
  {
    question: "Do I need to know how to code to make a Discord bot?",
    answer:
      "No. With a bot maker like Voidlink you build commands by connecting blocks. You only need code if you want to write and host the bot yourself.",
  },
  {
    question: "How long does it take to make a Discord bot?",
    answer:
      "Creating the application and your first command takes about 10 minutes. New commands can take up to a minute to show up in Discord.",
  },
  {
    question: "Can I make a Discord bot on my phone?",
    answer:
      "You can create the application and add it to Voidlink on your phone. Voidlink's editor works best on a computer, because you drag and connect blocks.",
  },
];

// The video only loads on click, so this is how search engines know it's
// part of the page.
const videoJsonLd = {
  "@context": "https://schema.org",
  "@type": "VideoObject",
  name: "Free Discord Bot Creator (No Code) + AI | Voidlink Crash Course",
  description:
    "TroubleChute shows how to create a Discord bot with Voidlink, from the Developer Portal to your first commands.",
  thumbnailUrl: "https://i.ytimg.com/vi/2-y-6Tf7xDA/hqdefault.jpg",
  uploadDate: "2025-05-23T08:35:35-07:00",
  embedUrl: "https://www.youtube-nocookie.com/embed/2-y-6Tf7xDA",
  contentUrl: "https://www.youtube.com/watch?v=2-y-6Tf7xDA",
};

export default function HowToMakeADiscordBotPage() {
  return (
    <HomeLayout
      title="How to make a Discord bot without coding"
      description="Learn how to make your own Discord bot for free without coding. Create a Discord application, add it to Voidlink, and build your first slash command in about 10 minutes."
      jsonLd={[faqJsonLd(faqs), videoJsonLd]}
    >
      <GuideHero
        title="How to make a Discord bot without coding"
        intro="You can make your own Discord bot for free without writing any code. This guide shows you how to create the bot in Discord, add it to Voidlink, and build your first slash command."
        steps={steps}
      />

      <Section>
        <GuideStep number={1} title={steps[0]} visual={<DevPortalMockup />}>
          <p>
            Every Discord bot belongs to an application. The application holds
            the name, avatar and token of your bot.
          </p>
          <ol>
            <li>
              Open the{" "}
              <a
                href="https://discord.com/developers/applications"
                target="_blank"
                rel="noreferrer noopener"
              >
                Discord Developer Portal
              </a>{" "}
              and sign in.
            </li>
            <li>
              Click <strong>New Application</strong>, give your bot a name, and
              upload an avatar.
            </li>
            <li>
              Open the <strong>Bot</strong> page and turn on the three{" "}
              <strong>Privileged Gateway Intents</strong>. Without them your bot
              can&apos;t see new members or read messages.
            </li>
            <li>
              Click <strong>Reset Token</strong> and copy the token.
            </li>
          </ol>
          <p>
            Keep the token secret. Anyone who has it can control your bot. If
            you share it by accident, reset it and use the new one.
          </p>
        </GuideStep>

        <GuideStep number={2} title={steps[1]} visual={<CreateAppMockup />}>
          <p>
            Voidlink hosts your bot and gives you an editor to build its
            commands.
          </p>
          <ol>
            <li>Open Voidlink and sign in with Discord.</li>
            <li>
              Click <strong>Create app</strong>, paste your token, and confirm.
            </li>
            <li>
              Click <strong>Invite app</strong> at the top right and choose your
              server.
            </li>
          </ol>
          <p>
            Your bot now shows up in your server. It&apos;s online, but it
            doesn&apos;t do anything yet.
          </p>
          <Button asChild className="not-prose">
            <Link href="/apps">Open Voidlink</Link>
          </Button>
        </GuideStep>

        <GuideStep
          number={3}
          title={steps[2]}
          visual={<FlowDemo demo={helloDemo} />}
        >
          <p>
            A slash command is what members type to use your bot, like{" "}
            <code>/hello</code>. In Voidlink you build each command by
            connecting blocks.
          </p>
          <ol>
            <li>
              Open <strong>Commands</strong> in the sidebar and click{" "}
              <strong>Create command</strong>. Name it <code>hello</code>.
            </li>
            <li>
              Drag a <strong>Create response message</strong> block into the
              editor and connect it to the command block.
            </li>
            <li>
              Click the new block and enter a message, like{" "}
              <code>Hello {"{{user.mention}}"}!</code>
            </li>
            <li>
              Click <strong>Save changes</strong>. Voidlink updates the command
              in Discord a few seconds later.
            </li>
          </ol>
          <p>
            Stuck? Connect{" "}
            <Link href="/discord-mcp-server">Claude or ChatGPT</Link> to
            Voidlink and describe what the command should do.
          </p>
        </GuideStep>

        <GuideStep
          number={4}
          last
          title={steps[3]}
          visual={<DiscordReplyMockup command="hello" content="Hello @Alex!" />}
        >
          <p>
            Type <code>/hello</code> in your server. Your bot answers right
            away.
          </p>
          <p>
            A new command can take up to a minute to appear. Restart Discord if
            you don&apos;t see it.
          </p>
        </GuideStep>
      </Section>

      <Section>
        <SectionHeading title="Watch the video tutorial">
          Prefer to follow along? TroubleChute shows how to create a bot with
          Voidlink, from the Developer Portal to your first commands.
        </SectionHeading>
        <div className="site-card aspect-video overflow-hidden">
          <YouTubeEmbed
            videoId="2-y-6Tf7xDA"
            title="Free Discord Bot Creator (No Code) + AI | Voidlink Crash Course"
          />
        </div>
      </Section>

      <Section>
        <SectionHeading title="What to build next">
          Templates add finished commands to your app in a few clicks. You can
          change them afterwards.
        </SectionHeading>
        <Points points={nextSteps} />
      </Section>

      <GuideProse>
        <h2>Making a Discord bot with code</h2>
        <p>
          You can also write a bot yourself with a library like discord.js for
          JavaScript or discord.py for Python. This gives you full control, but
          you need to know the language, handle errors and keep a server running
          so the bot stays online. For most community servers, a bot maker is
          faster to set up and easier to change.
        </p>
        <p>
          For more details on Voidlink, read the{" "}
          <a href={`${env.NEXT_PUBLIC_DOCS_LINK}/guides/getting-started`}>
            getting started guide
          </a>{" "}
          in the documentation.
        </p>
      </GuideProse>

      <HomeFAQSection faqs={faqs} />
      <HomeCTASection light />
      <HomeFooter />
    </HomeLayout>
  );
}

const nextSteps = [
  {
    icon: ShieldIcon,
    title: "Moderation bot",
    description: "Add /ban, /kick and /mute commands from a template.",
    href: "/discord-moderation-bot",
  },
  {
    icon: UserPlusIcon,
    title: "Welcome bot",
    description: "Greet new members and give them a role.",
    href: "/discord-welcome-bot",
  },
  {
    icon: SparklesIcon,
    title: "AI bot",
    description: "Answer questions with an /ask command.",
    href: "/ai-discord-bot",
  },
];
