import env from "@/lib/env/client";
import Link from "next/link";
import { ReactNode, useState } from "react";
import Reveal from "../site/Reveal";
import { ArrowLink, Section, SectionHeading } from "../site/Section";

// Simplified versions of what they show, drawn with the site's colors like the
// Ask AI panel. The features page shows some of them too.

// The buttons answer a click like they would in Discord.
export function MessageMockup() {
  const [accepted, setAccepted] = useState(false);
  const [ticket, setTicket] = useState(false);
  return (
    <div className="rounded-xl border bg-card p-4 text-sm shadow-sm">
      <div className="rounded border-l-4 border-primary bg-muted px-3 py-2">
        <div className="font-semibold">📜 Server rules</div>
        <div className="mt-1 text-muted-foreground">
          Be kind, keep it on topic, and no spam. Click below to get access to
          the server.
        </div>
      </div>
      <div className="mt-3 flex flex-wrap gap-2">
        <button
          type="button"
          aria-pressed={accepted}
          onClick={() => setAccepted(!accepted)}
          className="ui-btn rounded-lg bg-green-700 px-3 py-1.5 text-xs font-medium text-white outline-none hover:bg-green-800 focus-visible:ring-2 focus-visible:ring-ring"
        >
          <span key={String(accepted)} className="inline-block site-pop">
            {accepted ? "🎉 You're in" : "✅ Accept rules"}
          </span>
        </button>
        <button
          type="button"
          aria-pressed={ticket}
          onClick={() => setTicket(!ticket)}
          className="ui-btn rounded-lg bg-muted px-3 py-1.5 text-xs font-medium outline-none hover:bg-accent focus-visible:ring-2 focus-visible:ring-ring"
        >
          <span key={String(ticket)} className="inline-block site-pop">
            {ticket ? "📬 Ticket opened" : "🎫 Open a ticket"}
          </span>
        </button>
      </div>
    </div>
  );
}

const points = [
  { name: "Alex", value: 1240 },
  { name: "Sam", value: 980 },
  { name: "Jordan", value: 455 },
];

export function VariableMockup() {
  const max = Math.max(...points.map((p) => p.value));
  return (
    <div className="rounded-xl border bg-card p-4 shadow-sm text-sm">
      <div className="flex items-center justify-between">
        <span className="font-mono font-medium">points</span>
        <span className="text-xs text-muted-foreground">per member</span>
      </div>
      <div className="mt-3 space-y-2">
        {points.map((p) => (
          <div key={p.name} className="flex items-center gap-3">
            <span className="w-14 flex-none">{p.name}</span>
            <div className="h-2 flex-1 rounded-full bg-muted">
              <div
                className="h-2 rounded-full bg-primary"
                style={{ width: `${(p.value / max) * 100}%` }}
              />
            </div>
            <span className="w-12 flex-none text-right tabular-nums text-muted-foreground">
              {p.value.toLocaleString("en-US")}
            </span>
          </div>
        ))}
      </div>
    </div>
  );
}

const templates = [
  {
    name: "Giveaways",
    description: "Enter button, random winners",
    href: "/marketplace/giveaway",
  },
  {
    name: "Modmail",
    description: "Members DM your staff",
    href: "/marketplace/modmail",
  },
  {
    name: "Verification",
    description: "A role for clicking Verify",
    href: "/marketplace/verification",
  },
];

function TemplateMockup() {
  return (
    <div className="space-y-2 rounded-xl border bg-card p-4 shadow-sm text-sm">
      {templates.map((t) => (
        <div key={t.name} className="flex items-center justify-between gap-3">
          <div className="min-w-0">
            <div className="font-medium">{t.name}</div>
            <div className="truncate text-xs text-muted-foreground">
              {t.description}
            </div>
          </div>
          <Link
            href={t.href}
            className="ui-btn flex-none rounded-lg border px-2.5 py-1 text-xs font-medium hover:border-primary hover:bg-accent"
          >
            Add
          </Link>
        </div>
      ))}
    </div>
  );
}

