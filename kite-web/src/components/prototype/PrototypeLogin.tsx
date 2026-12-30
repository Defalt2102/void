import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { errorMessage } from "@/lib/api/client";
import { usePrototypeLoginMutation } from "@/lib/api/mutations";
import { FormEvent, useState } from "react";

export default function PrototypeLogin() {
  const [username, setUsername] = useState("");
  const [password, setPassword] = useState("");
  const login = usePrototypeLoginMutation();

  const error = login.error
    ? errorMessage(login.error)
    : login.data && !login.data.success
    ? login.data.error.message
    : null;

  function submit(e: FormEvent) {
    e.preventDefault();
    login.mutate(
      { username, password },
      { onSuccess: (res) => !res.success && setPassword("") }
    );
  }

  return (
    <form
      // Without JavaScript the login must not end up in the address.
      method="post"
      onSubmit={submit}
      className="site-card max-w-sm space-y-4 p-6"
    >
      <h2 className="text-lg font-semibold">Admin login</h2>
      <div className="space-y-2">
        <Label htmlFor="username">Username</Label>
        <Input
          id="username"
          autoComplete="username"
          autoCapitalize="none"
          required
          value={username}
          onChange={(e) => setUsername(e.target.value)}
        />
      </div>
      <div className="space-y-2">
        <Label htmlFor="password">Password</Label>
        <Input
          id="password"
          type="password"
          autoComplete="current-password"
          required
          value={password}
          onChange={(e) => setPassword(e.target.value)}
        />
      </div>
      {error && (
        <p role="alert" className="text-sm text-destructive">
          {error}
        </p>
      )}
      <Button type="submit" className="w-full" disabled={login.isPending}>
        Log in
      </Button>
    </form>
  );
}
