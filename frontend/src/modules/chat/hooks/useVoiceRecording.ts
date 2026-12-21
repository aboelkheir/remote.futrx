import { transcribeAudio } from "@/modules/chat/services/voice.ts";
import { useEffect, useRef, useState } from "preact/hooks";

export function useVoiceRecording({
  text,
  onTextChange,
}: {
  text: string;
  onTextChange: (text: string) => void;
}) {
  const [phase, setPhase] = useState<
    "idle" | "requesting" | "recording" | "transcribing"
  >("idle");
  const [error, setError] = useState("");
  const recorder = useRef<MediaRecorder | null>(null);
  const stream = useRef<MediaStream | null>(null);
  const latestText = useRef(text);
  latestText.current = text;

  const mounted = useRef(true);
  useEffect(
    () => () => {
      mounted.current = false;
      if (recorder.current) recorder.current.onstop = null;
      if (recorder.current?.state === "recording") recorder.current.stop();
      stream.current?.getTracks().forEach((track) => track.stop());
    },
    [],
  );

  async function transcribe(blob: Blob) {
    if (!blob.size) {
      setError("No audio was recorded. Try again.");
      setPhase("idle");
      return;
    }
    if (blob.size > 25 * 1024 * 1024) {
      setError("Recording is too large. Keep it under 25 MB.");
      setPhase("idle");
      return;
    }
    setPhase("transcribing");
    try {
      const transcript = await transcribeAudio(blob);
      if (!mounted.current) return;
      const prefix = latestText.current.trimEnd();
      onTextChange(prefix ? `${prefix}\n${transcript}` : transcript);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Transcription failed");
    } finally {
      setPhase("idle");
    }
  }

  async function toggle() {
    if (phase === "recording") {
      if (recorder.current?.state === "recording") recorder.current.stop();
      return;
    }
    if (phase !== "idle") return;
    setError("");
    if (
      !navigator.mediaDevices?.getUserMedia ||
      typeof MediaRecorder === "undefined"
    ) {
      setError("Microphone recording is unavailable in this browser.");
      return;
    }
    try {
      setPhase("requesting");
      const audio = await navigator.mediaDevices.getUserMedia({ audio: true });
      if (!mounted.current) {
        audio.getTracks().forEach((track) => track.stop());
        return;
      }
      stream.current = audio;
      const mimeType = [
        "audio/webm;codecs=opus",
        "audio/mp4",
        "audio/ogg;codecs=opus",
      ].find((type) => MediaRecorder.isTypeSupported(type));
      const instance = new MediaRecorder(
        audio,
        mimeType ? { mimeType } : undefined,
      );
      const chunks: Blob[] = [];
      instance.ondataavailable = (event) => {
        if (event.data.size) chunks.push(event.data);
      };
      instance.onstop = () => {
        audio.getTracks().forEach((track) => track.stop());
        stream.current = null;
        recorder.current = null;
        void transcribe(new Blob(chunks, { type: instance.mimeType }));
      };
      recorder.current = instance;
      instance.start();
      setPhase("recording");
    } catch (err) {
      stream.current?.getTracks().forEach((track) => track.stop());
      stream.current = null;
      setPhase("idle");
      setError(
        err instanceof Error ? err.message : "Could not start the microphone",
      );
    }
  }

  return { phase, error, toggle };
}
