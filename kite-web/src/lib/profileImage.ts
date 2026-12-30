import { toast } from "sonner";

// Profile images are sent as JSON with the image as a data URI, which the
// API's body limit has to fit.
const maxProfileImageSize = 5 * 1024 * 1024;
export const profileImageTypes = "image/png,image/jpeg,image/gif,image/webp";

// readProfileImage returns the file as a data URI, or undefined with a toast
// if it's too large.
export function readProfileImage(file: File) {
  if (file.size > maxProfileImageSize) {
    toast.error("Images can be at most 5 MB");
    return Promise.resolve(undefined);
  }
  return new Promise<string>((resolve, reject) => {
    const reader = new FileReader();
    reader.onload = () => resolve(reader.result as string);
    reader.onerror = () => reject(reader.error);
    reader.readAsDataURL(file);
  });
}

// isAnimatedImage is whether cropping the data URI on a canvas would lose its
// animation. Any GIF counts, a WebP has an ANIM chunk near its start.
export function isAnimatedImage(image: string) {
  if (image.startsWith("data:image/gif")) return true;
  if (!image.startsWith("data:image/webp")) return false;
  return atob(image.slice(image.indexOf(",") + 1, 4200).slice(0, 4096)).includes(
    "ANIM"
  );
}
