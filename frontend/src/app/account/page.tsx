import type { Metadata } from "next";
import { AccountView } from "./AccountView";

export const metadata: Metadata = { title: "My account", robots: { index: false } };

export default function AccountPage() {
  return (
    <section className="container-page mb-24 pt-14 lg:mb-[100px] lg:pt-16">
      <p className="kicker text-muted">Account</p>
      <h1 className="display mt-5 text-[44px] sm:text-[56px]">Your Mobizilla.</h1>
      <div className="mt-10">
        <AccountView />
      </div>
    </section>
  );
}
