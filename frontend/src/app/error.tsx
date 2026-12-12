"use client";

export default function ErrorPage({ reset }: { error: Error & { digest?: string }; reset: () => void }) {
  return (
    <section className="container-page grid place-items-center py-28 text-center">
      <p className="kicker text-muted">Something broke</p>
      <h1 className="display mt-5 text-[44px] sm:text-[56px]">We&apos;ll fix this one too.</h1>
      <p className="mt-5 max-w-md text-[17px] text-muted">Something went wrong loading this page. Please try again.</p>
      <button type="button" onClick={reset} className="btn btn-dark mt-8 h-12">
        Try again
      </button>
    </section>
  );
}
