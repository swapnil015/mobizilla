import type { Metadata } from "next";
import Image from "next/image";
import { ChatPanel } from "@/components/chat/ChatPanel";

export const metadata: Metadata = {
  title: "dAIno, the Mobizilla assistant",
  description: "Check live stock, get a trade-in quote, price a repair or find an order, any time of day.",
};

export default function DainoPage() {
  return (
    <section className="container-page mb-24 grid gap-12 pt-14 lg:mb-[100px] lg:grid-cols-[minmax(0,1fr)_660px] lg:gap-16 lg:pt-16">
      <div>
        <p className="inline-flex items-center gap-2 rounded-full bg-mint px-3.5 py-1.5 font-mono text-[12.5px] tracking-[0.08em] text-green-ink">
          <span className="size-1.5 rounded-full bg-green" aria-hidden />
          ONLINE · REPLIES IN SECONDS
        </p>
        <h1 className="display mt-7 text-[56px] sm:text-[76px]">
          Hi, I&apos;m <span className="text-green-ink">dAIno.</span>
        </h1>
        <p className="mt-7 max-w-[470px] text-[19px] leading-[1.5] text-muted">
          Mobizilla&apos;s assistant. I can check live stock, quote a trade-in, price a repair or find an order, any time of
          day.
        </p>
        <Image
          src="/images/mascot/hero.png"
          alt="dAIno waving from a phone screen while a customer makes a call"
          width={465}
          height={400}
          priority
          className="mt-6 h-auto w-full max-w-[465px]"
        />
        <ul className="mt-4 space-y-2 text-[16px] text-[#3c433f]">
          <li>✓ Knows today&apos;s prices and stock</li>
          <li>✓ Hands you to a human on request</li>
          <li>✓ Speaks English and Nepali</li>
        </ul>
      </div>
      <ChatPanel />
    </section>
  );
}
