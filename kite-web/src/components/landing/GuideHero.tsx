import { PageHero } from "@/components/site/Section";
import { GuideContents } from "./GuideStep";
import HeroActions, { BackLink, Tags } from "./HeroActions";

// The top of a guide, with its steps next to the title.
export default function GuideHero({
  title,
  intro,
  steps,
}: {
  title: string;
  intro: string;
  steps: string[];
}) {
  return (
    <PageHero
      above={<BackLink href="/guides">All guides</BackLink>}
      title={title}
      intro={intro}
      actions={
        <>
          <HeroActions />
          <div className="w-full [&>*]:mt-2">
            <Tags tags={["About 10 minutes", "No code"]} />
          </div>
        </>
      }
      aside={<GuideContents steps={steps} />}
    />
  );
}
