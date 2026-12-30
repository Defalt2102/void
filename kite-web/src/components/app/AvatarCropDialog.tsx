import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { Switch } from "@/components/ui/switch";
import { Cut, drawCut, fitCut, maxZoom, whole, zoomCut } from "@/lib/crop";
import { isAnimatedImage } from "@/lib/profileImage";
import { FlipHorizontal2, Minus, Plus, RotateCw } from "lucide-react";
import { KeyboardEvent, PointerEvent, useEffect, useRef, useState } from "react";

// The largest side of a cropped avatar.
const outputSize = 512;

// AvatarCropDialog places a picked avatar in its circle, like VoidSync's
// cropper. It's open while image, a data URI, is set.
export default function AvatarCropDialog({
  image,
  onCancel,
  onApply,
}: {
  image: string | null;
  onCancel: () => void;
  onApply: (image: string) => void;
}) {
  return (
    <Dialog open={!!image} onOpenChange={(open) => !open && onCancel()}>
      <DialogContent className="max-w-sm">
        <DialogHeader>
          <DialogTitle>Your new avatar</DialogTitle>
          <DialogDescription>
            Drag to move the picture, scroll or pinch to zoom.
          </DialogDescription>
        </DialogHeader>
        {image && (
          <Cutter
            key={image}
            image={image}
            onCancel={onCancel}
            onApply={onApply}
          />
        )}
      </DialogContent>
    </Dialog>
  );
}

