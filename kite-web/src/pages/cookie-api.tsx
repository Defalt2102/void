import HomeCTASection from "@/components/home/HomeCTASection";
import HomeFAQSection, { FAQProps } from "@/components/home/HomeFAQSections";
import HomeFooter from "@/components/home/HomeFooter";
import HomeLayout from "@/components/home/HomeLayout";
import HeroActions, { Tags } from "@/components/landing/HeroActions";
import Points from "@/components/landing/Points";
import { StepList } from "@/components/landing/Steps";
import { noCodeFaq } from "@/components/landing/copy";
import {
  cookieApiDemos,
  transcriptDemo,
} from "@/components/landing/landingDemos";
import DemoTabs from "@/components/site/DemoTabs";
import FlowDemo from "@/components/site/FlowDemo";
import Reveal from "@/components/site/Reveal";
import { PageHero, Section, SectionHeading } from "@/components/site/Section";
import SiteBlock from "@/components/site/SiteBlock";
import env from "@/lib/env/client";
import { faqJsonLd } from "@/lib/seo";
import { CoinsIcon, LockIcon, PlugIcon, SparklesIcon } from "lucide-react";
import { ReactNode } from "react";

const blocks = [
  "Transcripts",
  "Welcome cards",
  "Captcha",
  "Minecraft",
  "QR codes",
];

const cookieApiUrl = "https://www.cookie-api.com";

const steps: { title: string; description: ReactNode }[] = [
  {
    title: "Get your API key",
    description: (
      <>
        Sign up on{" "}
        <ExternalLink href={cookieApiUrl}>cookie-api.com</ExternalLink>, which
        has a free plan, and copy your key from the{" "}
        <ExternalLink href="https://dashboard.cookie-api.com">
          dashboard
        </ExternalLink>
        .
      </>
    ),
  },
  {
    title: "Enable Cookie API in Voidlink",
    description:
      "Open your app's Integrations and paste the key. Voidlink stores it encrypted and only sends it to Cookie API.",
  },
  {
    title: "Add the blocks",
    description:
      "The Cookie API blocks are in the block explorer. Add them to a command or event like any other block.",
  },
];

const extras = [
  {
    icon: LockIcon,
    title: "No token pasting",
    description:
      "Transcripts need your bot's token. Voidlink adds it to the request itself, so it's never in a block.",
  },
  {
    icon: CoinsIcon,
    title: "1 credit per block",
    description:
      "Each Cookie API block uses 1 credit when it runs, like most blocks.",
  },
  {
    icon: SparklesIcon,
    title: "Let AI build it",
    description:
      "Describe the command you want, like a /close command that saves a transcript, and Claude or ChatGPT builds it when you connect them to Voidlink.",
  },
];

const faqs: FAQProps[] = [
  {
    question: "Do I need a Cookie API account?",
    answer:
      "Yes. Sign up on cookie-api.com, which has a free plan, and copy your API key from its dashboard. You enter it under Integrations in your app, where Voidlink stores it encrypted and only sends it to Cookie API.",
  },
  {
    question: "What does it cost on Voidlink?",
    answer:
      "Building and hosting your bot on Voidlink is free. Each Cookie API block costs 1 of your 999,999 free credits per month when it runs.",
  },
  {
    question: "Why does the transcript block send my bot's token?",
    answer:
      "Cookie API reads the channel's messages itself, so it needs your bot's token. Voidlink adds the token to that one request, so it's never written in your flow or visible to anyone who sees it.",
  },
  {
    question: "Who do I ask for help?",
    answer:
      "Ask in Voidlink's Discord server for help with your bot, and in Cookie API's Discord server for your Cookie API account and key.",
  },
  noCodeFaq,
];

function ExternalLink({
  href,
  children,
}: {
  href: string;
  children: ReactNode;
}) {
  return (
    <a
      href={href}
      target="_blank"
      rel="noopener"
      className="text-foreground underline decoration-primary underline-offset-4 transition-colors hover:text-primary"
    >
      {children}
    </a>
  );
}

export default function CookieAPIPage() {
  return (
    <HomeLayout
      title="Use Cookie API in a Discord bot without code"
      description="Use Cookie API in your own Discord bot without writing code. Save ticket transcripts, make welcome cards, verify members with a captcha, and link Minecraft accounts with Voidlink."
      jsonLd={[faqJsonLd(faqs)]}
    >
      <PageHero
        title="Use Cookie API in your own Discord bot"
        intro={
          <>
            <ExternalLink href={cookieApiUrl}>Cookie API</ExternalLink> makes
            ticket transcripts, welcome cards, captchas, and Minecraft
            verification for Discord communities. Enable it in Voidlink with
            your key, and they become blocks you add to your bot&apos;s
            commands. You don&apos;t need any code.
          </>
        }
        actions={
          <>
            <HeroActions
              secondary={{
                label: "Read the guide",
                href: `${env.NEXT_PUBLIC_DOCS_LINK}/guides/cookie-api`,
              }}
            />
            <div className="w-full [&>*]:mt-2">
              <Tags label="Blocks for" tags={blocks} />
            </div>
          </>
        }
        aside={<FlowDemo demo={transcriptDemo} />}
      />

      <Section className="grid grid-cols-1 items-center gap-12 lg:grid-cols-[2fr_3fr]">
        <div>
          <SectionHeading title="Set it up in two minutes" />
          <StepList steps={steps} />
        </div>
        <Reveal className="min-w-0">
          <EnableMockup />
        </Reveal>
      </Section>

      <Section>
        <SectionHeading title="See the blocks run" center>
          Pick an example to see the flow in Voidlink and what your bot replies
          in Discord.
        </SectionHeading>
        <DemoTabs name="cookie-api" demos={cookieApiDemos} />
        <div className="mt-10">
          <Points points={extras} />
        </div>
      </Section>

      <HomeFAQSection faqs={faqs} />
      <HomeCTASection light />
      <HomeFooter />
    </HomeLayout>
  );
}

// A simplified dialog that enables Cookie API in an app's integrations.
function EnableMockup() {
  return (
    <SiteBlock title="Enable Cookie API" icon={PlugIcon} bodyClassName="p-6">
      <div className="text-sm text-muted-foreground">
        Transcripts, cards, QR codes, captchas and Minecraft verification
      </div>
      <div className="mt-6 flex justify-between text-sm">
        <span className="font-medium">API key</span>
        <a
          href="https://docs.cookie-api.com/en/docs/getting-started/faq/api-key/"
          target="_blank"
          rel="noopener"
          className="text-primary hover:underline"
        >
          Where to find it
        </a>
      </div>
      <div className="mt-1.5 rounded-lg border bg-background px-3 py-2 text-sm text-muted-foreground tracking-widest">
        sk_••••••••••••••••
      </div>
      <div className="mt-4 rounded-lg bg-muted p-3 text-sm text-muted-foreground">
        Its blocks send Cookie API the settings you fill in. Create transcript
        also sends your bot&apos;s token, which Cookie API uses to read the
        channel&apos;s messages.
      </div>
      <div className="mt-5 flex justify-end">
        <div className="rounded-xl bg-primary px-4 py-2 text-sm font-medium text-primary-foreground">
          Enable
        </div>
      </div>
    </SiteBlock>
  );
}
