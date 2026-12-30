import {
  KeyRoundIcon,
  MessageCircleReplyIcon,
  PlusIcon,
  SlashSquareIcon,
} from "lucide-react";
import { ReactNode } from "react";
import Reveal from "../site/Reveal";
import { ArrowLink, Section, SectionHeading } from "../site/Section";

const steps: { title: string; description: string; visual: ReactNode }[] = [
  {
    title: "Create a Discord app",
    description:
      "Create an application in the Discord Developer Portal and copy its bot token. It takes two minutes.",
    visual: (
      <span className="flex items-center gap-2 rounded-xl border bg-card px-4 py-2.5 text-sm font-medium">
        <PlusIcon className="h-4 w-4 text-primary" />
        New application
      </span>
    ),
  },
  {
    title: "Add it to Voidlink",
    description:
      "Sign in with Discord, paste the token, and invite the bot to your server. It's online right away.",
    visual: (
      <span className="flex items-center gap-2.5 rounded-xl border bg-card px-4 py-2.5 text-sm">
        <KeyRoundIcon className="h-4 w-4 text-primary" />
        <span className="tracking-widest text-muted-foreground">••••••••</span>
        <span className="flex items-center gap-1.5 font-medium">
          <span className="h-2 w-2 rounded-full bg-green-500" />
          Online
        </span>
      </span>
    ),
  },
  {
    title: "Build your commands",
    description:
      "Connect blocks in the editor, add a template from the Marketplace, or describe a command to Claude or ChatGPT. Save it and it shows up in Discord.",
    visual: (
      <span className="flex items-center">
        <span className="grid h-11 w-11 place-items-center rounded-xl border bg-card text-yellow-700 dark:text-yellow-400">
          <SlashSquareIcon className="h-5 w-5" />
        </span>
        <span className="h-0.5 w-10 bg-primary" />
        <span className="grid h-11 w-11 place-items-center rounded-xl border bg-card text-blue-700 dark:text-blue-400">
          <MessageCircleReplyIcon className="h-5 w-5" />
        </span>
      </span>
    ),
  },
];

export default function HomeHowItWorksSection() {
  return (
    <Section id="how-it-works">
      <SectionHeading
        title="Online in three steps"
        action={
          <ArrowLink href="/guides/how-to-make-a-discord-bot">
            Read the step-by-step guide
          </ArrowLink>
        }
      />
      <Reveal as="ol" stagger className="grid gap-4 md:grid-cols-3">
        {steps.map((step, i) => (
          <li key={step.title} className="site-card p-5">
            <div
              aria-hidden
              className="site-canvas grid h-28 place-items-center rounded-xl border"
            >
              {step.visual}
            </div>
            <h3 className="mt-5 flex items-center gap-3 text-lg font-semibold">
              <span className="grid h-7 w-7 flex-none place-items-center rounded-lg bg-primary text-sm text-primary-foreground">
                {i + 1}
              </span>
              {step.title}
            </h3>
            <p className="mt-2 text-muted-foreground">{step.description}</p>
          </li>
        ))}
      </Reveal>
    </Section>
  );
}
