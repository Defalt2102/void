import {
  Gamepad2Icon,
  GavelIcon,
  HandIcon,
  LucideIcon,
  MessageCircleReplyIcon,
  MessageSquarePlusIcon,
  RadioIcon,
  ShieldIcon,
  SlashSquareIcon,
  SparklesIcon,
  TrophyIcon,
  UserPlusIcon,
  UserSearchIcon,
  UsersIcon,
  VariableIcon,
} from "lucide-react";
import { ReactNode } from "react";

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

const mention = (name: string) => (
  <span className="rounded bg-[#5865f2]/15 px-0.5 font-medium text-[#4752c4] dark:bg-[#5865f2]/30 dark:text-[#c9cdfb]">
    @{name}
  </span>
);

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

// The ones to choose from in DemoTabs, most wanted first.
export const demos: Demo[] = [
  moderationDemo,
  welcomeDemo,
  askAiDemo,
  levelingDemo,
  erlcDemo,
  robloxDemo,
];
