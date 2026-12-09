import React from "react";
import { CheckIcon } from "@heroicons/react/24/solid";

const perks = [
  "Up to 100 saved messages",
  "10 actions per button instead of 3",
  "Your own name and avatar on the bot in your server",
  "Custom slash commands on your own bot",
  "More recurring scheduled messages",
  "More AI assistant prompts",
];

export default function HomePremium(): JSX.Element {
  return (
    <section className="mx-auto max-w-7xl px-5 py-16 md:px-8 lg:py-24">
      <div className="relative grid gap-10 overflow-hidden rounded-3xl border border-l-4 border-solid border-amber-400/20 border-l-amber-400/60 bg-ink-800 px-6 py-12 md:px-12 lg:grid-cols-2 lg:items-center lg:gap-y-10 lg:px-16 lg:py-14">
        <div className="relative">
          <h2 className="mb-4 text-3xl font-bold tracking-tight text-mist-100 sm:text-4xl">
            Want more? Get <span className="text-amber-300">Premium</span>.
          </h2>
          <p className="mb-8 max-w-md text-lg text-mist-400">
            Unlocks the good stuff for one server.
          </p>
          <div className="mb-8 flex items-baseline gap-2">
            <span className="text-5xl font-bold tracking-tight text-mist-100">$4.99</span>
            <span className="text-mist-400">/ month, cancel anytime</span>
          </div>
          <div className="flex flex-wrap items-center gap-3">
            <a
              href="/app/premium"
              className="inline-flex rounded-lg bg-amber-400 px-5 py-3 text-base font-semibold text-ink-900 transition-colors hover:bg-amber-300 hover:text-ink-900 hover:no-underline"
            >
              Get Premium
            </a>
            <a
              href="/pricing"
              className="inline-flex rounded-lg border border-solid border-white/10 px-5 py-3 text-base font-semibold text-mist-100 transition-colors hover:border-white/20 hover:bg-white/5 hover:text-white hover:no-underline"
            >
              Compare plans
            </a>
          </div>
        </div>
        <ul className="relative m-0 grid list-none gap-3 p-0 sm:grid-cols-2 lg:grid-cols-1">
          {perks.map((p) => (
            <li key={p} className="flex items-center gap-3 text-mist-300">
              <span className="flex h-6 w-6 flex-none items-center justify-center rounded-full bg-amber-400/15 text-amber-300">
                <CheckIcon className="h-3.5 w-3.5" />
              </span>
              {p}
            </li>
          ))}
        </ul>
          <div className="relative flex items-center gap-3 text-sm text-mist-500 lg:col-span-2">
            <img
              src="/img/merlin.webp"
              alt=""
              className="h-8 w-8 flex-none rounded-full"
            />
            <span className="whitespace-normal">
              Premium is what pays for hosting and keeps this free for everyone
              else. Thanks!
              <span className="ml-2 text-mist-400">Merlin</span>
            </span>
          </div>
      </div>
    </section>
  );
}
