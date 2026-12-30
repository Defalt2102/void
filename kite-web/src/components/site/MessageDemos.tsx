import DiscordReplyMockup from "@/components/landing/DiscordReplyMockup";
import {
  CalendarDaysIcon,
  GiftIcon,
  LightbulbIcon,
  LucideIcon,
  ServerIcon,
  ShieldCheckIcon,
  TicketIcon,
} from "lucide-react";
import { cn } from "@/lib/utils";
import { ReactNode, useState } from "react";
import {
  DiscordButton,
  Embed,
  EphemeralReply,
  Mention,
  Reaction,
} from "./discord";
import Reveal from "./Reveal";
import { ArrowLink } from "./Section";
import SiteBlock from "./SiteBlock";
import { swipeItem, swipeRow } from "./swipe";

// Messages that answer when they're clicked, like they would in Discord. The
// texts and blocks follow the official templates they link to.
const messages: {
  title: string;
  icon: LucideIcon;
  description: string;
  // The blocks that make it work, by their names in src/lib/blocks.
  blocks: string[];
  link: { label: string; href: string };
  Message: () => ReactNode;
}[] = [
  {
    title: "Verification",
    icon: ShieldCheckIcon,
    description: "New members click a button to get their role.",
    blocks: ["Button", "Add role to member", "Create response message"],
    link: { label: "See the template", href: "/marketplace/verification" },
    Message: VerifyMessage,
  },
  {
    title: "Giveaway",
    icon: GiftIcon,
    description: "Members enter with a button, and the bot picks a winner.",
    blocks: ["Button", "Set stored variable", "Generate Random Value"],
    link: { label: "See the template", href: "/marketplace/giveaway" },
    Message: GiveawayMessage,
  },
  {
    title: "Suggestion",
    icon: LightbulbIcon,
    description: "A command posts an idea, and everyone votes on it.",
    blocks: ["Command", "Create channel message", "Create message reaction"],
    link: { label: "See the template", href: "/marketplace/suggestions" },
    Message: SuggestionMessage,
  },
  {
    title: "Ticket panel",
    icon: TicketIcon,
    description: "One message that opens the right ticket for each problem.",
    blocks: ["Button", "Create channel", "Create channel message"],
    link: {
      label: "Support templates",
      href: "/marketplace/categories/support",
    },
    Message: TicketMessage,
  },
  {
    title: "Event sign-up",
    icon: CalendarDaysIcon,
    description: "Members say if they're coming, and change their mind.",
    blocks: ["Button", "Set stored variable", "Edit channel message"],
    link: { label: "How messages work", href: "/features#messages" },
    Message: EventMessage,
  },
  {
    title: "Server info",
    icon: ServerIcon,
    description: "An embed with fields that placeholders fill in.",
    blocks: ["Command", "Create response message"],
    link: { label: "See the template", href: "/marketplace/server-info" },
    Message: ServerInfoMessage,
  },
];

export default function MessageDemos() {
  return (
    <Reveal
      stagger
      className={cn(swipeRow, "gap-5 md:grid-cols-2 lg:grid-cols-3")}
    >
      {messages.map(({ title, icon, description, blocks, link, Message }) => (
        <SiteBlock
          key={title}
          title={title}
          icon={icon}
          className={swipeItem}
          bodyClassName="flex flex-col gap-4"
        >
          <p className="text-sm text-muted-foreground">{description}</p>
          <Message />
          <div className="mt-auto flex flex-wrap gap-1.5">
            {blocks.map((block) => (
              <span
                key={block}
                className="rounded-lg bg-muted px-2 py-1 text-xs text-muted-foreground"
              >
                {block}
              </span>
            ))}
          </div>
          <ArrowLink href={link.href} className="self-start text-sm">
            {link.label}
          </ArrowLink>
        </SiteBlock>
      ))}
    </Reveal>
  );
}

const row = "mt-3 flex flex-wrap gap-2";

