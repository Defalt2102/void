import HomeCTASection from "@/components/home/HomeCTASection";
import HomeFooter from "@/components/home/HomeFooter";
import HomeLayout from "@/components/home/HomeLayout";
import DemoTabs from "@/components/site/DemoTabs";
import { PageHero, Section } from "@/components/site/Section";
import { Button } from "@/components/ui/button";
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
              <Link href="/apps">Get started for free</Link>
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
      <HomeCTASection />
      <HomeFooter />
    </HomeLayout>
  );
}
