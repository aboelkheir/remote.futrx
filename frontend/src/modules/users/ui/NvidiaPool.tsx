import { useState } from "preact/hooks";
import { useConfirm } from "@/core/hooks/useConfirm.ts";
import { useNvidiaPool } from "@/modules/users/hooks/useNvidiaPool.ts";

export function NvidiaPool() {
  const { rows, busy, error, edit } = useNvidiaPool();
  const [label, setLabel] = useState("");
  const [key, setKey] = useState("");
  const confirm = useConfirm();
  const first = rows.find((row) => !row.disabled);
  return (
    <section class="space-y-3 rounded-lg border border-line bg-surface p-4 text-sm">
      <h2 class="font-semibold">NVIDIA · Kimi K3.1 Pro</h2>
      <p class="text-xs text-ink-300">
        Add keys authorized for team use. Temporary gateway errors try the next
        enabled key. Rate limits pause retries.
      </p>
      <form
        class="flex flex-wrap gap-2"
        onSubmit={async (e) => {
          e.preventDefault();
          if (await edit({ action: "add", label, key })) {
            setLabel("");
            setKey("");
          }
        }}
      >
        <input
          class="rounded border border-line bg-inset p-2"
          required
          maxLength={64}
          aria-label="Key label"
          placeholder="Key label"
          value={label}
          onInput={(e) => setLabel(e.currentTarget.value)}
        />
        <input
          class="min-w-0 flex-1 rounded border border-line bg-inset p-2"
          required
          type="password"
          autoComplete="new-password"
          aria-label="NVIDIA API key"
          placeholder="NVIDIA API key"
          value={key}
          onInput={(e) => setKey(e.currentTarget.value.trim())}
        />
        <button disabled={busy} class="btn btn-primary btn-sm">
          Add API key
        </button>
      </form>
      {error && (
        <p role="alert" class="text-accent-red">
          {error}
        </p>
      )}
      {busy && <p role="status">Updating keys…</p>}
      {rows.map((row, i) => (
        <div
          key={row.id}
          class="flex flex-wrap items-center gap-3 border-t border-line pt-2"
        >
          <span class="flex-1 break-all">
            {i + 1}. {row.label}
          </span>
          <span class="text-xs text-ink-300">
            {row.disabled ? "Disabled" : row === first ? "Primary" : "Standby"}
          </span>
          {i > 0 && (
            <button
              disabled={busy}
              class="btn btn-sm"
              onClick={() => void edit({ action: "up", id: row.id })}
            >
              Move up
            </button>
          )}
          <button
            class="btn btn-sm"
            disabled={busy}
            onClick={() =>
              void edit({
                action: row.disabled ? "enable" : "disable",
                id: row.id,
              })
            }
          >
            {row.disabled ? "Enable" : "Disable"}
          </button>
          <button
            class="btn btn-sm text-accent-red"
            disabled={busy}
            onClick={() =>
              void confirm({
                title: "Remove NVIDIA key",
                description: "This cannot be undone.",
                message: row.label,
                confirmLabel: "Remove",
                pendingLabel: "Removing…",
                action: async () => {
                  await edit({ action: "remove", id: row.id });
                },
              })
            }
          >
            Remove
          </button>
        </div>
      ))}
      <p class="text-xs text-ink-300">
        In Harnesses, add one OpenCode login per person using{" "}
        <code>nvidia-team:username</code>. Replace username with a unique label,
        then assign that login below.
      </p>
    </section>
  );
}