function Cutter({
  image,
  onCancel,
  onApply,
}: {
  image: string;
  onCancel: () => void;
  onApply: (image: string) => void;
}) {
  // A state, as the dialog's content is only there after the first effects.
  const [canvas, setCanvas] = useState<HTMLCanvasElement | null>(null);
  const [img, setImg] = useState<HTMLImageElement | null>(null);
  const [failed, setFailed] = useState(false);
  const [cut, setCut] = useState<Cut>(whole);
  const [moving] = useState(() => isAnimatedImage(image));
  const [keep, setKeep] = useState(moving);
  const fingers = useRef(new Map<number, { x: number; y: number }>());

  const change = (f: (c: Cut) => Cut) =>
    setCut((c) => (img ? fitCut(img.width, img.height, f(c)) : c));

  useEffect(() => {
    let here = true;
    const el = new Image();
    el.src = image;
    el.decode().then(
      () => here && setImg(el),
      () => here && setFailed(true)
    );
    return () => {
      here = false;
    };
  }, [image]);

  const shown = keep ? whole : cut;
  useEffect(() => {
    if (img && canvas) drawCut(canvas, img, shown, outputSize);
  }, [img, canvas, shown]);

  // React's own wheel handler can't stop the page from scrolling.
  useEffect(() => {
    if (!canvas) return;
    const wheel = (e: WheelEvent) => {
      e.preventDefault();
      if (keep || !img) return;
      const r = canvas.getBoundingClientRect();
      const x = (e.clientX - r.x) / r.width - 0.5;
      const y = (e.clientY - r.y) / r.height - 0.5;
      const k = Math.exp(-e.deltaY * (e.deltaMode ? 0.05 : 0.0016));
      setCut((c) =>
        fitCut(img.width, img.height, zoomCut(c, c.zoom * k, x, y))
      );
    };
    canvas.addEventListener("wheel", wheel, { passive: false });
    return () => canvas.removeEventListener("wheel", wheel);
  }, [canvas, img, keep]);

  // One pointer moves the picture, two also zoom it.
  function move(e: PointerEvent) {
    const all = fingers.current;
    if (!all.has(e.pointerId) || keep || !canvas) return;
    const r = canvas.getBoundingClientRect();
    const before = Array.from(all.values());
    all.set(e.pointerId, { x: e.clientX, y: e.clientY });
    const after = Array.from(all.values());
    const n = after.length;
    const mid = (p: typeof after) => ({
      x: p.reduce((s, q) => s + q.x, 0) / n,
      y: p.reduce((s, q) => s + q.y, 0) / n,
    });
    const gap = (p: typeof after) =>
      n > 1 ? Math.hypot(p[0].x - p[1].x, p[0].y - p[1].y) : 1;
    const a = mid(before);
    const b = mid(after);
    const k = gap(after) / (gap(before) || 1);
    change((c) =>
      zoomCut(
        { ...c, x: c.x + (b.x - a.x) / r.width, y: c.y + (b.y - a.y) / r.height },
        c.zoom * k,
        (b.x - r.x) / r.width - 0.5,
        (b.y - r.y) / r.height - 0.5
      )
    );
  }

  function keys(e: KeyboardEvent) {
    const d = (
      {
        ArrowLeft: [-0.02, 0],
        ArrowRight: [0.02, 0],
        ArrowUp: [0, -0.02],
        ArrowDown: [0, 0.02],
      } as Record<string, number[]>
    )[e.key];
    if (keep || (!d && !["+", "-", "="].includes(e.key))) return;
    e.preventDefault();
    change((c) =>
      d
        ? { ...c, x: c.x + d[0], y: c.y + d[1] }
        : zoomCut(c, c.zoom * (e.key === "-" ? 0.9 : 1.1))
    );
  }

  const up = (e: PointerEvent) => {
    fingers.current.delete(e.pointerId);
  };

  // Turning also turns where the picture sits. A mirrored picture turns the
  // other way.
  const turn = () =>
    change((c) => ({
      ...c,
      turn: (c.turn + (c.flip ? 3 : 1)) % 4,
      x: -c.y,
      y: c.x,
    }));

  function apply() {
    if (keep) return onApply(image);
    const out = document.createElement("canvas");
    const side = Math.min(img!.width, img!.height) / cut.zoom;
    drawCut(
      out,
      img!,
      cut,
      Math.round(Math.min(outputSize, Math.max(128, side)))
    );
    // WebP keeps the upload small, browsers without it write a PNG.
    onApply(out.toDataURL("image/webp", 0.92));
  }

  return (
    <>
      <div className="relative mx-auto aspect-square w-full max-w-[20rem] overflow-hidden rounded-2xl bg-muted">
        <canvas
          ref={setCanvas}
          tabIndex={0}
          role="img"
          aria-label="The picture. Drag or use the arrow keys to move it, plus and minus to zoom."
          className="block h-full w-full touch-none cursor-grab active:cursor-grabbing"
          onKeyDown={keys}
          onPointerDown={(e) => {
            e.currentTarget.setPointerCapture(e.pointerId);
            fingers.current.set(e.pointerId, { x: e.clientX, y: e.clientY });
          }}
          onPointerMove={move}
          onPointerUp={up}
          onPointerCancel={up}
        />
        <div className="pointer-events-none absolute inset-0 rounded-full border-2 border-white/60 shadow-[0_0_0_999px_rgba(0,0,0,0.6)]" />
      </div>

      {!keep && (
        <div className="flex items-center gap-1">
          <IconButton
            label="Zoom out"
            onClick={() => change((c) => zoomCut(c, c.zoom / 1.2))}
          >
            <Minus className="h-4 w-4" />
          </IconButton>
          <input
            type="range"
            aria-label="Zoom"
            className="min-w-0 flex-1 accent-primary"
            min={0}
            max={1}
            step={0.001}
            value={Math.log(cut.zoom) / Math.log(maxZoom)}
            onChange={(e) =>
              change((c) => zoomCut(c, maxZoom ** Number(e.target.value)))
            }
          />
          <IconButton
            label="Zoom in"
            onClick={() => change((c) => zoomCut(c, c.zoom * 1.2))}
          >
            <Plus className="h-4 w-4" />
          </IconButton>
          <IconButton label="Turn" onClick={turn}>
            <RotateCw className="h-4 w-4" />
          </IconButton>
          <IconButton
            label="Mirror"
            onClick={() => change((c) => ({ ...c, flip: !c.flip, x: -c.x }))}
          >
            <FlipHorizontal2 className="h-4 w-4" />
          </IconButton>
        </div>
      )}

      {moving && (
        <label className="flex items-center justify-between gap-3 text-sm">
          <span>Keep it animated (turn off to crop a still one)</span>
          <Switch checked={keep} onCheckedChange={setKeep} />
        </label>
      )}
      {failed && (
        <p className="text-sm text-destructive" role="alert">
          This file isn&apos;t an image your browser can read.
        </p>
      )}

      <DialogFooter>
        <Button type="button" variant="ghost" onClick={onCancel}>
          Cancel
        </Button>
        <Button type="button" disabled={!img} onClick={apply}>
          Use this picture
        </Button>
      </DialogFooter>
    </>
  );
}

function IconButton({
  label,
  onClick,
  children,
}: {
  label: string;
  onClick: () => void;
  children: React.ReactNode;
}) {
  return (
    <Button
      type="button"
      variant="ghost"
      size="icon"
      aria-label={label}
      title={label}
      onClick={onClick}
    >
      {children}
    </Button>
  );
}
