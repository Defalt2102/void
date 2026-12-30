import HomeCTASection from "@/components/home/HomeCTASection";
import HomeFooter from "@/components/home/HomeFooter";
import HomeLayout from "@/components/home/HomeLayout";
import DemoTabs from "@/components/site/DemoTabs";
import { moreDemos } from "@/components/site/demos";
import FlowDemo from "@/components/site/FlowDemo";
import MessageDemos from "@/components/site/MessageDemos";
import Reveal from "@/components/site/Reveal";
import {
  ArrowLink,
  PageHero,
  Section,
  SectionHeading,
} from "@/components/site/Section";
import { swipeItem, swipeRow } from "@/components/site/swipe";
import { Button } from "@/components/ui/button";
import { cn } from "@/lib/utils";
import Link from "next/link";

export default function ShowcasePage() {
  return (
    <HomeLayout
      title="Discord bot examples"
      description="Watch Discord bots made with Voidlink run block by block: moderation, welcome messages, an AI chatbot, leveling, ER:LC, and Roblox ranking."
    >
      <PageHero
        center
        title="See what your bot can do"
        intro="Every example is a flow you can build yourself. Pick one and watch it run, from the command to the message in Discord."
        actions={
          <>
            <Button asChild size="lg">
              <Link href="/apps">Start building</Link>
            </Button>
            <Button asChild size="lg" variant="outline">
              <Link href="/marketplace">Browse the Marketplace</Link>
            </Button>
          </>
        }
      />
      <Section className="pt-0 sm:pt-0">
        <DemoTabs />
      </Section>

      <Section id="messages">
        <SectionHeading title="Messages your members can click">
          Buttons, embeds, and reactions work here like they do in Discord. Go
          ahead and press them.
        </SectionHeading>
        <MessageDemos />
      </Section>

      <Section id="more">
        <SectionHeading
          title="More flows to borrow"
          action={
            <ArrowLink href="/features#blocks">See every block</ArrowLink>
          }
        >
          Some start with a command, others with a click, a clock, or another
          website.
        </SectionHeading>
        <Reveal
          stagger
          className={cn(
            swipeRow,
            "gap-x-5 gap-y-10 md:grid-cols-2 lg:grid-cols-3"
          )}
        >
          {moreDemos.map((demo) => (
            <div
              key={demo.id}
              className={cn("flex min-w-0 flex-col", swipeItem)}
            >
              <h3 className="font-semibold">{demo.label}</h3>
              <p className="mb-4 mt-1 min-h-[40px] text-sm text-muted-foreground">
                {demo.description}
              </p>
              <FlowDemo demo={demo} className="flex-1" />
              <ArrowLink
                href={(demo.template ?? demo.page)!}
                className="mt-4 self-start text-sm"
              >
                {demo.template ? "See the template" : "Learn more"}
              </ArrowLink>
            </div>
          ))}
        </Reveal>
      </Section>

      <HomeCTASection />
      <HomeFooter />
    </HomeLayout>
  );
}
