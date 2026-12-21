import { Loader, Microphone, Square } from "@/core/ui/icons.tsx";
import { useVoiceRecording } from "@/modules/chat/hooks/useVoiceRecording.ts";
export function VoiceButton({
  disconnected,
  text,
  onTextChange,
}: {
  disconnected: boolean;
  text: string;
  onTextChange: (text: string) => void;
}) {
  const { phase, error, toggle } = useVoiceRecording({ text, onTextChange });
  return (
    <div class="relative flex-none">
      <button
        type="button"
        onClick={() => void toggle()}
        disabled={
          phase === "requesting" ||
          (disconnected && phase !== "recording") ||
          phase === "transcribing"
        }
        class={`codex-icon-button grid h-8 w-8 place-items-center rounded-control transition-colors active:scale-[0.97] disabled:opacity-40 ${phase === "recording" ? "bg-red-500/20 text-red-400" : "text-ink-400 hover:bg-tint-strong hover:text-ink-100"}`}
        aria-label={
          phase === "recording"
            ? "Stop recording and transcribe"
            : phase === "transcribing"
              ? "Transcribing audio"
              : "Record voice message"
        }
        title={
          phase === "recording"
            ? "Stop and transcribe"
            : "Record and transcribe with OpenAI"
        }
      >
        {phase === "recording" ? (
          <Square class="h-3.5 w-3.5" />
        ) : phase === "transcribing" ? (
          <Loader class="h-4 w-4 animate-spin" />
        ) : (
          <Microphone class="h-4 w-4" />
        )}
      </button>
      {error && (
        <div
          role="alert"
          class="absolute bottom-full right-0 z-30 mb-2 w-64 rounded-control border border-red-500/30 bg-surface px-2 py-1.5 text-xs text-red-400 shadow-pop"
        >
          {error}
        </div>
      )}
    </div>
  );
}
