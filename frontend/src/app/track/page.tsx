import type { Metadata } from "next";
import { Suspense } from "react";
import { TrackForm } from "./TrackForm";

export const metadata: Metadata = { title: "Track an order" };

export default function TrackPage() {
  return (
    <section className="container-page mb-24 pt-14 lg:mb-[100px] lg:pt-16">
      <div className="mx-auto max-w-[560px] text-center">
        <p className="kicker text-muted">Track an order</p>
        <h1 className="display mt-5 text-[44px] sm:text-[56px]">Where&apos;s my order?</h1>
      </div>
      <div className="mt-10">
        <Suspense fallback={<div className="mx-auto h-[300px] max-w-[560px] animate-pulse rounded-[22px] bg-white/60" />}>
          <TrackForm />
        </Suspense>
      </div>
    </section>
  );
}
