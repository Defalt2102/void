import env from "@/lib/env/client";
import { ChevronDownIcon } from "lucide-react";
import { ArrowLink, Section, SectionHeading } from "../site/Section";

export interface FAQProps {
  question: string;
  answer: string;
}

export const FAQList: FAQProps[] = [
  {
    question: "What is Voidlink?",
    answer:
      "Voidlink is a free, open source Discord bot maker. You build commands and event listeners in a visual editor by connecting blocks, and Voidlink hosts your bot 24/7. You don't need to write any code.",
  },
  {
    question: "Is Voidlink free to use?",
    answer:
      "Yes. Every bot starts on the free plan, which includes 24/7 hosting, slash commands, event listeners, and custom status. There are no paid plans.",
  },
  {
    question: "Do I need to know how to code?",
    answer:
      'No. You build your bot by connecting blocks like "Ban member", "Send message" or "Ask AI". You can also connect Claude or ChatGPT to Voidlink, describe a command, and it builds it for you. Or add a template from the Marketplace for moderation, welcome messages, or an AI chatbot.',
  },
  {
    question: "Can I customize the name and avatar of my Discord bot?",
    answer:
      'Yes. Your bot is your own Discord application, so you choose its name and avatar. You can also set its status for free on every plan. Until you do, it shows "Powered by nuggetguild.com".',
  },
  {
    question: "Does my bot need to be used to stay online?",
    answer:
      "No. Voidlink keeps your bot online whether it's used or not, on every plan. You don't need to run a command or watch an ad to keep it running.",
  },
  {
    question: "What can my bot do?",
    answer:
      "Voidlink supports slash commands, buttons, select menus, modals and event listeners for things like new members, messages, reactions and server boosts. Your flows can manage members, roles, channels and messages, store data in variables, send requests to other APIs and use AI.",
  },
  {
    question: "What are credits?",
    answer:
      "Most actions your bot takes, like sending a message or banning a member, cost 1 credit. Credits are only used when your bot does something, so being online costs nothing. Conditions, loops and reading data like members or messages are free, and AI blocks cost more. The free plan includes 999,999 credits per month, which is enough for most servers. If your bot runs out, it stays online, but its commands and events pause and anyone who uses it is told why, until the next month begins.",
  },
  {
    question: "How many servers can I add my bot to?",
    answer: "On the free plan your bot can be in up to 100 servers.",
  },
  {
    question: "Can I create multiple bots?",
    answer: "Yes. You can create up to 10 bots with Voidlink.",
  },
];

export default function HomeFAQSection({
  faqs = FAQList,
  className,
}: {
  faqs?: FAQProps[];
  className?: string;
}) {
  return (
    <Section id="faq" className={className}>
      <div className="grid gap-x-12 lg:grid-cols-[minmax(0,1fr)_minmax(0,1.9fr)]">
        <div className="lg:sticky lg:top-28 lg:self-start">
          <SectionHeading title="Frequently asked questions">
            Still have questions?{" "}
            <ArrowLink href={env.NEXT_PUBLIC_DISCORD_LINK}>
              Join the Discord server
            </ArrowLink>
          </SectionHeading>
        </div>

        <div className="site-card divide-y self-start">
          {faqs.map(({ question, answer }) => (
            <FAQItem key={question} question={question} answer={answer} />
          ))}
        </div>
      </div>
    </Section>
  );
}

function FAQItem({ question, answer }: FAQProps) {
  return (
    <details className="group/faq relative">
      <summary className="flex cursor-pointer list-none items-center justify-between gap-4 rounded-[18px] px-5 py-4 font-semibold outline-none transition-colors hover:text-primary focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-ring [&::-webkit-details-marker]:hidden">
        <h3>{question}</h3>
        <ChevronDownIcon className="h-4 w-4 flex-none text-muted-foreground transition-transform duration-500 [transition-timing-function:var(--spring)] group-open/faq:-rotate-180" />
      </summary>
      <p className="px-5 pb-5 text-muted-foreground duration-300 animate-in fade-in slide-in-from-top-2">
        {answer}
      </p>
    </details>
  );
}
