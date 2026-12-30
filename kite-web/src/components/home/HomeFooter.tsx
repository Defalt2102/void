import logo from "@/assets/logo/purple@scalable.svg";
import Link from "next/link";
import { siteWidth } from "../site/Section";
import VoidSyncLink from "../site/VoidSyncLink";
import { footerGroups, isExternal, legalLinks } from "./navLinks";

const linkClass =
  "rounded text-muted-foreground outline-none transition-colors hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring";

function FooterLink({ title, href }: { title: string; href: string }) {
  return isExternal(href) ? (
    <a href={href} target="_blank" rel="noopener" className={linkClass}>
      {title}
    </a>
  ) : (
    <Link href={href} className={linkClass}>
      {title}
    </Link>
  );
}

export default function HomeFooter() {
  return (
    <footer id="footer" className="border-t bg-card/95 text-sm">
      <div className={siteWidth}>
        <div className="grid grid-cols-2 gap-x-8 gap-y-10 py-14 sm:grid-cols-3 lg:grid-cols-5">
          {footerGroups.map((group) => (
            <div key={group.title}>
              <h3 className="font-semibold">{group.title}</h3>
              <ul className="mt-4 space-y-2.5">
                {group.links.map((link) => (
                  <li key={link.href}>
                    <FooterLink {...link} />
                  </li>
                ))}
              </ul>
            </div>
          ))}
        </div>

        <div className="flex flex-wrap items-center justify-between gap-x-8 gap-y-5 border-t py-7">
          <Link href="/" className="flex items-center gap-2.5">
            <img src={logo.src} alt="" className="h-8 w-8" />
            <span className="site-title text-lg">Voidlink</span>
          </Link>
          <ul className="flex flex-wrap gap-x-6 gap-y-2">
            {legalLinks.map((link) => (
              <li key={link.href}>
                <FooterLink {...link} />
              </li>
            ))}
          </ul>
          <VoidSyncLink />
        </div>

        <p className="pb-8 text-muted-foreground">
          Copyright &copy; {new Date().getFullYear()} made by{" "}
          <a
            target="_blank"
            rel="noopener"
            href="https://merlinfuchs.com"
            className="text-primary hover:underline"
          >
            Merlin Fuchs
          </a>{" "}
          and{" "}
          <a
            target="_blank"
            rel="noreferrer noopener"
            href="https://github.com/merlinfuchs/kite/graphs/contributors?all=1"
            className="text-primary hover:underline"
          >
            contributors
          </a>
        </p>
      </div>
    </footer>
  );
}
