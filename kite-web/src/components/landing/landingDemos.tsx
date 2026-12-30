import type { Demo, DemoStep } from "@/components/site/demos";
import {
  BadgeCheckIcon,
  ExternalLinkIcon,
  EyeIcon,
  Gamepad2Icon,
  IdCardIcon,
  LogInIcon,
  MessageCircleReplyIcon,
  MessageSquarePlusIcon,
  MousePointerClickIcon,
  PickaxeIcon,
  QrCodeIcon,
  RadioIcon,
  ScanSearchIcon,
  ScrollTextIcon,
  ShieldCheckIcon,
  SlashSquareIcon,
  SplitIcon,
  Trash2Icon,
  TrophyIcon,
  UserPenIcon,
  UserSearchIcon,
  UsersIcon,
  VariableIcon,
} from "lucide-react";
import { PixelHead, QrCode, WelcomeCard } from "./CookieApiVisuals";

// More flows for FlowDemo, for the pages about one kind of bot. The ones the
// whole site uses are in components/site/demos.tsx.

const command = (detail: string): DemoStep => ({
  title: "Command",
  detail,
  icon: SlashSquareIcon,
  kind: "entry",
});

const event = (detail: string): DemoStep => ({
  title: "Listen for Event",
  detail,
  icon: RadioIcon,
  kind: "entry",
});

const button = (detail: string): DemoStep => ({
  title: "Button",
  detail,
  icon: MousePointerClickIcon,
  kind: "entry",
});

const respond = (detail: string): DemoStep => ({
  title: "Create response message",
  detail,
  icon: MessageCircleReplyIcon,
  kind: "action",
});

const send = (detail: string): DemoStep => ({
  title: "Create channel message",
  detail,
  icon: MessageSquarePlusIcon,
  kind: "action",
});

const Mention = ({ name }: { name: string }) => (
  <span className="rounded bg-[#5865f2]/15 px-0.5 font-medium text-[#4752c4] dark:bg-[#5865f2]/30 dark:text-[#c9cdfb]">
    @{name}
  </span>
);

const OnlyYou = () => (
  <div className="mt-1.5 flex items-center gap-1 text-xs text-[#5c5e66] dark:text-[#949ba4]">
    <EyeIcon className="h-3.5 w-3.5" />
    Only you can see this
  </div>
);

export const spamDemo: Demo = {
  id: "spam",
  label: "Spam filter",
  icon: ScanSearchIcon,
  description: "Delete spam and tell your moderators.",
  event: "Sam sent a message.",
  steps: [
    event("A message is sent"),
    {
      title: "AI Check",
      detail: "Is this message spam?",
      icon: ScanSearchIcon,
      kind: "control",
    },
    {
      title: "Delete channel message",
      detail: "If the answer is yes",
      icon: Trash2Icon,
      kind: "action",
    },
    send("In #mod-log"),
  ],
  reply: (
    <>
      Deleted a message from <Mention name="Sam" /> that looked like spam.
    </>
  ),
};

export const verifyDemo: Demo = {
  id: "verify",
  label: "Verify button",
  icon: BadgeCheckIcon,
  description: "Give members access when they click a button.",
  event: "Alex clicked Verify.",
  steps: [
    button("Verify"),
    {
      title: "Add role to member",
      detail: "Verified",
      icon: UsersIcon,
      kind: "action",
    },
    respond("Only visible to the member"),
  ],
  reply: (
    <>
      You&apos;re verified. Have fun!
      <OnlyYou />
    </>
  ),
};

export const rankDemo: Demo = {
  id: "rank",
  label: "Rank command",
  icon: TrophyIcon,
  description: "Show members their level and XP.",
  command: "rank",
  steps: [
    command("/rank"),
    {
      title: "Get stored variable",
      detail: "The member's XP",
      icon: VariableIcon,
      kind: "action",
    },
    respond("Level, XP, and what's missing"),
  ],
  // Level n needs 100 * n * n XP, like in the Leveling template.
  reply: "You're level 3 with 1,120 XP. 480 XP to go until level 4.",
};

export const aiChoiceDemo: Demo = {
  id: "ai-choice",
  label: "Sort questions",
  icon: SplitIcon,
  description: "Send each question to the right team.",
  event: "Alex asked a question.",
  steps: [
    event("A message is sent"),
    {
      title: "AI Choice",
      detail: "Which team is this for?",
      icon: SplitIcon,
      kind: "control",
    },
    send("In the thread, to the Billing team"),
  ],
  reply: (
    <>
      <Mention name="Billing" /> <Mention name="Alex" /> has a question about a
      refund.
    </>
  ),
};

export const erlcCommandDemo: Demo = {
  id: "erlc-announce",
  label: "Announcements",
  icon: Gamepad2Icon,
  description: "Talk to everyone in the game from Discord.",
  command: "announce",
  steps: [
    command("/announce message"),
    {
      title: "Run ER:LC command",
      detail: "Shows the message in the game",
      icon: Gamepad2Icon,
      kind: "action",
    },
    respond("That it was sent"),
  ],
  reply: "Everyone in the game can see your announcement now.",
};

