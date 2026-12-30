import { cn } from "@/lib/utils";
import {
  CheckIcon,
  MessageCircleReplyIcon,
  SlashSquareIcon,
  SparklesIcon,
  Trash2Icon,
} from "lucide-react";
import { useEffect, useRef, useState } from "react";
import { prefersReducedMotion, useOnScreen } from "../site/motion";
import { ArrowLink, Section, SectionHeading } from "../site/Section";
import SiteBlock from "../site/SiteBlock";

const points = [
  "Connect Claude or ChatGPT to Voidlink and describe what your bot should do.",
  "The AI adds and connects the blocks. You can open every flow and change it.",
  "Your bot can use AI too. It answers questions and searches the web without an API key.",
];

export default function HomeAISection() {
  return (
    <Section id="ai">
      <div className="grid grid-cols-1 items-center gap-10 lg:grid-cols-2 lg:gap-14">
        <div>
          <SectionHeading title="Build it from Claude or ChatGPT">
            Build your bot from the AI you already use. Tell it what your
            command should do in your own words.
          </SectionHeading>
          <ul className="space-y-3">
            {points.map((point) => (
              <li key={point} className="flex gap-3">
                <CheckIcon className="mt-0.5 h-5 w-5 flex-none text-primary" />
                <span>{point}</span>
              </li>
            ))}
          </ul>
          <p className="mt-6 text-muted-foreground">
            It works with Claude, ChatGPT, Claude Code, and more.
          </p>
          <ArrowLink href="/discord-mcp-server" className="mt-2">
            See how to connect them
          </ArrowLink>
        </div>
        <AIChat />
      </div>
    </Section>
  );
}

const blocks = [
  { title: "Command", icon: SlashSquareIcon },
  { title: "Bulk delete messages", icon: Trash2Icon },
  { title: "Create response message", icon: MessageCircleReplyIcon },
];

// A simplified chat with an AI client that's connected to Voidlink. The blocks
// appear one by one once it's scrolled to, then the answer. Everything takes
// its space from the start, so nothing jumps.
function AIChat() {
  const ref = useRef<HTMLDivElement>(null);
  const onScreen = useOnScreen(ref);
  const last = blocks.length + 1;
  const [shown, setShown] = useState(0);

  useEffect(() => {
    if (!onScreen || shown >= last) return;
    if (prefersReducedMotion()) {
      setShown(last);
      return;
    }
    const timer = setTimeout(() => setShown((s) => s + 1), 700);
    return () => clearTimeout(timer);
  }, [onScreen, shown, last]);

  const appear = (step: number) => (shown >= step ? "site-pop" : "opacity-0");

  return (
    <div ref={ref} className="min-w-0">
      <SiteBlock
        title="Claude or ChatGPT"
        icon={SparklesIcon}
        actions={
          <span className="flex flex-none items-center gap-1.5 pr-2 text-xs text-muted-foreground">
            <span className="h-2 w-2 rounded-full bg-green-500" />
            Connected to Voidlink
          </span>
        }
        bodyClassName="space-y-4 p-5"
      >
        <div className="ml-auto w-fit max-w-[85%] rounded-2xl rounded-br-md bg-primary px-4 py-2.5 text-primary-foreground">
          Make a /purge command that deletes the last messages and says how many
          were deleted.
        </div>
        <ul className="space-y-2">
          {blocks.map((block, i) => (
            <li
              key={block.title}
              className={cn(
                "flex w-fit items-center gap-2.5 rounded-xl border bg-background px-3 py-2 text-sm",
                appear(i + 1)
              )}
            >
              <block.icon className="h-4 w-4 text-primary" />
              <span className="font-medium">{block.title}</span>
              <CheckIcon className="h-4 w-4 text-green-700 dark:text-green-400" />
            </li>
          ))}
        </ul>
        <div
          className={cn(
            "max-w-[85%] rounded-2xl rounded-bl-md bg-muted px-4 py-2.5",
            appear(last)
          )}
        >
          I added a number argument for how many messages to delete, a Bulk
          delete messages block, and a reply with the count. You can use /purge
          in your server now.
        </div>
      </SiteBlock>
    </div>
  );
}
