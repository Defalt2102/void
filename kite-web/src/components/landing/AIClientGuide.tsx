import HomeCTASection from "@/components/home/HomeCTASection";
import HomeFAQSection, { FAQProps } from "@/components/home/HomeFAQSections";
import HomeFooter from "@/components/home/HomeFooter";
import HomeLayout from "@/components/home/HomeLayout";
import Reveal from "@/components/site/Reveal";
import { Section, SectionHeading } from "@/components/site/Section";
import { faqJsonLd } from "@/lib/seo";
import { cn } from "@/lib/utils";
import { MessageCircleIcon } from "lucide-react";
import Link from "next/link";
import { ReactNode } from "react";
import CreateAppMockup from "./CreateAppMockup";
import GuideHero from "./GuideHero";
import GuideStep, { guideProse } from "./GuideStep";

export interface AIClientGuideContent {
  client: string;
  title: string;
  description: string;
  heading: string;
  intro: string;
  // The steps after creating the bot and adding it to Voidlink.
  steps: { title: string; visual: ReactNode; body: ReactNode }[];
  prompts: string[];
  // Sections between the prompts and the FAQ, like using the client's coding
  // agent instead.
  children?: ReactNode;
  faqs: FAQProps[];
}

// Layout of the guides for building a bot from an AI client, like Claude or
// ChatGPT, through Voidlink's MCP server.
export default function AIClientGuide({
  content,
}: {
  content: AIClientGuideContent;
}) {
  const steps = [
    "Create your bot in Voidlink",
    ...content.steps.map((step) => step.title),
  ];

  return (
    <HomeLayout
      title={content.title}
      description={content.description}
      jsonLd={[faqJsonLd(content.faqs)]}
    >
      <GuideHero title={content.heading} intro={content.intro} steps={steps} />

      <Section>
        <GuideStep number={1} title={steps[0]} visual={<CreateAppMockup />}>
          <p>
            {content.client} builds your bot in Voidlink, and Voidlink hosts it.
            So you need a Discord application for the bot and a Voidlink app for
            it first.
          </p>
          <ol>
            <li>
              Create an application in the{" "}
              <a
                href="https://discord.com/developers/applications"
                target="_blank"
                rel="noreferrer noopener"
              >
                Discord Developer Portal
              </a>
              , turn on the <strong>Privileged Gateway Intents</strong> on the{" "}
              <strong>Bot</strong> page, and copy the token.
            </li>
            <li>
              Open Voidlink, click <strong>Create app</strong>, and paste the
              token.
            </li>
            <li>
              Click <strong>Invite app</strong> and add the bot to your server.
            </li>
          </ol>
          <p>
            Never done this before?{" "}
            <Link href="/guides/how-to-make-a-discord-bot#step-1">
              Our first guide
            </Link>{" "}
            shows each step in detail.
          </p>
        </GuideStep>

        {content.steps.map((step, i) => (
          <GuideStep
            key={step.title}
            number={i + 2}
            title={step.title}
            visual={step.visual}
            last={i === content.steps.length - 1}
          >
            {step.body}
          </GuideStep>
        ))}
      </Section>

      <Section>
        <SectionHeading title={`What to ask ${content.client} for`}>
          {content.client} sees your commands, logs, channels, and roles, so you
          can describe things the way you&apos;d tell a person.
        </SectionHeading>
        <Reveal
          as="ul"
          stagger
          className="grid grid-cols-1 gap-4 md:grid-cols-2"
        >
          {content.prompts.map((prompt) => (
            <li key={prompt} className="site-card flex gap-3 p-5 font-medium">
              <MessageCircleIcon className="mt-0.5 h-5 w-5 flex-none text-primary" />
              {prompt}
            </li>
          ))}
        </Reveal>
      </Section>

      {content.children}

      <HomeFAQSection faqs={content.faqs} />
      <HomeCTASection light />
      <HomeFooter />
    </HomeLayout>
  );
}

// A section of a guide with plain text, like a short explanation.
export function GuideProse({ children }: { children: ReactNode }) {
  return (
    <Section>
      <div
        className={cn(
          guideProse,
          "site-card p-6 md:p-10 [&>*]:max-w-3xl [&>h2:first-child]:mt-0 [&>:last-child]:mb-0"
        )}
      >
        {children}
      </div>
    </Section>
  );
}
