import type { Metadata } from "next";
import { AuthForms } from "./AuthForms";

export const metadata: Metadata = { title: "Sign in", robots: { index: false } };

export default function SignInPage() {
  return (
    <section className="container-page mb-24 pt-14 lg:mb-[100px] lg:pt-16">
      <div className="mx-auto max-w-[480px] text-center">
        <p className="kicker text-muted">Your account</p>
        <h1 className="display mt-5 text-[44px] sm:text-[56px]">Welcome back.</h1>
        <p className="mt-4 text-[17px] text-muted">Track orders, repairs and trade-ins in one place.</p>
      </div>
      <div className="mt-10">
        <AuthForms />
      </div>
    </section>
  );
}
