import React, { useEffect, useRef, useState } from "react";
import clsx from "clsx";
import {
  ArrowUpRightIcon,
  Bars3Icon,
  XMarkIcon,
} from "@heroicons/react/24/outline";
import CtaButton from "./CtaButton";

const links = [
  { label: "Features", href: "/features" },
  { label: "Docs", href: "/docs" },
  { label: "Pricing", href: "/pricing" },
  { label: "Blog", href: "/blog" },
  { label: "Discord", href: "/discord", external: true },
  { label: "GitHub", href: "/source", external: true },
];

type HomeHeaderProps = {
  /**
   * Lets a parent own the mobile menu (used by the docs/blog navbar to open
   * the Docusaurus sidebar). Without it the header renders its own link menu.
   */
  mobileMenu?: { open: boolean; onToggle: () => void };
  /**
   * Adds Docusaurus's `navbar` class. Docusaurus looks the navbar up by that
   * class (e.g. the docs table of contents measures its height).
   */
  asNavbar?: boolean;
};

export default function HomeHeader({
  mobileMenu,
  asNavbar,
}: HomeHeaderProps): JSX.Element {
  const [ownOpen, setOwnOpen] = useState(false);
  const open = mobileMenu ? mobileMenu.open : ownOpen;
  const headerRef = useRef<HTMLElement>(null);

  // Close the mobile menu on Escape or when clicking outside the header.
  useEffect(() => {
    if (!ownOpen) return;

    const onKey = (e: KeyboardEvent) => {
      if (e.key === "Escape") setOwnOpen(false);
    };
    const onPointer = (e: PointerEvent) => {
      if (!headerRef.current?.contains(e.target as Node)) setOwnOpen(false);
    };

    document.addEventListener("keydown", onKey);
    document.addEventListener("pointerdown", onPointer);
    return () => {
      document.removeEventListener("keydown", onKey);
      document.removeEventListener("pointerdown", onPointer);
    };
  }, [ownOpen]);

  return (
    <header
      ref={headerRef}
      className={clsx(
        asNavbar && "navbar home-header",
        "sticky top-0 z-[200] border-0 border-b border-solid border-white/5 bg-ink-900/80 backdrop-blur-md",
      )}
    >
      <div className="mx-auto flex h-14 max-w-7xl items-center gap-2 px-5 md:px-8">
        <a
          href="/"
          className="mr-2 flex shrink-0 items-center gap-2.5 text-mist-100 hover:no-underline"
        >
          <img src="/img/logo-tile.svg" alt="" className="h-8 w-8 rounded-lg" />
          <span className="hidden font-display text-base font-bold tracking-tight min-[360px]:block">
            Embed Generator
          </span>
        </a>

        <nav aria-label="Main" className="hidden items-center gap-1 md:flex">
          {links.map((l) => (
            <a
              key={l.href}
              href={l.href}
              {...(l.external && { target: "_blank", rel: "noopener" })}
              className="flex items-center gap-1 whitespace-nowrap rounded-md px-3 py-1.5 text-sm font-medium text-mist-400 transition-colors hover:bg-white/5 hover:text-mist-100 hover:no-underline"
            >
              {l.label}
              {l.external && (
                <>
                  <ArrowUpRightIcon
                    aria-hidden="true"
                    className="h-3.5 w-3.5 text-mist-500"
                  />
                  <span className="sr-only">(opens in a new tab)</span>
                </>
              )}
            </a>
          ))}
        </nav>

        <div className="ml-auto flex items-center gap-2">
          <CtaButton href="/app/editor" size="sm">
            Open App
          </CtaButton>

          <button
            type="button"
            aria-label={open ? "Close menu" : "Open menu"}
            aria-expanded={open}
            aria-controls={mobileMenu ? undefined : "home-mobile-menu"}
            onClick={mobileMenu?.onToggle ?? (() => setOwnOpen((o) => !o))}
            className="flex h-9 w-9 shrink-0 cursor-pointer items-center justify-center rounded-lg border-0 bg-transparent text-mist-400 transition-colors hover:bg-white/5 hover:text-mist-100 md:hidden"
          >
            {open ? (
              <XMarkIcon className="h-5 w-5" />
            ) : (
              <Bars3Icon className="h-5 w-5" />
            )}
          </button>
        </div>
      </div>

      {ownOpen && (
        <nav
          id="home-mobile-menu"
          aria-label="Menu"
          className="border-0 border-t border-solid border-white/5 px-3 py-2 md:hidden"
        >
          {links.map((l) => (
            <a
              key={l.href}
              href={l.href}
              {...(l.external && { target: "_blank", rel: "noopener" })}
              onClick={() => setOwnOpen(false)}
              className="flex items-center justify-between rounded-lg px-3 py-3 text-sm font-medium text-mist-300 transition-colors hover:bg-white/5 hover:text-mist-100 hover:no-underline"
            >
              {l.label}
              {l.external && (
                <>
                  <ArrowUpRightIcon
                    aria-hidden="true"
                    className="h-4 w-4 text-mist-500"
                  />
                  <span className="sr-only">(opens in a new tab)</span>
                </>
              )}
            </a>
          ))}
        </nav>
      )}
    </header>
  );
}
