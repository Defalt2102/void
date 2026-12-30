import { TemplateIconSvgs } from "@/components/app/TemplateIcon";
import { templateIconSvgs } from "@/lib/flow/templateIconSvgs";
import { TemplateList } from "@/components/app/TemplateList";
import HomeCTASection from "@/components/home/HomeCTASection";
import HomeFAQSection, { FAQProps } from "@/components/home/HomeFAQSections";
import HomeFooter from "@/components/home/HomeFooter";
import HomeLayout from "@/components/home/HomeLayout";
import MarketplaceBar from "@/components/home/MarketplaceBar";
import { noCodeFaq } from "@/components/landing/copy";
import FlowDemo from "@/components/site/FlowDemo";
import Reveal from "@/components/site/Reveal";
import { Section, SectionHeading } from "@/components/site/Section";
import { welcomeDemo } from "@/components/site/demos";
import styles from "@/components/home/Marketplace.module.css";
import {
  categoryPath,
  templateFromBundle,
  templatePath,
  utcDay,
} from "@/lib/flow/templates";
import { Bundle } from "@/lib/types/wire.gen";
import { faqJsonLd } from "@/lib/seo";
import { fetchBundles, withApiData } from "@/lib/apiData";
import { GetStaticProps } from "next";
import { useMemo } from "react";
import { HashIcon, LayersIcon, ListChecksIcon, PencilIcon } from "lucide-react";

const points = [
  {
    icon: PencilIcon,
    title: "Change every block",
    description:
      "A template is copied into your bot as normal commands and event listeners. Open them in the editor and change the replies, permissions, or anything else.",
  },
  {
    icon: ListChecksIcon,
    title: "Add only what you need",
    description:
      "Pick the commands and listeners you want from a template. Commands your bot already has are left alone.",
  },
  {
    icon: LayersIcon,
    title: "Combine templates",
    description:
      "Add several templates to the same bot, like Moderation, Welcomer, and Verification, and build your own commands next to them.",
  },
  {
    icon: HashIcon,
    title: "Pick channels and roles",
    description:
      "Choose the channels and roles a template uses from your server when you add it, instead of copying IDs.",
  },
];

const steps = [
  {
    title: "Create your bot",
    description:
      "Sign in with Discord, add your bot's token to Voidlink, and invite the bot to your server.",
  },
  {
    title: "Add a template",
    description:
      "Open the Marketplace in your app, choose one, and pick the channels and roles it should use.",
  },
  {
    title: "Make it your own",
    description:
      "The commands show up in Discord a few seconds later. Change them in the editor whenever you like.",
  },
];

const faqs: FAQProps[] = [
  {
    question: "What is a Discord bot template?",
    answer:
      "A ready-made set of slash commands, event listeners and messages that you add to your bot in Voidlink. Once added, they're yours: every block can be changed in the editor like anything you built yourself.",
  },
  {
    question: "Are the templates free?",
    answer:
      "Yes. Every template works on the free plan, which includes 24/7 hosting and 999,999 credits per month for everything your bot does.",
  },
  noCodeFaq,
  {
    question: "Will my changes be kept?",
    answer:
      "Yes. A template is copied into your bot when you add it, so the commands are yours to change and nothing overwrites them.",
  },
  {
    question: "Can I add more than one template to my bot?",
    answer:
      "Yes. Add as many as you like to the same bot. When you add one again, Voidlink only adds the parts your bot doesn't have yet.",
  },
  {
    question: "What if there's no template for what I need?",
    answer:
      "Connect the blocks yourself in the editor, or connect Claude or ChatGPT to Voidlink and describe the command you want.",
  },
];

type Props = {
  // The official templates first, then the ones users made.
  bundles: Bundle[] | null;
  templateIconSvgs: TemplateIconSvgs;
  // When the page was rendered, see featuredTemplates.
  featuredDay: number;
};

export const getStaticProps: GetStaticProps<Props> = async () => {
  const bundles = await fetchBundles();
  // Bundles users listed show up, or leave after being taken down, within a
  // minute.
  return withApiData(
    {
      bundles,
      featuredDay: utcDay(),
      templateIconSvgs: templateIconSvgs(
        (bundles ?? []).map((b) => b.listing?.icon)
      ),
    },
    60
  );
};

export default function MarketplacePage({ bundles, featuredDay }: Props) {
  const templates = useMemo(
    () => (bundles ?? []).flatMap((b) => templateFromBundle(b) ?? []),
    [bundles]
  );
  const count = templates.length;

  return (
    <HomeLayout
      title="Discord bot templates"
      description="Free templates for Discord bots made with Voidlink, from moderation commands to a verification button. Add one to your bot and change anything in the editor."
      jsonLd={[faqJsonLd(faqs)]}
    >
      <MarketplaceBar category={null} search={false} />
      <div className={styles.market}>
        <TemplateList
          templates={templates}
          href={(t) => templatePath(t.id)}
          buildHref="/apps"
          categoryHref={categoryPath}
          featuredDay={featuredDay}
          hero={
            <div>
              <h1 className="site-title text-4xl md:text-[3.4rem]">
                Discord bot templates
              </h1>
              <p className="mt-5 max-w-2xl text-lg text-muted-foreground text-pretty md:text-xl">
                {count} templates from Voidlink and the community. Add one to
                your bot and change anything in the editor.
              </p>
            </div>
          }
        />
      </div>

      <Section>
        <SectionHeading title="What you can do with templates">
          Templates save you building the common parts of a bot, so you can
          spend your time on what makes your server different.
        </SectionHeading>
        <Reveal stagger className="grid gap-4 sm:grid-cols-2">
          {points.map((point) => (
            <div key={point.title} className="site-card p-6">
              <span className="grid h-10 w-10 place-items-center rounded-xl bg-primary/10 text-primary">
                <point.icon className="h-5 w-5" />
              </span>
              <h3 className="mt-4 text-lg font-semibold">{point.title}</h3>
              <p className="mt-1.5 text-muted-foreground">
                {point.description}
              </p>
            </div>
          ))}
        </Reveal>
      </Section>

      <Section>
        <SectionHeading title="How to add a template" />
        <div className="grid items-center gap-10 lg:grid-cols-2 lg:gap-16">
          <Reveal as="ol" stagger className="space-y-8">
            {steps.map((step, i) => (
              <li key={step.title} className="flex gap-5">
                <span className="site-title grid h-11 w-11 flex-none place-items-center rounded-xl border bg-card text-lg text-primary">
                  {i + 1}
                </span>
                <div>
                  <h3 className="text-xl font-semibold">{step.title}</h3>
                  <p className="mt-1.5 text-muted-foreground">
                    {step.description}
                  </p>
                </div>
              </li>
            ))}
          </Reveal>
          <Reveal>
            <FlowDemo demo={welcomeDemo} />
          </Reveal>
        </div>
      </Section>

      <HomeFAQSection faqs={faqs} />
      <HomeCTASection light />
      <HomeFooter />
    </HomeLayout>
  );
}
