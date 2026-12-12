import Link from "next/link";

export default function NotFound() {
  return (
    <section className="container-page grid place-items-center py-28 text-center">
      <p className="kicker text-muted">404</p>
      <h1 className="display mt-5 text-[48px] sm:text-[64px]">This page went for repair.</h1>
      <p className="mt-5 max-w-md text-[17px] text-muted">The link may be old, or the device may have sold. Try the shop or ask dAIno.</p>
      <div className="mt-8 flex gap-3">
        <Link href="/shop" className="btn btn-dark h-12">
          Go to shop
        </Link>
        <Link href="/daino" className="btn btn-outline h-12">
          Ask dAIno
        </Link>
      </div>
    </section>
  );
}
