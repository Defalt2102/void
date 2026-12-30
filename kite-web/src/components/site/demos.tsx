import {
  AlarmClockIcon,
  CalendarClockIcon,
  CoinsIcon,
  Gamepad2Icon,
  GavelIcon,
  HandIcon,
  HashIcon,
  LanguagesIcon,
  LucideIcon,
  MailIcon,
  MessageCircleReplyIcon,
  MessageSquarePlusIcon,
  MessageSquareTextIcon,
  MousePointerClickIcon,
  RadioIcon,
  ShieldIcon,
  SlashSquareIcon,
  SparklesIcon,
  TicketIcon,
  TimerIcon,
  TrophyIcon,
  UserPlusIcon,
  UserSearchIcon,
  UsersIcon,
  VariableIcon,
  WebhookIcon,
} from "lucide-react";
import { ReactNode } from "react";
import { Embed, Mention } from "./discord";

export interface DemoStep {
  // The block's name in the editor, as in src/lib/blocks.
  title: string;
  // What it's set to.
  detail: string;
  icon: LucideIcon;
  // Picks the block's color, like in the editor.
  kind: "entry" | "action" | "control";
}

export interface Demo {
  id: string;
  label: string;
  icon: LucideIcon;
  // What it does, in one sentence.
  description: string;
  // What starts the flow: a slash command without the slash, or an event.
  command?: string;
  event?: string;
  steps: DemoStep[];
  // What the bot says in Discord.
  reply: ReactNode;
  // A template that does this, and the page about this kind of bot.
  template?: string;
  page?: string;
}

const reply = (detail: string): DemoStep => ({
  title: "Create response message",
  detail,
  icon: MessageCircleReplyIcon,
  kind: "action",
});

const mention = (name: string) => <Mention>@{name}</Mention>;

export const moderationDemo: Demo = {
  id: "moderation",
  label: "Moderation",
  icon: ShieldIcon,
  description: "Ban a member with a command that you control.",
  command: "ban",
  steps: [
    {
      title: "Command",
      detail: "/ban user reason",
      icon: SlashSquareIcon,
      kind: "entry",
    },
    {
      title: "Ban member",
      detail: "The user from the command",
      icon: GavelIcon,
      kind: "action",
    },
    reply("Banned the user."),
  ],
  reply: <>Banned {mention("Sam")}: Spamming invites</>,
  template: "/marketplace/moderation",
  page: "/discord-moderation-bot",
};

export const welcomeDemo: Demo = {
  id: "welcome",
  label: "Welcome",
  icon: UserPlusIcon,
  description: "Greet new members and give them a role.",
  event: "Alex joined the server.",
  steps: [
    {
      title: "Listen for Event",
      detail: "A member joins",
      icon: RadioIcon,
      kind: "entry",
    },
    {
      title: "Add role to member",
      detail: "Member",
      icon: UsersIcon,
      kind: "action",
    },
    {
      title: "Create channel message",
      detail: "In #welcome",
      icon: MessageSquarePlusIcon,
      kind: "action",
    },
  ],
  reply: <>Welcome to the server, {mention("Alex")}!</>,
  template: "/marketplace/welcomer",
  page: "/discord-welcome-bot",
};

export const askAiDemo: Demo = {
  id: "ai",
  label: "AI chatbot",
  icon: SparklesIcon,
  description: "Answer questions with an /ask command.",
  command: "ask",
  steps: [
    {
      title: "Command",
      detail: "/ask question",
      icon: SlashSquareIcon,
      kind: "entry",
    },
    {
      title: "Ask AI",
      detail: "The question from the command",
      icon: SparklesIcon,
      kind: "action",
    },
    reply("The AI's answer"),
  ],
  reply:
    "A Discord bot is an app that runs in your server. It can answer commands, post messages, and manage roles.",
  template: "/marketplace/ask-ai",
  page: "/ai-discord-bot",
};

export const levelingDemo: Demo = {
  id: "leveling",
  label: "Leveling",
  icon: TrophyIcon,
  description: "Give members XP for chatting and celebrate their levels.",
  event: "Alex sent a message.",
  steps: [
    {
      title: "Listen for Event",
      detail: "A message is sent",
      icon: RadioIcon,
      kind: "entry",
    },
    {
      title: "Set stored variable",
      detail: "Add 15 to 25 XP",
      icon: VariableIcon,
      kind: "action",
    },
    {
      title: "Create channel message",
      detail: "The level-up message",
      icon: MessageSquarePlusIcon,
      kind: "action",
    },
  ],
  reply: <>🎉 {mention("Alex")} reached level 3!</>,
  template: "/marketplace/leveling",
  page: "/discord-leveling-bot",
};

export const erlcDemo: Demo = {
  id: "erlc",
  label: "ER:LC",
  icon: Gamepad2Icon,
  description: "Show who's in your ER:LC private server.",
  command: "status",
  steps: [
    {
      title: "Command",
      detail: "/status",
      icon: SlashSquareIcon,
      kind: "entry",
    },
    {
      title: "Get ER:LC server",
      detail: "Players and join key",
      icon: Gamepad2Icon,
      kind: "action",
    },
    reply("The number of players"),
  ],
  reply: "32 players are in the server. Join with libertyrp!",
  template: "/marketplace/erlc",
  page: "/erlc-discord-bot",
};