function VerifyMessage() {
  const [verified, setVerified] = useState(false);
  return (
    <DiscordReplyMockup
      content={
        <>
          <Embed title="Verification" color="#248046">
            Click the button below to see the rest of the server.
          </Embed>
          <div className={row}>
            <DiscordButton color="success" onClick={() => setVerified(true)}>
              Verify
            </DiscordButton>
          </div>
          <EphemeralReply>
            {verified &&
              "You're verified and can now see the rest of the server."}
          </EphemeralReply>
        </>
      }
    />
  );
}

function GiveawayMessage() {
  const [clicks, setClicks] = useState(0);
  return (
    <DiscordReplyMockup
      content={
        <>
          <Embed title="🎉 A month of Nitro" color="#eb459e">
            Ends in 2 hours
            <br />
            Entries: {clicks > 0 ? 25 : 24}
          </Embed>
          <div className={row}>
            <DiscordButton
              color="primary"
              onClick={() => setClicks((c) => c + 1)}
            >
              Enter
            </DiscordButton>
          </div>
          <EphemeralReply>
            {clicks > 1
              ? "You already entered this giveaway."
              : clicks === 1 && "You're in the giveaway for a month of Nitro!"}
          </EphemeralReply>
        </>
      }
    />
  );
}

function SuggestionMessage() {
  const [vote, setVote] = useState<"up" | "down">();
  const toggle = (v: "up" | "down") =>
    setVote((old) => (old === v ? undefined : v));
  return (
    <DiscordReplyMockup
      command="suggest"
      content={
        <>
          <Embed
            title="💡 New Suggestion"
            color="#fee75c"
            footer="Vote with the reactions below"
          >
            A movie night every Friday, and we vote on the movie.
          </Embed>
          <div className={row}>
            <Reaction
              emoji="👍"
              label="Vote for it"
              count={vote === "up" ? 13 : 12}
              on={vote === "up"}
              onClick={() => toggle("up")}
            />
            <Reaction
              emoji="👎"
              label="Vote against it"
              count={vote === "down" ? 3 : 2}
              on={vote === "down"}
              onClick={() => toggle("down")}
            />
          </div>
        </>
      }
    />
  );
}

const ticketTopics = [
  { label: "🛠️ Get help", channel: "help-alex" },
  { label: "🚩 Report a member", channel: "report-alex" },
];

function TicketMessage() {
  const [channel, setChannel] = useState<string>();
  return (
    <DiscordReplyMockup
      content={
        <>
          <Embed title="🎫 Contact the staff">
            Pick what it&apos;s about, and a private channel opens for you.
          </Embed>
          <div className={row}>
            {ticketTopics.map((topic) => (
              <DiscordButton
                key={topic.channel}
                onClick={() => setChannel(topic.channel)}
              >
                {topic.label}
              </DiscordButton>
            ))}
          </div>
          <EphemeralReply>
            {channel && (
              <>
                Your ticket is open: <Mention>#{channel}</Mention>
              </>
            )}
          </EphemeralReply>
        </>
      }
    />
  );
}

function EventMessage() {
  const [coming, setComing] = useState<boolean>();
  return (
    <DiscordReplyMockup
      content={
        <>
          <Embed
            title="🎮 Game night"
            color="#f0b232"
            fields={[
              { name: "When", value: "Saturday, 8 PM" },
              { name: "Where", value: <Mention>🔊 Lounge</Mention> },
              { name: "Coming", value: coming ? 9 : 8 },
              { name: "Can't make it", value: coming === false ? 4 : 3 },
            ]}
          />
          <div className={row}>
            <DiscordButton color="success" onClick={() => setComing(true)}>
              I&apos;m in
            </DiscordButton>
            <DiscordButton onClick={() => setComing(false)}>
              Can&apos;t make it
            </DiscordButton>
          </div>
        </>
      }
    />
  );
}

function ServerInfoMessage() {
  return (
    <DiscordReplyMockup
      command="serverinfo"
      content={
        <Embed
          title="Pixel Harbor"
          thumbnail="⚓"
          fields={[
            { name: "Owner", value: <Mention>@Alex</Mention> },
            { name: "Members", value: "1,204" },
            { name: "Created", value: "3 years ago" },
            { name: "Channels", value: "42" },
          ]}
        >
          A cozy place for people who like games.
        </Embed>
      }
    />
  );
}
