import { Dela_Gothic_One, Onest } from "next/font/google";

// The fonts of VoidSync. Only the public site loads them.
const body = Onest({ subsets: ["latin"], variable: "--font-body" });
const display = Dela_Gothic_One({
  subsets: ["latin"],
  weight: "400",
  variable: "--font-display",
});

// Everything the site's look needs on an element outside the page, like a
// dialog in <body>.
export const siteClasses = ["void-site", body.variable, display.variable];
