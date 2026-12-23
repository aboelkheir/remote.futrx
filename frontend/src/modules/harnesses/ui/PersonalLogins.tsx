import { usePersonalLogins } from "@/modules/harnesses/hooks/usePersonalLogins.ts";
import { useAuthContext } from "@/modules/auth/hooks/useAuthContext.ts";
export function PersonalLogins({
  saved,
  onSaved,
}: {
  saved: boolean;
  onSaved: (revision: number) => void;
}) {
  const { agentAuth } = useAuthContext();
  const { items, login, busy, error, message, start, share, submitCode } =
    usePersonalLogins(saved, onSaved);
  return (
    <section class="rounded-card border border-line bg-surface p-4 space-y-3 text-left text-sm">
      <h2 class="font-semibold">Personal sign-ins</h2>
      <p class="text-xs text-ink-300">
        Sign in to add a private account. Share only with people you trust.
        Native CLI credentials may be readable by members with terminal access
        in shared projects.
      </p>
      <div class="flex gap-2 flex-wrap">
        {agentAuth.providers
          .filter(
            (p) =>
              ["managed-code", "managed-device"].includes(
                p.authentication.mode,
              ) && p.status.accounts,
          )
          .map((p) => (
            <button
              key={p.provider}
              type="button"
              class="btn btn-sm"
              disabled={busy || !!login}
              onClick={() =>
                void start(p.provider, p.authentication.mode === "managed-code")
              }
            >
              Sign in with {p.label}
            </button>
          ))}
      </div>
      {login && (
        <p role="status">
          <a
            class="text-accent-blue underline"
            href={login.url}
            target="_blank"
            rel="noreferrer"
          >
            Open sign-in page
          </a>{" "}
          <code>{login.userCode}</code> · Waiting for sign-in…
        </p>
      )}
      {login?.needsCode && (
        <form
          class="flex gap-2"
          onSubmit={(e) => {
            e.preventDefault();
            void submitCode(
              String(new FormData(e.currentTarget).get("code") ?? ""),
            );
            e.currentTarget.reset();
          }}
        >
          <input
            required
            type="password"
            autoComplete="off"
            class="min-w-0 flex-1 rounded border border-line bg-inset p-2"
            name="code"
            aria-label="Authorization code"
            placeholder="Paste authorization code"
          />
          <button class="btn btn-sm" disabled={busy}>
            Finish sign-in
          </button>
        </form>
      )}
      {items.map((item) => (
        <form
          key={item.id}
          class="space-y-2 border-t border-line pt-3"
          onSubmit={(e) => {
            e.preventDefault();
            void share(
              item.id,
              String(new FormData(e.currentTarget).get("shares") ?? ""),
            );
          }}
        >
          <strong>{item.label}</strong>
          <p class="text-xs text-ink-300">
            {item.shares?.length
              ? "Shared with " + item.shares.join(", ")
              : "Private"}
          </p>
          <div class="flex gap-2">
            <input
              class="min-w-0 flex-1 rounded border border-line bg-inset p-2"
              name="shares"
              aria-label="Share with user emails"
              defaultValue={item.shares?.join(", ") ?? ""}
              placeholder="User emails, comma-separated"
            />
            <button class="btn btn-sm" disabled={busy}>
              Save sharing
            </button>
          </div>
        </form>
      ))}
      {error && (
        <p role="alert" class="text-accent-red">
          {error}
        </p>
      )}
      {message && <p role="status">{message}</p>}
    </section>
  );
}
