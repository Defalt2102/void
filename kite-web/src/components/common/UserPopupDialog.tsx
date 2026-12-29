import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@/components/ui/alert-dialog";
import { useUserPopupReadMutation } from "@/lib/api/mutations";
import { useUserPopupsQuery, useUserQuery } from "@/lib/api/queries";
import { useState } from "react";

// UserPopupDialog shows logged in users the messages the admins sent them, one
// after another, until they close them.
export default function UserPopupDialog() {
  const { data: user } = useUserQuery();
  const { data } = useUserPopupsQuery(!!user?.success);
  const readMutation = useUserPopupReadMutation();
  const [closed, setClosed] = useState<string[]>([]);

  const popup = data?.success
    ? data.data.find((p) => p && !closed.includes(p.id))
    : undefined;

  function close() {
    if (!popup) return;
    // Closes at once. If remembering it fails, it's shown again next time.
    setClosed([...closed, popup.id]);
    readMutation.mutate(popup.id);
  }

  return (
    <AlertDialog open={!!popup}>
      <AlertDialogContent onEscapeKeyDown={close}>
        <AlertDialogHeader>
          <AlertDialogTitle className="break-words">
            {popup?.title}
          </AlertDialogTitle>
          <AlertDialogDescription className="max-h-[60vh] overflow-y-auto whitespace-pre-wrap break-words">
            {popup?.content}
          </AlertDialogDescription>
        </AlertDialogHeader>
        <AlertDialogFooter>
          <AlertDialogAction onClick={close}>Got it</AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  );
}
