import { Check, ExternalLink, Key, Loader } from "@/core/ui/icons.tsx";
import { useVoiceSettings } from "@/modules/users/hooks/useVoiceSettings.ts";
export function VoiceTranscriptionSettings() {
  const { settings, apiKey, setApiKey, loading, saving, error, save, remove } =
    useVoiceSettings();
  return (
    <section class="rounded-card border border-line bg-surface overflow-hidden">
      <header class="px-4 py-3 flex items-start gap-3 border-b border-line">
        <div class="h-9 w-9 rounded-md bg-tint border border-line grid place-items-center flex-none">
          <Key class="w-4 h-4 text-ink-200" />
        </div>
        <div class="flex-1 min-w-0">
          <div class="flex items-center gap-2">
            <div class="text-[14.5px] font-semibold text-ink-50">
              Voice transcription
            </div>
            {loading ? (
              <Loader class="w-3.5 h-3.5 text-ink-300 animate-spin" />
            ) : settings?.configured ? (
              <span class="inline-flex items-center gap-1 text-[11px] text-accent-green">
                <Check class="w-3.5 h-3.5" /> configured
              </span>
            ) : (
              <span class="text-[11px] text-accent-yellow">API key needed</span>
            )}
          </div>
          <div class="text-[12px] text-ink-300 mt-1 leading-relaxed">
            The microphone in chat uses OpenAI speech to text. Enabling this
            sends recordings from team members to OpenAI and may incur API
            charges.
          </div>
        </div>
      </header>
      <form onSubmit={save} class="p-3 space-y-3">
        <a
          href="https://platform.openai.com/api-keys"
          target="_blank"
          rel="noreferrer"
          class="inline-flex items-center gap-1 text-xs text-accent-blue hover:underline"
        >
          Create a key in your API organization{" "}
          <ExternalLink class="w-3.5 h-3.5" />
        </a>
        <label class="block space-y-1.5">
          <span class="text-xs text-ink-300">OpenAI API key</span>
          <input
            type="password"
            value={apiKey}
            onInput={(event) =>
              setApiKey((event.currentTarget as HTMLInputElement).value)
            }
            placeholder={
              settings?.configured
                ? "Enter a new key to replace the current one"
                : "Paste your API key"
            }
            autocomplete="new-password"
            spellcheck={false}
            class="w-full h-10 rounded-md bg-inset border border-line px-3 text-sm text-ink-100 placeholder:text-ink-400 focus:outline-none focus:border-accent-blue"
          />
        </label>
        {error && (
          <div role="alert" class="text-xs text-accent-red">
            {error}
          </div>
        )}
        <div class="flex items-center gap-3">
          <button
            type="submit"
            disabled={saving || loading || !apiKey.trim()}
            class="btn btn-primary disabled:opacity-50 inline-flex items-center gap-2"
          >
            {saving && <Loader class="w-3.5 h-3.5 animate-spin" />}
            {settings?.configured ? "Update API key" : "Save API key"}
          </button>
          {settings?.configured && (
            <button
              type="button"
              onClick={() => void remove()}
              disabled={saving}
              class="btn disabled:opacity-50"
            >
              Remove key
            </button>
          )}
        </div>
      </form>
    </section>
  );
}
