import Link from "next/link";
import dynamic from "next/dynamic";
import { useEffect, useState } from "react";
import { SearchIcon } from "lucide-react";
import logo from "@/assets/logo/purple@scalable.svg";
import HomeNavbarMenu from "./HomeNavbarMenu";
import HomeNavbarMobile from "./HomeNavbarMobile";
import { Button } from "../ui/button";
import { useResponseData } from "@/lib/hooks/api";
import { useUserQuery } from "@/lib/api/queries";
import { Skeleton } from "../ui/skeleton";
import ThemeSwitch from "../common/ThemeSwitch";
import VoidSyncLink from "../site/VoidSyncLink";
import { loginUrl } from "@/lib/api/client";

const SiteSearch = dynamic(() => import("../site/SiteSearch"), { ssr: false });

const iconClass =
  "h-9 w-9 flex-none text-muted-foreground hover:text-foreground";

export default function HomeNavbar() {
  const userQuery = useUserQuery();
  const user = useResponseData(userQuery);

  const [searching, setSearching] = useState(false);
  // Stays mounted after the first time, so it can close with its animation.
  const [searched, setSearched] = useState(false);
  const search = (open: boolean) => {
    setSearching(open);
    if (open) setSearched(true);
  };

  useEffect(() => {
    const onKeyDown = (e: KeyboardEvent) => {
      if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === "k") {
        e.preventDefault();
        setSearched(true);
        setSearching((open) => !open);
      }
    };
    window.addEventListener("keydown", onKeyDown);
    return () => window.removeEventListener("keydown", onKeyDown);
  }, []);

  return (
    <header className="sticky top-0 z-50 w-full px-3 pt-3">
      {/* A bar that floats over the canvas, like in VoidSync. Without a blur
      behind it, which would be painted again on every frame of a scroll. */}
      <div className="mx-auto flex h-14 max-w-6xl items-center gap-1 rounded-[18px] border bg-card/95 pl-4 pr-2 shadow-[var(--site-shadow)]">
        <Link
          href="/"
          className="group/logo mr-3 flex flex-none items-center gap-2.5 rounded-md outline-none focus-visible:ring-2 focus-visible:ring-ring"
        >
          <img
            src={logo.src}
            className="h-7 w-7 transition-transform duration-700 [transition-timing-function:var(--spring)] group-hover/logo:rotate-[24deg] group-hover/logo:scale-110"
            alt=""
          />
          <span className="site-title text-[17px]">Voidlink</span>
        </Link>

        <HomeNavbarMenu className="hidden lg:flex" />

        <div className="ml-auto flex items-center gap-1">
          <Button
            variant="ghost"
            size="icon"
            className={iconClass}
            onClick={() => search(true)}
            aria-label="Search"
            title="Search (Ctrl K)"
          >
            <SearchIcon className="h-[18px] w-[18px]" />
          </Button>
          <ThemeSwitch
            className={`m-0 hidden sm:inline-flex ${iconClass} [&_svg]:h-[18px] [&_svg]:w-[18px]`}
          />
          <VoidSyncLink className="mx-1 hidden sm:inline-flex" />

          {userQuery.isPending ? (
            <Skeleton className="h-9 w-20" />
          ) : user ? (
            <Button size="sm" asChild>
              <Link href="/apps">Open app</Link>
            </Button>
          ) : (
            <Button size="sm" asChild>
              <a href={loginUrl}>Log in</a>
            </Button>
          )}

          <HomeNavbarMobile user={user} className="lg:hidden" />
        </div>
      </div>
      {searched && <SiteSearch open={searching} onOpenChange={search} />}
    </header>
  );
}
