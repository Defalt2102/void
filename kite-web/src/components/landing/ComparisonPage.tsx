import HomeCTASection from "@/components/home/HomeCTASection";
import HomeFAQSection, { FAQProps } from "@/components/home/HomeFAQSections";
import HomeFooter from "@/components/home/HomeFooter";
import HomeLayout from "@/components/home/HomeLayout";
import { moderationDemo } from "@/components/site/demos";
import FlowDemo from "@/components/site/FlowDemo";
import Reveal from "@/components/site/Reveal";
import {
  ArrowLink,
  PageHero,
  Section,
  SectionHeading,
  siteWidth,
} from "@/components/site/Section";
import { faqJsonLd } from "@/lib/seo";
import { cn } from "@/lib/utils";
import { CheckIcon } from "lucide-react";
import HeroActions, { BackLink } from "./HeroActions";
import Points from "./Points";
import { StepCards } from "./Steps";

export interface ComparisonPageContent {
  title: string;
  description: string;
  competitor: string;
  // When the competitor's details were last checked, like "October 2026".
  lastChecked: string;
  heading: string;
  intro: string;
  chooseKite: string[];
  chooseCompetitor: string[];
  rows: { feature: string; kite: string; competitor: string }[];
  reasons: { title: string; description: string }[];
  faqs: FAQProps[];
}

// Layout of the pages that compare Voidlink to another bot maker.
export default function ComparisonPage({
  content,
}: {
  content: ComparisonPageContent;
}) {
  const { competitor } = content;

  return (
    <HomeLayout
      title={content.title}
      description={content.description}
      jsonLd={[faqJsonLd(content.faqs)]}
    >
      <PageHero
        center
        above={<BackLink href="/alternatives">All bot makers</BackLink>}
        title={content.heading}
        intro={content.intro}
        actions={
          <HeroActions
            secondary={{ label: "See the comparison", href: "#comparison" }}
          />
        }
      />

      <div className={cn(siteWidth, "grid gap-4 pb-14 md:grid-cols-2")}>
        <Verdict
          title="Choose Voidlink if"
          items={content.chooseKite}
          highlight
        />
        <Verdict
          title={`Choose ${competitor} if`}
          items={content.chooseCompetitor}
        />
      </div>

      <Section id="comparison">
        <SectionHeading title={`Voidlink and ${competitor} compared`} />
        <ComparisonTable rows={content.rows} competitor={competitor} />
        <p className="mt-4 text-sm text-muted-foreground">
          Last checked: {content.lastChecked}. {competitor}&apos;s plans can
          change, so check their website for the current limits.
        </p>
      </Section>

      <Section>
        <SectionHeading title={`Why use Voidlink instead of ${competitor}`} />
        {/* Without icons, which only the shared reasons have. */}
        <Points
          points={content.reasons.map(({ title, description }) => ({
            title,
            description,
          }))}
        />
      </Section>

      <Section>
        <SectionHeading
          title="Build commands by connecting blocks"
          action={
            <ArrowLink href="/marketplace/moderation">
              See the template
            </ArrowLink>
          }
        >
          This is the /ban command from the moderation template. Each block is
          one step, and the lines between them set the order. You can add it
          with one click and change it however you like.
        </SectionHeading>
        <Reveal>
          <FlowDemo demo={moderationDemo} wide />
        </Reveal>
      </Section>

      <Section>
        <SectionHeading title={`How to switch from ${competitor}`}>
          You keep your Discord application, so your bot keeps its name, avatar,
          and servers.
        </SectionHeading>
        <StepCards
          steps={[
            {
              title: "Stop your bot",
              description: `Turn your bot off in ${competitor}, so the two don't answer at the same time.`,
            },
            {
              title: "Add it to Voidlink",
              description:
                "Copy the bot token from the Discord Developer Portal, sign in to Voidlink, and click Create app.",
            },
            {
              title: "Build your commands",
              description:
                "Add a template, build commands from blocks, or describe them to Claude or ChatGPT. They show up in Discord when you save them.",
            },
          ]}
        />
      </Section>

      <HomeFAQSection faqs={content.faqs} />
      <HomeCTASection light />
      <HomeFooter />
    </HomeLayout>
  );
}

// On phones, each feature gets a line of its own above the two answers. The
// roles are there because display: grid takes them from the elements.
function ComparisonTable({
  rows,
  competitor,
}: {
  rows: ComparisonPageContent["rows"];
  competitor: string;
}) {
  const columns =
    "grid grid-cols-2 md:grid-cols-[minmax(0,3fr)_minmax(0,4fr)_minmax(0,4fr)]";
  const cell = "px-4 py-3 md:px-6 md:py-4";
  const own = "bg-primary/10";

  return (
    <div className="site-card overflow-hidden">
      <table role="table" className="block w-full text-left">
        <thead role="rowgroup" className="block">
          <tr role="row" className={columns}>
            <td role="cell" className="hidden md:block" />
            <th
              role="columnheader"
              scope="col"
              className={cn(cell, own, "font-semibold text-primary")}
            >
              Voidlink
            </th>
            <th
              role="columnheader"
              scope="col"
              className={cn(cell, "font-semibold")}
            >
              {competitor}
            </th>
          </tr>
        </thead>
        <tbody role="rowgroup" className="block">
          {rows.map((row) => (
            <tr
              key={row.feature}
              role="row"
              className={cn(columns, "border-t")}
            >
              <th
                role="rowheader"
                scope="row"
                className={cn(
                  cell,
                  "col-span-2 pb-0 font-semibold max-md:text-sm md:col-span-1 md:pb-4"
                )}
              >
                {row.feature}
              </th>
              <td role="cell" className={cn(cell, "md:bg-primary/10")}>
                {row.kite}
              </td>
              <td role="cell" className={cn(cell, "text-muted-foreground")}>
                {row.competitor}
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}

function Verdict({
  title,
  items,
  highlight,
}: {
  title: string;
  items: string[];
  highlight?: boolean;
}) {
  return (
    <div className={cn("site-card p-6 md:p-8", highlight && "border-primary")}>
      <h2 className="text-xl font-semibold">{title}</h2>
      <ul className="mt-5 space-y-3">
        {items.map((item) => (
          <li key={item} className="flex gap-3">
            <CheckIcon
              className={cn(
                "mt-0.5 h-5 w-5 flex-none",
                highlight ? "text-primary" : "text-muted-foreground"
              )}
            />
            <span>{item}</span>
          </li>
        ))}
      </ul>
    </div>
  );
}
