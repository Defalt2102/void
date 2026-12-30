import HomeCTASection from "@/components/home/HomeCTASection";
import HomeFAQSection, { FAQProps } from "@/components/home/HomeFAQSections";
import HomeFooter from "@/components/home/HomeFooter";
import HomeLayout from "@/components/home/HomeLayout";
import { Demo, demos } from "@/components/site/demos";
import FlowDemo from "@/components/site/FlowDemo";
import Reveal from "@/components/site/Reveal";
import {
  ArrowLink,
  PageHero,
  Section,
  SectionHeading,
} from "@/components/site/Section";
import SiteBlock from "@/components/site/SiteBlock";
import { faqJsonLd } from "@/lib/seo";
import { SlashSquareIcon } from "lucide-react";
import Link from "next/link";
import { useRouter } from "next/router";
import { ReactNode } from "react";
import HeroActions from "./HeroActions";
import Points, { Point } from "./Points";
import { StepCards } from "./Steps";

export interface LandingPageContent {
  title: string;
  description: string;
  heading: string;
  intro: string;
  secondaryAction?: { label: string; href: string };
  // Next to the title: a flow, or anything else.
  showcase: Demo | { visual: ReactNode };
  sections: {
    heading: string;
    body?: string;
    // A link next to the heading, like to the template the section is about.
    link?: { label: string; href: string };
    // A flow that shows what the section is about.
    demo?: Demo;
    points?: Point[];
  }[];
  faqs: FAQProps[];
}

// Titles of steps start with their number, like "1. Create Your Bot".
const stepTitle = /^\d+\.\s+/;

type LandingSectionContent = LandingPageContent["sections"][number];

function LandingSection({ section }: { section: LandingSectionContent }) {
  const { heading, body, link, demo, points = [] } = section;
  const action = link && <ArrowLink href={link.href}>{link.label}</ArrowLink>;

  // The commands a template adds, shown like Discord lists them.
  if (points.length > 0 && points.every((p) => p.title.startsWith("/"))) {
    return (
      <Section className="grid grid-cols-1 items-center gap-x-12 lg:grid-cols-2">
        <div className="mb-8 lg:mb-0 [&>*]:mb-0 md:[&>*]:mb-0">
          <SectionHeading title={heading}>{body}</SectionHeading>
          {action && <div className="mt-5">{action}</div>}
        </div>
        <Reveal>
          <SiteBlock
            title="Your bot"
            icon={SlashSquareIcon}
            bodyClassName="p-2"
          >
            <ul>
              {points.map((point) => (
                <li
                  key={point.title}
                  className="rounded-xl px-3 py-2.5 transition-colors hover:bg-accent"
                >
                  <h3 className="font-semibold">{point.title}</h3>
                  <p className="text-sm text-muted-foreground">
                    {point.description}
                  </p>
                </li>
              ))}
            </ul>
          </SiteBlock>
        </Reveal>
      </Section>
    );
  }

  // Only text, like a question people often have.
  if (!demo && points.length === 0) {
    return (
      <Section>
        <Reveal className="site-card p-6 md:p-10">
          <h2 className="site-title text-2xl md:text-3xl">{heading}</h2>
          <p className="mt-4 max-w-3xl text-lg text-muted-foreground text-pretty">
            {body}
          </p>
          {action && <div className="mt-5">{action}</div>}
        </Reveal>
      </Section>
    );
  }

  return (
    <Section>
      <SectionHeading title={heading} action={action}>
        {body}
      </SectionHeading>
      <div className="space-y-4">
        {demo && (
          <Reveal>
            <FlowDemo demo={demo} wide />
          </Reveal>
        )}
        {points.length > 0 &&
          (points.every((p) => stepTitle.test(p.title)) ? (
            <StepCards
              steps={points.map((p) => ({
                title: p.title.replace(stepTitle, ""),
                description: p.description,
              }))}
            />
          ) : (
            <Points points={points} />
          ))}
      </div>
    </Section>
  );
}

// Three other kinds of bots, the ones after this page's own.
function MoreBots() {
  const { pathname } = useRouter();
  const bots = demos.filter((d) => d.page);
  const own = bots.findIndex((d) => d.page === pathname);
  const others = [...bots.slice(own + 1), ...bots.slice(0, Math.max(own, 0))];

  return (
    <Section>
      <SectionHeading
        title="More bots you can build"
        action={<ArrowLink href="/marketplace">Browse all templates</ArrowLink>}
      />
      <Reveal as="ul" stagger className="grid grid-cols-1 gap-4 md:grid-cols-3">
        {others.slice(0, 3).map((demo) => (
          <li key={demo.id}>
            <Link
              href={demo.page!}
              className="site-card site-card-link block h-full p-6 outline-none focus-visible:ring-2 focus-visible:ring-ring"
            >
              <demo.icon className="h-6 w-6 text-primary" />
              <h3 className="mt-4 text-lg font-semibold">{demo.label}</h3>
              <p className="mt-1 text-muted-foreground">{demo.description}</p>
            </Link>
          </li>
        ))}
      </Reveal>
    </Section>
  );
}

// Layout of the pages for a use case, like a moderation bot or bot hosting.
export default function LandingPage({
  content,
}: {
  content: LandingPageContent;
}) {
  const { showcase } = content;

  return (
    <HomeLayout
      title={content.title}
      description={content.description}
      jsonLd={[faqJsonLd(content.faqs)]}
    >
      <PageHero
        title={content.heading}
        intro={content.intro}
        actions={<HeroActions secondary={content.secondaryAction} />}
        aside={
          "visual" in showcase ? showcase.visual : <FlowDemo demo={showcase} />
        }
      />

      {content.sections.map((section) => (
        <LandingSection key={section.heading} section={section} />
      ))}

      <MoreBots />
      <HomeFAQSection faqs={content.faqs} />
      <HomeCTASection light />
      <HomeFooter />
    </HomeLayout>
  );
}
