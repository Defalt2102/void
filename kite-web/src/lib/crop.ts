// Cutting a square out of a picture, like in VoidSync. Positions are parts of
// the square's side, so any size gives the same result.
export interface Cut {
  zoom: number;
  x: number;
  y: number;
  // Quarter turns.
  turn: number;
  flip: boolean;
}

export const maxZoom = 5;
export const whole: Cut = { zoom: 1, x: 0, y: 0, turn: 0, flip: false };

// fitCut keeps the square covered.
export function fitCut(w: number, h: number, c: Cut): Cut {
  const [a, b] = c.turn % 2 ? [h, w] : [w, h];
  const zoom = Math.min(maxZoom, Math.max(1, c.zoom));
  const short = Math.min(a, b);
  const hold = (v: number, side: number) => {
    const m = ((side / short) * zoom - 1) / 2;
    return Math.min(m, Math.max(-m, v)) + 0;
  };
  return { ...c, zoom, x: hold(c.x, a), y: hold(c.y, b) };
}

// zoomCut zooms so that the spot at x, y (from the middle) stays where it is.
export function zoomCut(c: Cut, zoom: number, x = 0, y = 0): Cut {
  const z = Math.min(maxZoom, Math.max(1, zoom));
  const k = z / c.zoom;
  return { ...c, zoom: z, x: x - (x - c.x) * k, y: y - (y - c.y) * k };
}

export function drawCut(
  canvas: HTMLCanvasElement,
  img: HTMLImageElement,
  c: Cut,
  size: number
) {
  canvas.width = canvas.height = size;
  const g = canvas.getContext("2d")!;
  const s = (size / Math.min(img.width, img.height)) * c.zoom;
  g.imageSmoothingQuality = "high";
  g.translate(size / 2 + c.x * size, size / 2 + c.y * size);
  g.scale(c.flip ? -s : s, s);
  g.rotate((c.turn * Math.PI) / 2);
  g.drawImage(img, -img.width / 2, -img.height / 2);
}
