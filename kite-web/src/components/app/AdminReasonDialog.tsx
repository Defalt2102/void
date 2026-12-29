import { ReactNode, useState } from "react";
import LoadingButton from "../common/LoadingButton";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from "../ui/dialog";
import { Textarea } from "../ui/textarea";

// AdminReasonDialog asks an admin why before doing something to a user. It
// closes when onConfirm returns true.
export default function AdminReasonDialog({
  title,
  description,
  confirm,
  onConfirm,
  children,
}: {
  title: string;
  description: string;
  confirm: string;
  onConfirm: (reason: string) => Promise<boolean>;
  children: ReactNode;
}) {
  const [open, setOpen] = useState(false);
  const [reason, setReason] = useState("");
  const [loading, setLoading] = useState(false);

  async function submit() {
    setLoading(true);
    try {
      if (await onConfirm(reason.trim())) {
        setOpen(false);
        setReason("");
      }
    } finally {
      setLoading(false);
    }
  }

  return (
    <Dialog open={open} onOpenChange={setOpen}>
      <DialogTrigger asChild>{children}</DialogTrigger>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>{title}</DialogTitle>
          <DialogDescription>{description}</DialogDescription>
        </DialogHeader>
        <Textarea
          value={reason}
          maxLength={1000}
          rows={3}
          aria-label="Reason"
          placeholder="Why, for the owner"
          onChange={(e) => setReason(e.target.value)}
        />
        <DialogFooter>
          <LoadingButton
            variant="destructive"
            loading={loading}
            disabled={!reason.trim()}
            onClick={submit}
          >
            {confirm}
          </LoadingButton>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
