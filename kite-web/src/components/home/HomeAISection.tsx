import { CheckIcon, SparklesIcon } from "lucide-react";
import Link from "next/link";

const points = [
  "Connect Claude or ChatGPT to Voidlink and describe what your bot should do.",
  "The AI adds and connects the blocks. You can open every flow and change it.",
  "Your bot can use AI too. It answers questions and searches the web without an API key.",
];

export default function HomeAISection() {
  return (
    <section id="ai" className="scroll-mt-16 container py-16 sm:py-24">
      <div className="grid grid-cols-1 lg:grid-cols-2 gap-12 items-center">
        <div>
          <h2 className="text-3xl md:text-4xl font-bold">
            Describe it, and AI builds it
          </h2>
          <p className="text-xl text-muted-foreground mt-4">
            Build your bot from the AI you already use. Tell it what your
            command should do in your own words.
          </p>
          <ul className="mt-6 space-y-3">
            {points.map((point) => (
              <li key={point} className="flex gap-3">
                <CheckIcon className="flex-none w-5 h-5 mt-0.5 text-primary" />
                <span>{point}</span>
              </li>
            ))}
          </ul>
          <p className="mt-6 text-muted-foreground">
            It works with Claude, ChatGPT, Claude Code, and more.{" "}
            <Link
              href="/discord-mcp-server"
              className="text-primary hover:underline"
            >
              See how to connect them
            </Link>
            .
          </p>
        </div>

        {/* A simplified chat with an AI client that's connected to Voidlink. */}
        <div className="rounded-xl border bg-card shadow-sm p-5 space-y-4">
          <div className="flex items-center gap-2 font-semibold">
            <SparklesIcon className="w-5 h-5 text-primary" />
            Claude or ChatGPT
          </div>
          <div className="flex justify-end">
            <div className="rounded-lg bg-primary text-primary-foreground px-4 py-2 max-w-[85%]">
              Make a /purge command that deletes the last messages and says how
              many were deleted.
            </div>
          </div>
          <div className="rounded-lg bg-muted px-4 py-2 max-w-[85%]">
            I added a number argument for how many messages to delete, a Bulk
            delete messages block and a reply with the count. You can use
            /purge in your server now.
          </div>
        </div>
      </div>
    </section>
  );
}
