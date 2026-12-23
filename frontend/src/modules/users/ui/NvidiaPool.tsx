import { useState } from "preact/hooks";
import { useConfirm } from "@/core/hooks/useConfirm.ts";
import { useNvidiaPool } from "@/modules/users/hooks/useNvidiaPool.ts";
import type { NvidiaKey } from "@/modules/users/models/user.ts";
const blank = {
  id: "",
  label: "",
  provider: "NVIDIA",
  baseUrl: "https://integrate.api.nvidia.com/v1",
  multi: 1,
  recipients: "",
  key: "",
};
const field =
  "w-full rounded border border-line bg-inset px-3 py-2 mt-1 text-sm text-ink-100";
export function NvidiaPool({ personal = false }: { personal?: boolean }) {
  const { rows, busy, error, message, edit } = useNvidiaPool(personal);
  const [form, setForm] = useState(blank);
  const [open, setOpen] = useState(false);
  const confirm = useConfirm();
  function start(row?: NvidiaKey) {
    setForm(
      row
        ? {
            ...blank,
            id: row.id,
            label: row.label,
            provider: row.provider,
            baseUrl: row.baseUrl,
            multi: row.multi,
            recipients: row.shares?.join(", ") ?? "",
          }
        : blank,
    );
    setOpen(true);
  }
  const { recipients, ...fields } = form;
  const body = {
    ...fields,
    shares: recipients
      .split(",")
      .map((s) => s.trim())
      .filter(Boolean),
  };

  return (
    <section class="space-y-3 rounded-lg border border-line bg-surface p-4 text-sm">
      <header class="flex items-center justify-between gap-3">
        <h2 class="font-semibold">
          {personal ? "Personal" : "Client"} AI connections
        </h2>
        <button
          type="button"
          class="btn btn-primary btn-sm"
          disabled={busy || open}
          onClick={() => start()}
        >
          Add connection
        </button>
      </header>
      <p class="text-xs text-ink-300">
        {personal
          ? "Only you can use your keys until you share them."
          : "Available to all members unless you assign specific users."}{" "}
        Choose a model in Chat → OpenCode. Keys are tried in order for the same
        source, endpoint and model.
      </p>
      {open && (
        <form
          class="space-y-3 border-t border-line pt-3"
          onSubmit={async (e) => {
            e.preventDefault();
            if (await edit({ ...body, action: form.id ? "edit" : "add" })) {
              setForm(blank);
              setOpen(false);
            }
          }}
        >
          <div class="grid gap-3 sm:grid-cols-2">
            <label>
              Provider
              <input
                class={field}
                required
                maxLength={64}
                value={form.provider}
                onInput={(e) =>
                  setForm({ ...form, provider: e.currentTarget.value })
                }
              />
            </label>
            <label>
              Key label
              <input
                class={field}
                required
                maxLength={64}
                placeholder="Production 1"
                value={form.label}
                onInput={(e) =>
                  setForm({ ...form, label: e.currentTarget.value })
                }
              />
            </label>
            <label class="sm:col-span-2">
              Base URL · OpenAI-compatible
              <input
                type="url"
                class={field}
                required
                pattern="https://.*"
                value={form.baseUrl}
                onInput={(e) =>
                  setForm({ ...form, baseUrl: e.currentTarget.value })
                }
              />
            </label>
            <label>
              API key
              <input
                class={field}
                type="password"
                autoComplete="new-password"
                required={!form.id}
                placeholder={
                  form.id ? "Leave blank to keep current key" : "Paste API key"
                }
                value={form.key}
                onInput={(e) =>
                  setForm({ ...form, key: e.currentTarget.value.trim() })
                }
              />
            </label>
            <label>
              Multiplier
              <input
                class={field}
                type="number"
                required
                min="0.001"
                step="any"
                max="10000"
                value={form.multi || ""}
                onInput={(e) =>
                  setForm({ ...form, multi: Number(e.currentTarget.value) })
                }
              />
            </label>
            <label class="sm:col-span-2">
              {personal ? "Share with" : "Assign to"} · comma-separated user
              emails
              <input
                class={field}
                placeholder={personal ? "Private" : "All members"}
                value={form.recipients}
                onInput={(e) =>
                  setForm({ ...form, recipients: e.currentTarget.value })
                }
              />
            </label>
          </div>
          <div class="flex flex-wrap gap-2">
            <button class="btn btn-primary btn-sm" disabled={busy}>
              Save
            </button>
            <button
              type="button"
              class="btn btn-sm"
              disabled={busy || !form.key || !form.label}
              onClick={() => void edit({ ...body, action: "test" })}
            >
              Test connection
            </button>
            <button
              class="btn btn-sm"
              type="button"
              disabled={busy}
              onClick={() => {
                setForm(blank);
                setOpen(false);
              }}
            >
              Cancel
            </button>
          </div>
        </form>
      )}
      {error && (
        <p role="alert" class="text-accent-red">
          {error}
        </p>
      )}
      {(busy || message) && (
        <p role="status" class="text-xs text-ink-300">
          {busy ? "Checking connections…" : message}
        </p>
      )}
      {rows.map((row, i) => (
        <div
          key={row.id}
          class="flex flex-wrap items-center gap-2 border-t border-line pt-3"
        >
          <div class="min-w-0 flex-1 break-words">
            <strong>
              {i + 1}. {row.label}
            </strong>{" "}
            · {row.provider} · ×{row.multi}
            <div class="text-xs text-ink-300 break-all">{row.baseUrl}</div>
            <div class="text-xs text-ink-300">
              {row.disabled ? "Disabled · " : ""}
              {row.shares?.join(", ") || (personal ? "Private" : "All members")}
            </div>
          </div>
          {i > 0 && (
            <button
              class="btn btn-sm"
              disabled={busy || open}
              onClick={() => void edit({ action: "up", id: row.id })}
            >
              Move up
            </button>
          )}
          <button
            class="btn btn-sm"
            disabled={busy || open}
            onClick={() => start(row)}
          >
            Edit
          </button>
          <button
            class="btn btn-sm"
            disabled={busy || open}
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
            disabled={busy || open}
            onClick={() =>
              void confirm({
                title: "Remove connection",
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
    </section>
  );
}
