import AdminPage from "@/components/app/AdminPage";
import ConfirmDialog from "@/components/common/ConfirmDialog";
import LoadingButton from "@/components/common/LoadingButton";
import { Badge } from "@/components/ui/badge";
import { Card } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { Textarea } from "@/components/ui/textarea";
import {
  useAdminPopupCreateMutation,
  useAdminPopupDeleteMutation,
} from "@/lib/api/mutations";
import { useAdminPopups } from "@/lib/hooks/api";
import { AdminPopup } from "@/lib/types/wire.gen";
import { useRouter } from "next/router";
import { useEffect, useState } from "react";
import { toast } from "sonner";

// AdminPopupsPage is where admins show users a message in the dashboard. The
// apps link to it with the owner filled in.
export default function AdminPopupsPage() {
  return (
    <AdminPage
      title="Popups"
      description="Messages users see in Voidlink until they close them, newest first."
      className="container max-w-3xl py-12"
    >
      <div className="space-y-8">
        <PopupForm />
        <PopupList />
      </div>
    </AdminPage>
  );
}

function PopupForm() {
  const router = useRouter();
  const createMutation = useAdminPopupCreateMutation();
  const [target, setTarget] = useState<"user" | "everyone">("user");
  const [recipient, setRecipient] = useState("");
  const [title, setTitle] = useState("");
  const [content, setContent] = useState("");

  const linkedUser = router.query.user;
  useEffect(() => {
    if (typeof linkedUser !== "string") return;
    setTarget("user");
    setRecipient(linkedUser);
  }, [linkedUser]);

  const everyone = target === "everyone";
  const to = everyone ? "every user of Voidlink" : recipient.trim();

  async function send() {
    const res = await createMutation.mutateAsync({
      title: title.trim(),
      content: content.trim(),
      everyone,
      recipient: everyone ? undefined : recipient.trim(),
    });
    if (!res.success) {
      toast.error(`Failed to send: ${res.error.message}`);
      return;
    }
    toast.success("Popup sent");
    setTitle("");
    setContent("");
  }

  return (
    <Card className="p-5 space-y-3">
      <div>
        <div className="font-semibold">Send a popup</div>
        <p className="text-sm text-muted-foreground">
          They see it the next time they open Voidlink, or within a few minutes
          if it&apos;s open.
        </p>
      </div>
      <Select
        value={target}
        onValueChange={(v) => setTarget(v as "user" | "everyone")}
      >
        <SelectTrigger aria-label="Send to">
          <SelectValue />
        </SelectTrigger>
        <SelectContent>
          <SelectItem value="user">One user</SelectItem>
          <SelectItem value="everyone">Everyone</SelectItem>
        </SelectContent>
      </Select>
      {!everyone && (
        <Input
          value={recipient}
          aria-label="Recipient"
          placeholder="Discord ID or username"
          onChange={(e) => setRecipient(e.target.value)}
        />
      )}
      <Input
        value={title}
        maxLength={100}
        aria-label="Title"
        placeholder="Title"
        onChange={(e) => setTitle(e.target.value)}
      />
      <Textarea
        value={content}
        maxLength={2000}
        rows={5}
        aria-label="Message"
        placeholder="Message"
        onChange={(e) => setContent(e.target.value)}
      />
      <ConfirmDialog
        title={`Send to ${to}?`}
        description="You can take it back later, but only from those who haven't seen it."
        onConfirm={send}
      >
        <LoadingButton
          loading={createMutation.isPending}
          disabled={!to || !title.trim() || !content.trim()}
        >
          Send
        </LoadingButton>
      </ConfirmDialog>
    </Card>
  );
}

function PopupList() {
  const popups = useAdminPopups();
  if (popups && !popups.length) {
    return (
      <p className="text-sm text-muted-foreground">No popups were sent yet.</p>
    );
  }
  return (
    <div className="space-y-4">
      {popups?.map((p) => p && <Popup key={p.id} popup={p} />)}
    </div>
  );
}

function Popup({ popup }: { popup: AdminPopup }) {
  const deleteMutation = useAdminPopupDeleteMutation();

  async function remove() {
    const res = await deleteMutation.mutateAsync(popup.id);
    if (!res.success) {
      toast.error(`Failed to delete: ${res.error.message}`);
      return;
    }
    toast.success("Popup deleted");
  }

  return (
    <Card className="p-5 space-y-3">
      <div className="flex flex-wrap items-center gap-2">
        <span className="font-semibold break-words">{popup.title}</span>
        <Badge variant="outline">
          {popup.user_id
            ? `${popup.user_display_name} (@${popup.user_discord_username})`
            : "Everyone"}
        </Badge>
      </div>
      <p className="text-sm whitespace-pre-wrap break-words">{popup.content}</p>
      <div className="text-xs text-muted-foreground">
        Sent {new Date(popup.created_at).toLocaleString()} ·{" "}
        {popup.user_id
          ? popup.reads
            ? "Seen"
            : "Not seen yet"
          : `Seen by ${popup.reads}`}
      </div>
      <ConfirmDialog
        title="Delete this popup?"
        description="Users who haven't seen it won't see it anymore."
        onConfirm={remove}
      >
        <LoadingButton
          size="sm"
          variant="outline"
          loading={deleteMutation.isPending}
        >
          Delete
        </LoadingButton>
      </ConfirmDialog>
    </Card>
  );
}
