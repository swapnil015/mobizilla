"use client";

import Image from "next/image";
import { useEffect, useRef, useState } from "react";
import { SendIcon } from "@/components/icons";
import { whatsappHref } from "@/lib/site";
import { MAX_INPUT, useChat, type ChatMessage } from "./useChat";

const GREETING: ChatMessage[] = [
  {
    role: "assistant",
    content: "Hi, I'm dAIno 👋 Ask me about stock, prices, trade-in quotes, repair times or an order. English or Nepali both work.",
  },
];

const STARTERS = ["What's my Galaxy S21 worth?", "Screen repair price for iPhone 12?", "Any iPhone 13 under Rs 60k?", "Talk to a human"];

export function ChatPanel() {
  const { messages, suggestions, pending, error, send, reset } = useChat(GREETING);
  const [text, setText] = useState("");
  const listRef = useRef<HTMLDivElement>(null);
  const inputRef = useRef<HTMLInputElement>(null);

  useEffect(() => {
    listRef.current?.scrollTo({ top: listRef.current.scrollHeight, behavior: "smooth" });
  }, [messages.length, pending]);

  const chips = suggestions.length ? suggestions.slice(0, 4) : STARTERS;

  function ask(t: string) {
    if (t === "Talk to a human") {
      window.open(whatsappHref("Hi Mobizilla, I'd like to talk to someone."), "_blank", "noopener,noreferrer");
      return;
    }
    send(t);
  }

  return (
    <section aria-label="Chat with dAIno" className="flex h-[min(752px,calc(100dvh-140px))] min-h-[560px] flex-col overflow-hidden rounded-[22px] border border-line bg-white shadow-[0_24px_60px_-34px_rgba(14,21,18,0.3)]">
      <header className="flex items-center justify-between border-b border-line px-5 py-3.5">
        <div className="flex items-center gap-3">
          <Image src="/images/mascot/avatar.png" alt="" width={42} height={47} className="size-[44px] rounded-full object-cover" />
          <div>
            <p className="text-[17px] font-semibold leading-tight">dAIno</p>
            <p className="text-[13px] text-green-ink">Online</p>
          </div>
        </div>
        <button
          type="button"
          onClick={() => {
            reset();
            inputRef.current?.focus();
          }}
          className="h-9 rounded-full bg-bg px-4 text-[14px] font-medium hover:bg-line"
        >
          New chat
        </button>
      </header>

      <div ref={listRef} className="flex flex-1 flex-col gap-4 overflow-y-auto bg-[#fbfaf7] px-5 py-6" aria-live="polite" aria-relevant="additions">
        <p className="text-center font-mono text-[11.5px] tracking-[0.08em] text-muted">TODAY</p>
        {messages.map((m, i) =>
          m.role === "user" ? (
            <p key={i} className="max-w-[80%] self-end whitespace-pre-line rounded-[14px] bg-ink px-4 py-3 text-[16px] text-white">
              {m.content}
            </p>
          ) : (
            <p key={i} className="max-w-[80%] self-start whitespace-pre-line rounded-[14px] border border-line bg-white px-4 py-3 text-[16px] leading-[1.45]">
              {m.content}
            </p>
          ),
        )}
        {pending && (
          <p className="self-start rounded-[14px] border border-line bg-white px-4 py-3 text-[16px] text-muted" aria-label="dAIno is typing">
            <span className="inline-flex gap-1">
              <span className="size-1.5 animate-bounce rounded-full bg-muted [animation-delay:-0.2s]" />
              <span className="size-1.5 animate-bounce rounded-full bg-muted [animation-delay:-0.1s]" />
              <span className="size-1.5 animate-bounce rounded-full bg-muted" />
            </span>
          </p>
        )}
        {error && (
          <p role="alert" className="self-start text-[14px] text-[#b42318]">
            {error}
          </p>
        )}
      </div>

      <div className="border-t border-line px-5 pb-5 pt-4">
        <div className="flex flex-wrap gap-2">
          {chips.map((c) => (
            <button key={c} type="button" disabled={pending} onClick={() => ask(c)} className="rounded-full border border-line bg-white px-3.5 py-2 text-[14px] hover:border-ink disabled:opacity-60">
              {c}
            </button>
          ))}
        </div>
        <form
          className="mt-3 flex h-14 items-center rounded-full bg-bg pl-5 pr-2"
          onSubmit={(e) => {
            e.preventDefault();
            send(text);
            setText("");
          }}
        >
          <label htmlFor="chat-input" className="sr-only">
            Message dAIno
          </label>
          <input
            id="chat-input"
            ref={inputRef}
            value={text}
            onChange={(e) => setText(e.target.value)}
            maxLength={MAX_INPUT}
            autoComplete="off"
            placeholder="Ask about stock, prices, repairs..."
            className="h-full flex-1 bg-transparent text-[16px] placeholder:text-subtle focus:outline-none"
          />
          <button type="submit" aria-label="Send" disabled={pending || !text.trim()} className="grid size-10 place-items-center rounded-full bg-green text-white hover:bg-green-hover disabled:opacity-60">
            <SendIcon />
          </button>
        </form>
      </div>
    </section>
  );
}
