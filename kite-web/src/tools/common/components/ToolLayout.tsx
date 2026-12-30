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
import SiteBlock from "@/components/site/SiteBlock";
import { toolJsonLd } from "@/lib/seo";
import { kiteTools } from "@/tools/registry";
import { ChevronRightIcon } from "lucide-react";
import Link from "next/link";
import { ReactNode } from "react";
import ToolCard from "./ToolCard";

export default function ToolLayout({
  toolId,
  title,
  description,
  children,
  article,
  jsonLd,
}: {
  // The id of the tool in the registry, for its icon and the related tools.
  toolId: string;
  title: string;
  description: string;
  children: ReactNode;
  // Explains the tool below it.
  article?: ReactNode;
  jsonLd?: object[];
}) {
  const tool = kiteTools.find((t) => t.id === toolId)!;
  const otherTools = kiteTools.filter((t) => t.id !== toolId);

  return (
    <HomeLayout
      title={title}
      description={description}
      jsonLd={[...toolJsonLd(title, tool.href, description), ...(jsonLd ?? [])]}
    >
      <PageHero
        title={title}
        intro={description}
        above={
          <nav
            aria-label="Breadcrumb"
            className="flex items-center gap-1 text-sm text-muted-foreground"
          >
            <Link href="/tools" className="hover:text-foreground">
              Tools
            </Link>
            <ChevronRightIcon className="h-4 w-4" />
            <span className="text-foreground">{tool.title}</span>
          </nav>
        }
      />

      <div className={siteWidth}>
        <SiteBlock
          title={tool.title}
          icon={tool.icon}
          bodyClassName="p-5 md:p-8"
        >
          {children}
        </SiteBlock>
      </div>

      {article && <Section className="pb-0 sm:pb-0">{article}</Section>}

      <Section>
        <SectionHeading
          title="More Discord tools"
          action={<ArrowLink href="/tools">All tools</ArrowLink>}
        />
        <Reveal stagger className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
          {otherTools.map((t) => (
            <ToolCard key={t.id} tool={t} />
          ))}
        </Reveal>
      </Section>
      <HomeCTASection light />
      <HomeFooter />
    </HomeLayout>
  );
}
