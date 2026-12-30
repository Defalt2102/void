import purpleLogo from "@/assets/logo/purple@scalable.svg";
import { Button } from "@/components/ui/button";
import env from "@/lib/env/client";
import { cn } from "@/lib/utils";
import Link from "next/link";
import BlackHole from "../site/BlackHole";
import Reveal from "../site/Reveal";
import { siteWidth } from "../site/Section";

// light is a smaller version for pages where the content should keep the
// attention, like the marketplace.
export default function HomeCTASection({ light }: { light?: boolean }) {
  if (light) {
    return (
      <section id="cta" className={cn(siteWidth, "pb-16")}>
        <div className="site-card flex flex-col gap-5 p-6 md:flex-row md:items-center">
          <img src={purpleLogo.src} alt="" className="h-10 w-10 flex-none" />
          <div className="flex-1">
            <h2 className="text-lg font-semibold">
              Make your own Discord bot with Voidlink
            </h2>
            <p className="mt-1 text-sm text-muted-foreground">
              Add templates or build commands with blocks. Free to start, hosted
              24/7.
            </p>
          </div>
          <Button asChild className="flex-none">
            <Link href="/apps">Get started for free</Link>
          </Button>
        </div>
      </section>
    );
  }

  return (
    // Clipped, because the glow of the black hole is wider than a phone.
    <section id="cta" className="overflow-hidden">
      <div className={cn(siteWidth, "pb-24 pt-28 text-center sm:pt-36")}>
        <BlackHole size="clamp(84px, 11vw, 120px)" className="mx-auto" />
        <Reveal className="mt-24 sm:mt-28">
          <h2 className="site-title text-4xl md:text-6xl">
            Make your own Discord bot
          </h2>
          <p className="mx-auto mt-5 max-w-xl text-lg text-muted-foreground">
            Free to start, no credit card. Your bot is online in a few minutes.
          </p>
          <div className="mt-8 flex flex-col justify-center gap-3 sm:flex-row">
            <Button asChild size="lg">
              <Link href="/apps">Get started for free</Link>
            </Button>
            <Button asChild variant="outline" size="lg">
              <a
                href={env.NEXT_PUBLIC_DISCORD_LINK}
                target="_blank"
                rel="noopener"
              >
                Join the Discord server
              </a>
            </Button>
          </div>
        </Reveal>
      </div>
    </section>
  );
}
