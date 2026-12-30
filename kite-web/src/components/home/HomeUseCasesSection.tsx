import { ScaleIcon, ServerIcon } from "lucide-react";
import Link from "next/link";
import DemoTabs from "../site/DemoTabs";
import Reveal from "../site/Reveal";
import { ArrowLink, Section, SectionHeading } from "../site/Section";

const more = [
  {
    title: "Build anything else",
    description: "Your own commands and events, hosted 24/7.",
    icon: ServerIcon,
    href: "/discord-bot-hosting",
  },
  {
    title: "Coming from another bot maker?",
    description:
      "See how Voidlink compares to BotGhost, inventor.bot, BotWiz, and Bot Designer for Discord.",
    icon: ScaleIcon,
    href: "/alternatives",
  },
];

export default function HomeUseCasesSection() {
  return (
    <Section id="use-cases">
      <SectionHeading
        title="Bots people build with Voidlink"
        action={<ArrowLink href="/showcase">See all showcases</ArrowLink>}
      >
        Pick a bot and watch it run. Start from a template for the most common
        ones, or build something nobody has built before.
      </SectionHeading>

      <DemoTabs name="home-demos" />

      <Reveal stagger className="mt-10 grid gap-4 md:grid-cols-2">
        {more.map((item) => (
          <Link
            key={item.href}
            href={item.href}
            className="site-card site-card-link flex gap-4 p-5 outline-none focus-visible:ring-2 focus-visible:ring-ring"
          >
            <span className="grid h-11 w-11 flex-none place-items-center rounded-xl bg-primary/15 text-primary">
              <item.icon className="h-5 w-5" />
            </span>
            <span>
              <span className="block font-semibold">{item.title}</span>
              <span className="mt-1 block text-sm text-muted-foreground">
                {item.description}
              </span>
            </span>
          </Link>
        ))}
      </Reveal>
    </Section>
  );
}
