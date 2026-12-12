"use client";

import { useCallback, useRef, useState } from "react";
import { apiSend, errorMessage } from "@/lib/client";

export interface ChatMessage {
  role: "user" | "assistant";
  content: string;
}

export const MAX_INPUT = 1000;

export function useChat(initial: ChatMessage[] = []) {
  const [messages, setMessages] = useState<ChatMessage[]>(initial);
  const [suggestions, setSuggestions] = useState<string[]>([]);
  const [pending, setPending] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const busy = useRef(false);

  const send = useCallback(
    async (text: string) => {
      const content = text.trim().slice(0, MAX_INPUT);
      if (!content || busy.current) return;
      busy.current = true;
      setError(null);
      setPending(true);
      const next = [...messages, { role: "user" as const, content }];
      setMessages(next);
      try {
        // Only the real conversation is sent (never the sample messages shown on load), capped to the last 20 turns.
        const history = next.slice(initial.length).filter((m) => m.content).slice(-20);
        const res = await apiSend<{ reply: string; suggestions?: string[] }>("POST", "/api/chat", { messages: history });
        setMessages((m) => [...m, { role: "assistant", content: res.reply }]);
        setSuggestions(res.suggestions ?? []);
      } catch (e) {
        setError(errorMessage(e));
      } finally {
        busy.current = false;
        setPending(false);
      }
    },
    [messages, initial.length],
  );

  const reset = useCallback(() => {
    setMessages(initial);
    setSuggestions([]);
    setError(null);
  }, [initial]);

  return { messages, suggestions, pending, error, send, reset };
}
