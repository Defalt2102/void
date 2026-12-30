import HomeCTASection from "@/components/home/HomeCTASection";
import HomeFooter from "@/components/home/HomeFooter";
import HomeLayout from "@/components/home/HomeLayout";
import Reveal from "@/components/site/Reveal";
import { PageHero, Section, SectionHeading } from "@/components/site/Section";
import ToolCard from "@/tools/common/components/ToolCard";
import { externalTools, kiteTools } from "@/tools/registry";
import QuickDecoder from "@/tools/snowflake-decoder/components/QuickDecoder";

export default function ToolsPage() {
  return (
    <HomeLayout
      title="Free Discord tools"
      description="Free tools for Discord: calculate bot permissions, generate timestamps, decode IDs, look up users, invites, and bots, inspect webhooks, and create messages with embeds."
    >
      <PageHero
        title="Free Discord tools"
        intro="Small tools for everyone who runs a Discord server or builds a bot. Only the user lookup needs you to log in."
        aside={<QuickDecoder />}
      />

      <Section className="pt-0 sm:pt-0">
        <SectionHeading title="For your bot and messages" />
        <Reveal stagger className="grid gap-4 md:grid-cols-3">
          {kiteTools
            .filter((tool) => !tool.lookup)
            .map((tool) => (
              <ToolCard key={tool.id} tool={tool} />
            ))}
        </Reveal>
      </Section>

      <Section className="pt-0 sm:pt-0">
        <SectionHeading title="Look something up" />
        <Reveal stagger className="grid gap-4 md:grid-cols-2">
          {kiteTools
            .filter((tool) => tool.lookup)
            .map((tool) => (
              <ToolCard key={tool.id} tool={tool} />
            ))}
        </Reveal>
      </Section>

      <Section className="pt-0 sm:pt-0">
        <SectionHeading title="More tools">
          Tools on message.style, which open in a new tab.
        </SectionHeading>
        <Reveal stagger className="grid gap-4 md:grid-cols-3">
          {externalTools.map((tool) => (
            <ToolCard key={tool.id} tool={tool} />
          ))}
        </Reveal>
      </Section>

      <HomeCTASection light />
      <HomeFooter />
    </HomeLayout>
  );
}
