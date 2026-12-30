import logo from "@/assets/logo/purple@scalable.svg";
import HomeFooter from "@/components/home/HomeFooter";
import HomeLayout from "@/components/home/HomeLayout";
import { PageHero } from "@/components/site/Section";
import { Button } from "@/components/ui/button";
import env from "@/lib/env/client";

// The logo with a hard hat on and a hammer next to it.
function LogoAtWork() {
  return (
    <svg
      viewBox="0 0 132 100"
      role="img"
      aria-label="The Voidlink logo with a hard hat on, next to a hammer"
      className="mx-auto w-72 max-w-full md:w-96"
    >
      <image href={logo.src} x="6" y="16" width="84" height="84" />
      <g transform="rotate(-10 48 58)">
        <path
          d="M28 41C28 26 37 19 48 19s20 7 20 22Z"
          fill="#FBBF24"
          stroke="#B45309"
          strokeWidth="1.5"
        />
        <path
          d="M44 18.5h8a1.5 1.5 0 0 1 1.5 1.5v21h-11V20a1.5 1.5 0 0 1 1.5-1.5Z"
          fill="#FCD34D"
          stroke="#B45309"
          strokeWidth="1.5"
        />
        <path
          d="M34 37c0-6 2-10 5-12"
          fill="none"
          stroke="#FEF3C7"
          strokeWidth="2"
          strokeLinecap="round"
        />
        <rect
          x="21"
          y="39"
          width="54"
          height="6"
          rx="3"
          fill="#F59E0B"
          stroke="#B45309"
          strokeWidth="1.5"
        />
      </g>
      <g className="site-hammer">
        <rect
          x="107"
          y="42"
          width="6"
          height="48"
          rx="3"
          fill="#B7794A"
          stroke="#7C4A21"
          strokeWidth="1.5"
        />
        <path
          d="M98 32h16c5 0 9 2 12 7-4-1-7 0-9 3v2H98Z"
          fill="#A8A3B8"
          stroke="#5B5570"
          strokeWidth="1.5"
          strokeLinejoin="round"
        />
        <rect
          x="94"
          y="30"
          width="6"
          height="16"
          rx="1.5"
          fill="#CBC7D6"
          stroke="#5B5570"
          strokeWidth="1.5"
        />
      </g>
    </svg>
  );
}

export default function ImprintPage() {
  return (
    <HomeLayout title="Legal Notice" noindex>
      <PageHero
        center
        above={<LogoAtWork />}
        title="Legal notice"
        intro={
          <>
            <span className="font-semibold text-foreground">
              NuggetStudio Inc., Germany
            </span>
            <br />
            The rest of this page is a work in progress. Until it&apos;s ready,
            you can reach us by email or on Discord.
          </>
        }
        actions={
          <>
            <Button size="lg" asChild>
              <a href={`mailto:${env.NEXT_PUBLIC_CONTACT_EMAIL}`}>Email us</a>
            </Button>
            <Button size="lg" variant="outline" asChild>
              <a
                href={env.NEXT_PUBLIC_DISCORD_LINK}
                target="_blank"
                rel="noreferrer"
              >
                Join our Discord
              </a>
            </Button>
          </>
        }
      />
      <HomeFooter />
    </HomeLayout>
  );
}
