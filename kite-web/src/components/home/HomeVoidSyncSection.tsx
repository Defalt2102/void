import darkShot from "@/assets/voidsync/dark.webp";
import lightShot from "@/assets/voidsync/light.webp";
import { Button } from "@/components/ui/button";
import {
  ArrowUpRightIcon,
  ImagesIcon,
  MessagesSquareIcon,
  TvIcon,
} from "lucide-react";
import BlackHole from "../site/BlackHole";
import Reveal from "../site/Reveal";
import { Section } from "../site/Section";
import { voidsyncUrl } from "../site/VoidSyncLink";

const points = [
  { icon: ImagesIcon, text: "Art, streams, and news in blocks you arrange" },
  { icon: MessagesSquareIcon, text: "Chats and shared boards with friends" },
  { icon: TvIcon, text: "Watchrooms and radio that play in step" },
];

const shots = [
  { src: darkShot.src, className: "hidden dark:block" },
  { src: lightShot.src, className: "dark:hidden" },
];

export default function HomeVoidSyncSection() {
  if (!voidsyncUrl) return null;

  return (
    <Section id="voidsync">
      <Reveal className="site-card group/vs grid overflow-hidden lg:grid-cols-[minmax(0,1fr)_minmax(0,1.25fr)]">
        <div className="p-6 sm:p-10">
          <BlackHole size={44} className="ml-9 mt-6" />
          <h2 className="site-title mt-12 text-3xl md:text-4xl">
            Step into VoidSync
          </h2>
          <p className="mt-4 text-pretty text-lg text-muted-foreground">
            Voidlink&apos;s sister project: one endless canvas for everything
            you follow, live and together with your friends.
          </p>
          <ul className="mt-6 space-y-3">
            {points.map((point) => (
              <li key={point.text} className="flex gap-3">
                <point.icon className="mt-0.5 h-5 w-5 flex-none text-primary" />
                {point.text}
              </li>
            ))}
          </ul>
          <Button asChild size="lg" className="mt-8 w-full sm:w-auto">
            <a href={voidsyncUrl} target="_blank" rel="noopener">
              Open VoidSync
              <ArrowUpRightIcon className="ml-2 h-4 w-4 transition-transform group-hover/vs:-translate-y-0.5 group-hover/vs:translate-x-0.5" />
            </a>
          </Button>
        </div>

        {/* Runs off the edge of the card. The hidden one is never loaded. */}
        <div className="relative h-56 sm:h-80 lg:h-auto">
          {shots.map((shot) => (
            <img
              key={shot.src}
              src={shot.src}
              alt="A VoidSync canvas with blocks for art, streams, news, and chat"
              width={1600}
              height={1000}
              loading="lazy"
              decoding="async"
              className={`absolute left-6 top-0 h-full w-full rounded-tl-xl border-l border-t object-cover object-left-top transition-transform duration-700 [transition-timing-function:var(--ease)] group-hover/vs:-translate-x-2 sm:left-10 lg:left-0 lg:top-10 ${shot.className}`}
            />
          ))}
        </div>
      </Reveal>
    </Section>
  );
}
