import { Button } from "@/components/ui/button";
import Link from "next/link";
import { useState } from "react";
import { Demo, demos as allDemos } from "./demos";
import FlowDemo from "./FlowDemo";
import { ArrowLink } from "./Section";
import SiteTabs from "./SiteTabs";

// Pick a kind of bot and watch its flow run. name has to be unique on a page.
export default function DemoTabs({
  name = "demos",
  demos = allDemos,
}: {
  name?: string;
  demos?: Demo[];
}) {
  const [id, setId] = useState(demos[0].id);
  const demo = demos.find((d) => d.id === id) ?? demos[0];

  return (
    <div>
      <SiteTabs
        name={name}
        label="Example bots"
        tabs={demos}
        value={demo.id}
        onChange={setId}
        className="mx-auto"
      />
      <div
        id={`${name}-panel`}
        role="tabpanel"
        aria-labelledby={`${name}-${demo.id}`}
        className="mt-6"
      >
        {/* Room for the tallest flow, so the page doesn't jump. */}
        <FlowDemo demo={demo} wide className="md:[&>*]:min-h-[430px]" />
        <div className="mt-5 flex flex-col items-start justify-between gap-4 sm:flex-row sm:items-center">
          <p className="text-muted-foreground">{demo.description}</p>
          <div className="flex flex-none items-center gap-5">
            {demo.page && <ArrowLink href={demo.page}>Learn more</ArrowLink>}
            {demo.template && (
              <Button asChild>
                <Link href={demo.template}>See the template</Link>
              </Button>
            )}
          </div>
        </div>
      </div>
    </div>
  );
}