export const robloxDemo: Demo = {
  id: "roblox",
  label: "Roblox ranking",
  icon: UserSearchIcon,
  description: "Rank members of your Roblox group from Discord.",
  command: "setrank",
  steps: [
    {
      title: "Command",
      detail: "/setrank user role",
      icon: SlashSquareIcon,
      kind: "entry",
    },
    {
      title: "Get Bloxlink user",
      detail: "Finds their Roblox account",
      icon: UserSearchIcon,
      kind: "action",
    },
    {
      title: "Change Roblox group role",
      detail: "The role from the command",
      icon: UsersIcon,
      kind: "action",
    },
    reply("Who has which role now"),
  ],
  reply: "Changed the role of builderman to Moderator.",
  template: "/marketplace/roblox-ranking",
  page: "/roblox-ranking-bot",
};

export const helloDemo: Demo = {
  id: "hello",
  label: "First command",
  icon: HandIcon,
  description: "The smallest bot there is.",
  command: "hello",
  steps: [
    {
      title: "Command",
      detail: "/hello",
      icon: SlashSquareIcon,
      kind: "entry",
    },
    reply("Hello, and who used the command"),
  ],
  reply: <>Hello {mention("Alex")}!</>,
  page: "/guides/how-to-make-a-discord-bot",
};

const post = (detail: string): DemoStep => ({
  title: "Create channel message",
  detail,
  icon: MessageSquarePlusIcon,
  kind: "action",
});

const event = (detail: string): DemoStep => ({
  title: "Listen for Event",
  detail,
  icon: RadioIcon,
  kind: "entry",
});

export const economyDemo: Demo = {
  id: "economy",
  label: "Economy",
  icon: CoinsIcon,
  description: "Members collect coins every day, and the bot remembers them.",
  command: "daily",
  steps: [
    {
      title: "Command",
      detail: "/daily",
      icon: SlashSquareIcon,
      kind: "entry",
    },
    {
      title: "Set stored variable",
      detail: "Add 100 coins",
      icon: VariableIcon,
      kind: "action",
    },
    reply("How many coins they have now"),
  ],
  reply: (
    <>
      You got <b>100</b> coins. You have <b>450</b> now, and you can get more in
      a day.
    </>
  ),
  template: "/marketplace/economy",
};

export const ticketDemo: Demo = {
  id: "tickets",
  label: "Tickets",
  icon: TicketIcon,
  description: "A button opens a private channel with your staff.",
  event: "Alex clicked Open a ticket.",
  steps: [
    {
      title: "Button",
      detail: "Open a ticket",
      icon: MousePointerClickIcon,
      kind: "entry",
    },
    {
      title: "Create channel",
      detail: "For the member and your staff",
      icon: HashIcon,
      kind: "action",
    },
    post("In the new channel"),
  ],
  reply: <>Hi {mention("Alex")}, what can we help you with?</>,
  template: "/marketplace/categories/support",
};

export const translateDemo: Demo = {
  id: "translate",
  label: "Flag translator",
  icon: LanguagesIcon,
  description: "React to a message with a flag to read it in that language.",
  event: "Alex reacted with 🇬🇧.",
  steps: [
    event("A reaction is added"),
    {
      title: "Get channel message",
      detail: "The message with the flag",
      icon: MessageSquareTextIcon,
      kind: "action",
    },
    {
      title: "AI Translate",
      detail: "Into the language of the flag",
      icon: LanguagesIcon,
      kind: "action",
    },
    post("The translation"),
  ],
  reply: (
    <Embed footer="🇬🇧 Translated for Alex">
      Good morning! Who wants to play later?
    </Embed>
  ),
  template: "/marketplace/flag-translator",
};

export const reminderDemo: Demo = {
  id: "reminders",
  label: "Reminders",
  icon: AlarmClockIcon,
  description: "A flow can wait for minutes or days and then go on.",
  command: "remind",
  steps: [
    {
      title: "Command",
      detail: "/remind in about",
      icon: SlashSquareIcon,
      kind: "entry",
    },
    reply("When the reminder comes"),
    {
      title: "Wait",
      detail: "The time from the command",
      icon: TimerIcon,
      kind: "control",
    },
    {
      title: "Send direct message",
      detail: "The reminder",
      icon: MailIcon,
      kind: "action",
    },
  ],
  reply: (
    <>
      ⏰ <b>Reminder</b> from 30 minutes ago: take the pizza out of the oven
    </>
  ),
  template: "/marketplace/reminders",
};

export const scheduleDemo: Demo = {
  id: "schedule",
  label: "Scheduled message",
  icon: CalendarClockIcon,
  description: "Runs on a schedule, without anyone using a command.",
  event: "It's 6 PM.",
  steps: [
    event("Every day at 6 PM"),
    {
      title: "Generate Random Value",
      detail: "One of your questions",
      icon: SparklesIcon,
      kind: "action",
    },
    post("In #general"),
  ],
  reply: (
    <Embed title="Question of the day" color="#f0b232">
      Which game could you play forever?
    </Embed>
  ),
  page: "/features#triggers",
};

export const webhookDemo: Demo = {
  id: "webhook",
  label: "Message from another website",
  icon: WebhookIcon,
  description: "Another website tells your bot that something happened.",
  event: "Your store sent a new order.",
  steps: [event("A webhook is called"), post("In #orders")],
  reply: (
    <Embed
      title="🛍️ New order"
      color="#248046"
      fields={[
        { name: "Item", value: "Sticker pack" },
        { name: "Amount", value: "2" },
      ]}
    />
  ),
  page: "/features#triggers",
};

// The ones to choose from in DemoTabs, most wanted first.
export const demos: Demo[] = [
  moderationDemo,
  welcomeDemo,
  askAiDemo,
  levelingDemo,
  erlcDemo,
  robloxDemo,
];

// More of them, for the showcase.
export const moreDemos: Demo[] = [
  economyDemo,
  ticketDemo,
  translateDemo,
  reminderDemo,
  scheduleDemo,
  webhookDemo,
];