export const robloxJoinDemo: Demo = {
  id: "roblox-join",
  label: "Join requests",
  icon: LogInIcon,
  description: "Let verified members into your group.",
  command: "joingroup",
  steps: [
    command("/joingroup"),
    {
      title: "Get Bloxlink user",
      detail: "Finds their Roblox account",
      icon: UserSearchIcon,
      kind: "action",
    },
    {
      title: "Answer Roblox join request",
      detail: "Accept",
      icon: LogInIcon,
      kind: "action",
    },
    respond("Welcome to the group"),
  ],
  reply: "Your request was accepted. Welcome to the group!",
};

export const transcriptDemo: Demo = {
  id: "transcripts",
  label: "Transcripts",
  icon: ScrollTextIcon,
  description:
    "Create transcript saves up to the last 500 messages of a channel as a web page, with a password if you want.",
  command: "close",
  steps: [
    command("/close"),
    {
      title: "Create transcript",
      detail: "Cookie API, of #ticket-42",
      icon: ScrollTextIcon,
      kind: "action",
    },
    respond("The link to the transcript"),
  ],
  reply: (
    <>
      Transcript saved, closing the ticket.
      <div className="mt-2 max-w-sm rounded border-l-4 border-primary bg-[#f2f3f5] p-3 dark:bg-[#2b2d31]">
        <div className="font-semibold text-[#006ce7] dark:text-[#00a8fc]">
          Transcript of #ticket-42
        </div>
        <div className="text-sm text-[#5c5e66] dark:text-[#949ba4]">
          128 messages, password protected
        </div>
        <div className="mt-2 space-y-1.5">
          {[70, 45, 85].map((width) => (
            <div key={width} className="flex items-center gap-2">
              <div className="h-4 w-4 flex-none rounded-full bg-[#5865f2]/60" />
              <div
                className="h-2 rounded bg-[#c4c9ce] dark:bg-[#4e5058]"
                style={{ width: `${width}%` }}
              />
            </div>
          ))}
        </div>
      </div>
    </>
  ),
};

export const cookieApiDemos: Demo[] = [
  {
    id: "cards",
    label: "Welcome cards",
    icon: IdCardIcon,
    description:
      "Generate card turns a design from Cookie API's Card Builder into an image, with the member's name and avatar filled in.",
    event: "Sam joined the server.",
    steps: [
      event("A member joins"),
      {
        title: "Generate card",
        detail: "Cookie API, with their name and avatar",
        icon: IdCardIcon,
        kind: "action",
      },
      send("In #welcome"),
    ],
    reply: (
      <>
        Welcome to the server, <Mention name="Sam" />!
        <WelcomeCard
          name="Sam"
          color="#8b5cf6"
          className="mt-2 max-w-sm text-[11px]"
        />
      </>
    ),
  },
  transcriptDemo,
  {
    id: "captcha",
    label: "Captcha",
    icon: ShieldCheckIcon,
    description:
      "Create captcha sends a captcha page from Cloudflare or Google, and Check captcha tells you if the member solved it.",
    event: "Sam clicked Verify.",
    steps: [
      button("Verify"),
      {
        title: "Create captcha",
        detail: "Cookie API, by Cloudflare",
        icon: ShieldCheckIcon,
        kind: "action",
      },
      respond("Only visible to the member"),
    ],
    reply: (
      <>
        Solve the captcha to get the Verified role.
        <div>
          <span className="mt-2 inline-flex items-center gap-1.5 rounded bg-[#4e5058] px-4 py-1.5 text-sm font-medium text-white">
            Open captcha
            <ExternalLinkIcon className="h-3.5 w-3.5" />
          </span>
        </div>
        <OnlyYou />
      </>
    ),
  },
  {
    id: "minecraft",
    label: "Minecraft",
    icon: PickaxeIcon,
    description:
      "Verify Minecraft player gets the Java or Bedrock player behind a code from Cookie API's verification server.",
    command: "link",
    steps: [
      command("/link code"),
      {
        title: "Verify Minecraft player",
        detail: "Cookie API, with the code",
        icon: PickaxeIcon,
        kind: "action",
      },
      {
        title: "Edit member nickname",
        detail: "The player's name",
        icon: UserPenIcon,
        kind: "action",
      },
      respond("Who they're linked to"),
    ],
    reply: (
      <div className="flex items-center gap-3">
        <PixelHead className="h-12 w-12 flex-none" />
        <div>
          Linked <span className="font-semibold">Steve</span> (Java Edition).
          Your nickname is now Steve.
        </div>
      </div>
    ),
  },
  {
    id: "qr",
    label: "QR codes",
    icon: QrCodeIcon,
    description:
      "Generate QR code makes a QR code for a link, with squares or dots and your logo in the middle.",
    command: "qr",
    steps: [
      command("/qr"),
      {
        title: "Generate QR code",
        detail: "Cookie API, for your website",
        icon: QrCodeIcon,
        kind: "action",
      },
      respond("The QR code"),
    ],
    reply: (
      <>
        Scan to visit our website.
        <QrCode className="mt-2 h-32 w-32" />
      </>
    ),
  },
];
