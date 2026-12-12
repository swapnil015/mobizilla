"use client";

import Image from "next/image";
import { useEffect, useRef, useState } from "react";
import { SendIcon } from "@/components/icons";
import { MAX_INPUT, useChat, type ChatMessage } from "@/components/chat/useChat";

const DEMO: ChatMessage[] = [
  { role: "user", content: "Any iPhone 13 under Rs 60k?" },
  {
    role: "assistant",
    content: "Yes: 3 in stock. Grade A from Rs 57,500, Grade B from Rs 52,000. Want me to hold one for 24 hours?",
  },
];

export function AskDaino() {
  const { messages, pending, error, send } = useChat(DEMO);
  const [text, setText] = useState("");
  const listRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    const el = listRef.current;
    if (el && messages.length > DEMO.length) el.scrollTop = el.scrollHeight;
  }, [messages.length, pending]);

  return (
    <section aria-labelledby="ask-title" className="flex flex-col rounded-[22px] bg-mint p-6 sm:p-8">
      <div className="flex items-center gap-4">
        <Image src="/images/mascot/ask.png" alt="" width={55} height={129} className="h-[129px] w-[55px] rounded-[10px]" />
        <div>
          <h2 id="ask-title" className="heading text-[30px]">
            Ask dAIno
          </h2>
          <p className="mt-1 text-[15px] text-muted">Our assistant knows live stock, prices and repair times.</p>
        </div>
      </div>

      <div ref={listRef} className="mt-5 flex max-h-[300px] flex-1 flex-col gap-3 overflow-y-auto pr-1" aria-live="polite">
        {messages.map((m, i) => (
          <Bubble key={i} m={m} />
        ))}
        {pending && <Bubble m={{ role: "assistant", content: "…" }} />}
        {error && (
          <p role="alert" className="text-[14px] text-[#b42318]">
            {error}
          </p>
        )}
      </div>

      <form
        className="mt-4 flex h-14 items-center rounded-full bg-white pl-5 pr-2"
        onSubmit={(e) => {
          e.preventDefault();
          send(text);
          setText("");
        }}
      >
        <label htmlFor="ask-input" className="sr-only">
          Ask dAIno
        </label>
        <input
          id="ask-input"
          value={text}
          onChange={(e) => setText(e.target.value)}
          maxLength={MAX_INPUT}
          placeholder="Ask about stock, prices, repairs..."
          autoComplete="off"
          className="h-full flex-1 bg-transparent text-[15px] placeholder:text-subtle focus:outline-none"
        />
        <button type="submit" disabled={pending || !text.trim()} aria-label="Send" className="grid size-10 place-items-center rounded-full bg-green text-white hover:bg-green-hover disabled:opacity-60">
          <SendIcon />
        </button>
      </form>
    </section>
  );
}

function Bubble({ m }: { m: ChatMessage }) {
  return m.role === "user" ? (
    <p className="max-w-[85%] self-end whitespace-pre-line rounded-[12px] bg-ink px-4 py-3 text-[15px] text-white">{m.content}</p>
  ) : (
    <p className="max-w-[78%] self-start whitespace-pre-line rounded-[12px] bg-white px-4 py-3 text-[15px] leading-[1.45]">{m.content}</p>
  );
}
