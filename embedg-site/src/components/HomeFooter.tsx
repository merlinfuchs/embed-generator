import React from "react";

const columns = [
  {
    title: "Get in touch",
    links: [
      { label: "GitHub", href: "/source", external: true },
      { label: "Discord", href: "/discord", external: true },
      { label: "Email", href: "mailto:contact@message.style" },
    ],
  },
  {
    title: "Product",
    links: [
      { label: "Open App", href: "/app/editor" },
      { label: "Pricing", href: "/pricing" },
      { label: "Documentation", href: "/docs" },
      { label: "Blog", href: "/blog" },
      { label: "Changelog", href: "/changelog" },
      { label: "Discord Webhook Sender", href: "/features/discord-webhooks" },
      { label: "Colored Text Generator", href: "/app/tools/colored-text" },
      { label: "Timestamp Generator", href: "/app/tools/timestamps" },
      { label: "Embed Links", href: "/app/tools/embed-links" },
      { label: "Snowflake Decoder", href: "/app/tools/snowflake" },
      { label: "Webhook Info", href: "/app/tools/webhook-info" },
      { label: "Status", href: "https://status.message.style", external: true },
    ],
  },
  {
    title: "Features",
    links: [
      { label: "Buttons & Select Menus", href: "/features/interactive-components" },
      { label: "Forms", href: "/features/forms" },
      { label: "Custom Name & Avatar", href: "/docs/features/custom-branding" },
      { label: "Saved Messages", href: "/docs/features/save-messages" },
      { label: "Variables", href: "/docs/guides/variables" },
      { label: "Components V2", href: "/features/components-v2" },
      { label: "Scheduled Messages", href: "/features/scheduled-messages" },
      { label: "Custom Commands", href: "/docs/features/custom-commands" },
      { label: "Custom Bot", href: "/docs/features/white-label" },
      { label: "AI Assistant", href: "/docs/features/ai-assistant" },
      { label: "All Features", href: "/features" },
    ],
  },
  {
    title: "Legal",
    links: [
      { label: "Terms of Service", href: "/terms" },
      { label: "Privacy Policy", href: "/privacy" },
      { label: "Refund Policy", href: "/refund" },
      { label: "Cookies", href: "/cookies" },
      { label: "Imprint", href: "/imprint" },
    ],
  },
];

export default function HomeFooter(): JSX.Element {
  return (
    <footer className="border-0 border-t border-solid border-white/5 bg-ink-950">
      <div className="mx-auto max-w-6xl px-5 py-14 md:px-8">
        <a
          href="/"
          className="mb-10 inline-flex items-center gap-3 text-mist-100 hover:text-mist-100"
        >
          <img src="/img/logo.svg" alt="" className="h-10 w-10 rounded-lg" />
          <span className="text-2xl font-semibold">Embed Generator</span>
        </a>
        <div className="grid grid-cols-2 gap-10 md:grid-cols-4">
          {columns.map((c) => (
            <div key={c.title}>
              <div className="mb-4 text-lg font-semibold text-mist-100">
                {c.title}
              </div>
              <div className="flex flex-col gap-3">
                {c.links.map((l) => (
                  <a
                    key={l.href}
                    href={l.href}
                    target={l.external ? "_blank" : undefined}
                    rel={l.external ? "noreferrer" : undefined}
                    className="text-base text-mist-400 hover:text-mist-100"
                  >
                    {l.label}
                  </a>
                ))}
              </div>
            </div>
          ))}
        </div>
        <div className="mt-14 text-center text-base text-mist-100">
          <p className="m-0">
            {`Copyright © ${new Date().getFullYear()} made by `}
            <a
              href="https://merlinfuchs.com"
              target="_blank"
              rel="noreferrer"
              className="text-azure-400 hover:text-azure-300"
            >
              Merlin Fuchs
            </a>
            {" and "}
            <a
              href="https://github.com/merlinfuchs/embed-generator/graphs/contributors"
              target="_blank"
              rel="noreferrer"
              className="text-azure-400 hover:text-azure-300"
            >
              contributors
            </a>
          </p>
          <p className="mb-0 mt-2 text-sm text-mist-500">
            Not affiliated with or endorsed by Discord Inc.
          </p>
        </div>
      </div>
    </footer>
  );
}