const features: {
  title: string;
  description: string;
  href?: string;
  mockup: ReactNode;
}[] = [
  {
    title: "Message editor",
    description:
      "Design messages with embeds, buttons, and select menus, and see them the way Discord shows them.",
    mockup: <MessageMockup />,
  },
  {
    title: "Stored variables",
    description:
      "Keep points, counts, and settings for each member or server, even across restarts.",
    mockup: <VariableMockup />,
  },
  {
    title: "Templates",
    description:
      "Add one of 15+ ready-made bots from the Marketplace, then change it to fit your server.",
    href: "/marketplace",
    mockup: <TemplateMockup />,
  },
];

// The rest of what every plan has, smaller and with a hint of each instead of a
// whole mockup.
const extras: {
  title: string;
  description: string;
  href?: string;
  visual: ReactNode;
}[] = [
  {
    title: "Online 24/7",
    description:
      "Voidlink hosts the bot, so it stays up when your computer is off.",
    visual: (
      <div className="flex gap-0.5">
        {Array.from({ length: 14 }, (_, i) => (
          <span key={i} className="h-6 w-1.5 rounded-sm bg-green-500" />
        ))}
      </div>
    ),
  },
  {
    title: "Any HTTP API and Roblox",
    description:
      "Call any HTTP API from a flow, or look up Roblox players with a ready block.",
    visual: (
      <code className="truncate rounded-lg bg-muted px-2 py-1 text-xs">
        GET /weather{" "}
        <span className="text-green-700 dark:text-green-400">200</span>
      </code>
    ),
  },
  {
    title: "Build together",
    description: "Invite collaborators who edit the same bot with you.",
    visual: (
      <div className="flex -space-x-2">
        {["🦊", "🐼", "🐸"].map((emoji) => (
          <span
            key={emoji}
            className="flex h-7 w-7 items-center justify-center rounded-full border-2 border-card bg-muted text-sm"
          >
            {emoji}
          </span>
        ))}
      </div>
    ),
  },
  {
    title: "Open source",
    description: "See how Voidlink works, or host it on your own server.",
    href: env.NEXT_PUBLIC_GITHUB_LINK,
    visual: (
      <code className="truncate rounded-lg bg-muted px-2 py-1 text-xs">
        {env.NEXT_PUBLIC_GITHUB_LINK.replace(/^https?:\/\//, "")}
      </code>
    ),
  },
];

function FeatureTitle({ title, href }: { title: string; href?: string }) {
  return (
    <h3 className="text-lg font-semibold">
      {href ? (
        <ArrowLink href={href} className="text-foreground hover:text-primary">
          {title}
        </ArrowLink>
      ) : (
        title
      )}
    </h3>
  );
}

export default function HomeFeaturesSection() {
  return (
    <Section id="features">
      <SectionHeading
        title="More than commands"
        action={<ArrowLink href="/features">See every feature</ArrowLink>}
      >
        Messages with buttons, data that sticks around, and bots you can add in
        one click.
      </SectionHeading>

      <Reveal stagger className="grid gap-4 md:grid-cols-2 lg:grid-cols-3">
        {features.map((feature) => (
          <div key={feature.title} className="site-card flex flex-col p-5">
            {/* The mockups are as high as the highest, so the titles line up. */}
            <div className="grid flex-1 [&>*]:bg-background [&>*]:shadow-none">
              {feature.mockup}
            </div>
            <div className="mt-5 md:min-h-[6.75rem]">
              <FeatureTitle title={feature.title} href={feature.href} />
              <p className="mt-1 text-muted-foreground">
                {feature.description}
              </p>
            </div>
          </div>
        ))}
      </Reveal>

      <Reveal
        stagger
        className="mt-4 grid grid-cols-2 gap-3 sm:gap-4 lg:grid-cols-4"
      >
        {extras.map((extra) => (
          <div
            key={extra.title}
            className="site-card overflow-hidden p-4 sm:p-5"
          >
            <div className="mb-4 flex h-7 items-center">{extra.visual}</div>
            <FeatureTitle title={extra.title} href={extra.href} />
            <p className="mt-1 text-sm text-muted-foreground">
              {extra.description}
            </p>
          </div>
        ))}
      </Reveal>
    </Section>
  );
}
