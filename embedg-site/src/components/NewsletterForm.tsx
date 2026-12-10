import React, { useId, useState } from "react";
import clsx from "clsx";
import Link from "@docusaurus/Link";
import useDocusaurusContext from "@docusaurus/useDocusaurusContext";

type Status = "idle" | "submitting" | "success" | "invalid" | "error";

const statusText: Partial<Record<Status, string>> = {
  success: "Almost done. Check your inbox and click the link to confirm.",
  invalid: "That doesn't look like an email address. Check it and try again.",
  error: "Couldn't sign you up right now. Try again in a minute.",
};

// The consent text says who sends the emails and what they're about. Keep it next to every form.
// Renders nothing when the build has no NEWSLETTER_URL, see docusaurus.config.ts.
export default function NewsletterForm({
  lead,
  compact = false,
  className,
}: {
  lead?: string;
  compact?: boolean;
  className?: string;
}): JSX.Element | null {
  const id = useId();
  const [status, setStatus] = useState<Status>("idle");
  const endpoint = useDocusaurusContext().siteConfig.customFields
    ?.newsletterUrl as string;

  async function submit(e: React.FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const form = e.currentTarget;
    const data = new FormData(form);
    setStatus("submitting");
    try {
      const res = await fetch(endpoint, {
        method: "POST",
        headers: { "content-type": "application/json" },
        body: JSON.stringify({
          email: String(data.get("email") ?? "").trim(),
          website: String(data.get("website") ?? ""),
        }),
      });
      if (res.ok) {
        setStatus("success");
        form.reset();
      } else {
        setStatus(res.status === 400 ? "invalid" : "error");
      }
    } catch {
      setStatus("error");
    }
  }

  if (!endpoint) return null;

  return (
    <div
      className={clsx(
        compact &&
          "grid gap-4 lg:grid-cols-[minmax(0,1fr)_minmax(0,28rem)] lg:items-start lg:gap-12",
        className,
      )}
    >
      <div className={compact ? undefined : "mb-4"}>
        {lead && (
          <p className="mb-1.5 mt-0 font-display text-base font-bold tracking-tight text-mist-100">
            {lead}
          </p>
        )}
        <p
          className={clsx(
            "m-0 max-w-xl leading-relaxed",
            compact ? "text-sm text-mist-400" : "text-base text-mist-400",
          )}
        >
          Get updates from Merlin, the developer of Embed Generator, about Embed
          Generator and other new projects. You'll only get an email when
          there's something worth sending.
        </p>
      </div>
      <div className="max-w-md">
        <form onSubmit={submit} className="relative flex gap-2">
          <label htmlFor={`${id}-email`} className="sr-only">
            Email address
          </label>
          <input
            id={`${id}-email`}
            name="email"
            type="email"
            required
            autoComplete="email"
            placeholder="you@example.com"
            className={clsx(
              "box-border min-w-0 flex-1 rounded-lg border border-solid border-white/10 bg-white/[0.03] px-3.5 font-sans text-sm text-mist-100 outline-none placeholder:text-mist-500 focus:border-azure-400",
              compact ? "h-10" : "h-11",
            )}
          />
          {/* Left empty by people. Bots that fill every field get dropped by the server. */}
          <input
            name="website"
            type="text"
            tabIndex={-1}
            autoComplete="off"
            aria-hidden="true"
            className="absolute -left-[9999px] h-px w-px opacity-0"
          />
          <button
            type="submit"
            disabled={status === "submitting"}
            className={clsx(
              "inline-flex shrink-0 cursor-pointer items-center justify-center rounded-lg border-0 bg-azure-500 px-4 font-display text-sm font-bold tracking-tight text-white shadow-[inset_0_1px_0_rgba(255,255,255,0.22)] transition-colors duration-200 hover:bg-azure-400 disabled:cursor-not-allowed disabled:opacity-60",
              compact ? "h-10" : "h-11",
            )}
          >
            Subscribe
          </button>
        </form>
        <p
          role="status"
          className={clsx(
            "mb-0 mt-2 min-h-[1.25rem] text-sm",
            status === "success" ? "text-azure-300" : "text-amber-300",
          )}
        >
          {statusText[status] ?? ""}
        </p>
        <p className="m-0 text-xs text-mist-500">
          You can unsubscribe at any time. See the{" "}
          <Link to="/privacy" className="text-mist-400 underline">
            privacy policy
          </Link>
          .
        </p>
      </div>
    </div>
  );
}
