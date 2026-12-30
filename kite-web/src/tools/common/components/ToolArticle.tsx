import { FAQProps } from "@/components/home/HomeFAQSections";
import Reveal from "@/components/site/Reveal";
import { SectionHeading } from "@/components/site/Section";
import { ReactNode } from "react";

// Explains a tool below it, which is also what search engines read.
export default function ToolArticle({
  children,
  faqs,
}: {
  children: ReactNode;
  faqs: FAQProps[];
}) {
  return (
    <>
      <div className="prose max-w-3xl text-foreground dark:prose-invert prose-headings:font-semibold prose-a:text-primary prose-code:before:content-none prose-code:after:content-none [&>:first-child]:mt-0">
        {children}
      </div>
      <div className="mt-16 sm:mt-20">
        <SectionHeading title="Frequently asked questions" />
        <Reveal stagger className="grid gap-4 md:grid-cols-2">
          {faqs.map((faq) => (
            <div key={faq.question} className="site-card p-6">
              <h3 className="font-semibold">{faq.question}</h3>
              <p className="mt-2 text-muted-foreground">{faq.answer}</p>
            </div>
          ))}
        </Reveal>
      </div>
    </>
  );
}
