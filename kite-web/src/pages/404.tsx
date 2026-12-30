import HomeFooter from "@/components/home/HomeFooter";
import HomeLayout from "@/components/home/HomeLayout";
import BlackHole from "@/components/site/BlackHole";
import { siteWidth } from "@/components/site/Section";
import { Button } from "@/components/ui/button";
import { cn } from "@/lib/utils";
import Link from "next/link";

export default function NotFoundPage() {
  return (
    <HomeLayout title="Page not found" noindex>
      {/* Clipped, because the glow of the black hole is wider than a phone. */}
      <section className="overflow-hidden">
        <div className={cn(siteWidth, "pb-24 pt-36 text-center sm:pt-44")}>
          <BlackHole size="clamp(96px, 14vw, 150px)" className="mx-auto" />
          <h1 className="site-title mt-28 text-4xl sm:mt-36 md:text-6xl">
            Page not found
          </h1>
          <p className="mx-auto mt-5 max-w-xl text-lg text-muted-foreground">
            There&apos;s nothing at this address. It may have moved, or the link
            has a typo.
          </p>
          <div className="mt-8 flex flex-col justify-center gap-3 sm:flex-row">
            <Button asChild size="lg">
              <Link href="/">Go to the homepage</Link>
            </Button>
            <Button asChild size="lg" variant="outline">
              <Link href="/marketplace">Browse the Marketplace</Link>
            </Button>
          </div>
        </div>
      </section>
      <HomeFooter />
    </HomeLayout>
  );
}
