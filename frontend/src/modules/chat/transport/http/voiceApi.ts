import { API_ROUTES } from "@/core/constants/routes.ts";
export async function transcribeAudio(blob: Blob) {
  const extension = blob.type.includes("mp4")
    ? "mp4"
    : blob.type.includes("ogg")
      ? "ogg"
      : "webm";
  const form = new FormData();
  form.append("file", blob, `recording.${extension}`);
  const response = await fetch(API_ROUTES.voiceTranscribe, {
    method: "POST",
    body: form,
  });
  const result = (await response.json()) as { text?: string; error?: string };
  if (!response.ok || !result.text)
    throw new Error(result.error || "Transcription failed");
  return result.text;
}
