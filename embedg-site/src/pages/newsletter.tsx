import React from "react";
import { LandingPage } from "../components/landing";
import NewsletterForm from "../components/NewsletterForm";

const TITLE = "Newsletter | Embed Generator";
const DESCRIPTION =
  "Get emails from Merlin, the developer of Embed Generator, about Embed Generator and the new things he builds. You can unsubscribe at any time.";

export default function Newsletter(): JSX.Element {
  return (
    <LandingPage title={TITLE} description={DESCRIPTION} footerSignup={false}>
      <section className="relative overflow-hidden">
        <div
          aria-hidden
          className="absolute left-1/2 top-0 h-[520px] w-[1100px] -translate-x-1/2 -translate-y-1/2 rounded-full bg-azure-600/20 blur-[140px]"
        />
        <div className="relative mx-auto max-w-7xl px-5 pb-20 pt-16 md:px-8 lg:pb-24 lg:pt-20">
          <h1 className="mb-6 max-w-3xl text-4xl font-bold leading-[1.1] tracking-tight text-mist-100 sm:text-5xl lg:text-6xl">
            Embed Generator updates{" "}
            <span className="text-azure-400">by email</span>
          </h1>
          <NewsletterForm />
        </div>
      </section>
    </LandingPage>
  );
}
