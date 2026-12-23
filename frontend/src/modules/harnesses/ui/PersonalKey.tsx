import { PersonalLogins } from "@/modules/harnesses/ui/PersonalLogins.tsx";
import { usePersonalKey } from "@/modules/harnesses/hooks/usePersonalKey.ts";
import { useState } from "preact/hooks";
export function PersonalKey({
  onSaved,
}: {
  onSaved: (revision: number) => void;
}) {
  const { busy, error, saved, save } = usePersonalKey();
  const [provider, setProvider] = useState("anthropic");
  const [key, setKey] = useState("");
  return (
    <>
      <PersonalLogins onSaved={onSaved} saved={saved} />
      <form
        class="rounded-card border border-line bg-surface p-4 space-y-3 text-left text-sm"
        onSubmit={async (e) => {
          e.preventDefault();
          const result = await save(provider, key);
          if (result) {
            setKey("");
            onSaved(result.assignmentRevision ?? 0);
          }
        }}
      >
        <h2 class="font-semibold">Personal OpenCode account</h2>
        <p class="text-xs text-ink-300">
          Use a dedicated API key. Project members with terminal access can read
          credentials in shared containers. Use a private project for personal
          keys.
        </p>
        <select
          class="rounded bg-inset border border-line p-2 w-full"
          aria-label="Provider"
          value={provider}
          onChange={(e) => {
            setProvider(e.currentTarget.value);
            setKey("");
          }}
        >
          <option value="openai-login">ChatGPT · OpenCode OAuth export</option>
          <option value="openai">OpenAI</option>
          <option value="anthropic">Anthropic</option>
        </select>
        <input
          class="rounded bg-inset border border-line p-2 w-full"
          required
          type="password"
          autoComplete="new-password"
          aria-label="Personal API key"
          placeholder={
            provider === "openai-login"
              ? "Paste one OpenCode OAuth export"
              : "API key"
          }
          value={key}
          onInput={(e) => setKey(e.currentTarget.value)}
        />
        {error && (
          <p role="alert" class="text-accent-red">
            {error}
          </p>
        )}
        {saved && (
          <p role="status">
            Saved. Your role determines which accounts you can use.
          </p>
        )}
        <button
          type="submit"
          class="btn btn-primary btn-sm"
          disabled={busy || !key.trim()}
        >
          {busy ? "Saving…" : "Add personal key"}
        </button>
      </form>
    </>
  );
}
