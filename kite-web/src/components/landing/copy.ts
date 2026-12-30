import { FAQProps } from "@/components/home/HomeFAQSections";
import { CodeIcon, SparklesIcon } from "lucide-react";
import { Point } from "./Points";

// Copy that several landing pages share.
export const openSourcePoint: Point = {
  icon: CodeIcon,
  title: "Open source",
  description:
    "Voidlink's code is on GitHub. You can see how your bot runs, or host Voidlink yourself.",
};

export const aiBuilderPoint: Point = {
  icon: SparklesIcon,
  title: "AI that builds blocks you can change",
  description:
    "Connect Claude or ChatGPT to Voidlink and describe what a command should do. It adds and connects the blocks. You see every step it built and can change any block yourself.",
};

export const freeFaq: FAQProps = {
  question: "Is Voidlink really free?",
  answer:
    "Yes. Your bot is hosted 24/7 for free, even with no activity. There are no paid plans.",
};

export const noCodeFaq: FAQProps = {
  question: "Do I need to know how to code?",
  answer:
    "No. You build commands by connecting blocks in a visual editor. You can also connect Claude or ChatGPT to Voidlink and describe the command there.",
};
