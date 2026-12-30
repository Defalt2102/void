import { CheckIcon } from "lucide-react";
import { useRef } from "react";
import { useOnScreen } from "../site/motion";
import Reveal from "../site/Reveal";
import { ArrowLink, Section, SectionHeading } from "../site/Section";
import {
  ProfileMockup,
  rotatingStatuses,
  StatusMockup,
} from "./ProfileMockups";

const points = [
  "Set your own status and activity, like Watching #support.",
  "Rotate through up to 10 statuses, or change the status from a flow.",
  "Give your bot an animated avatar and banner.",
];

export default function HomeProfileSection() {
  const ref = useRef<HTMLDivElement>(null);
  const onScreen = useOnScreen(ref);
  // A single status doesn't rotate, which stops the timers off the screen.
  const statuses = onScreen ? rotatingStatuses : rotatingStatuses.slice(0, 1);
  const key = String(onScreen);

  return (
    <Section id="profile">
      <div className="grid grid-cols-1 items-center gap-10 lg:grid-cols-2 lg:gap-14">
        <div className="lg:order-last">
          <SectionHeading title="Make the bot look like yours">
            Your bot shows up in Discord with your own name, avatar, and status.
          </SectionHeading>
          <ul className="space-y-3">
            {points.map((point) => (
              <li key={point} className="flex gap-3">
                <CheckIcon className="mt-0.5 h-5 w-5 flex-none text-primary" />
                <span>{point}</span>
              </li>
            ))}
          </ul>
          <ArrowLink href="/features" className="mt-6">
            See what else it can do
          </ArrowLink>
        </div>

        <div ref={ref}>
          <Reveal
            stagger
            className="mx-auto grid max-w-lg items-center gap-4 sm:grid-cols-2"
          >
            <ProfileMockup key={`profile-${key}`} statuses={statuses} />
            <div className="hidden sm:block">
              <StatusMockup key={`status-${key}`} statuses={statuses} />
            </div>
          </Reveal>
        </div>
      </div>
    </Section>
  );
}
