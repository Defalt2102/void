// A grid that is a row to swipe through on phones, so many big cards don't make
// the page endless. The row reaches the edges of the screen, and the next card
// peeks in.
export const swipeRow =
  "no-scrollbar -mx-5 flex snap-x snap-mandatory scroll-px-5 overflow-x-auto px-5 pb-12 sm:-mx-8 sm:scroll-px-8 sm:px-8 md:mx-0 md:grid md:overflow-visible md:p-0";
export const swipeItem = "w-[86%] flex-none snap-start md:w-auto";
