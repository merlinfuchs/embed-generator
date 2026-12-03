import React from "react";
import clsx from "clsx";
import { ArrowRightIcon } from "@heroicons/react/20/solid";

const variants = {
  primary:
    "bg-azure-500 text-white shadow-[inset_0_1px_0_rgba(255,255,255,0.22)] hover:bg-azure-400 hover:text-white",
  secondary:
    "border border-solid border-white/10 bg-white/[0.03] text-mist-100 hover:border-white/20 hover:bg-white/[0.07] hover:text-white",
};

const sizes = {
  sm: "h-9 gap-1.5 rounded-lg px-3.5 text-sm",
  lg: "h-12 gap-2 rounded-xl px-6 text-base",
};

export default function CtaButton({
  href,
  variant = "primary",
  size = "lg",
  arrow = variant === "primary",
  className,
  children,
}: {
  href: string;
  variant?: keyof typeof variants;
  size?: keyof typeof sizes;
  arrow?: boolean;
  className?: string;
  children: React.ReactNode;
}): JSX.Element {
  return (
    <a
      href={href}
      className={clsx(
        "group inline-flex shrink-0 items-center justify-center whitespace-nowrap font-display font-bold tracking-tight transition-all duration-200 hover:no-underline",
        variants[variant],
        sizes[size],
        className,
      )}
    >
      {children}
      {arrow && (
        <ArrowRightIcon
          aria-hidden="true"
          className={clsx(
            "-mr-0.5 transition-transform duration-200 group-hover:translate-x-0.5",
            size === "sm" ? "h-4 w-4" : "h-5 w-5",
          )}
        />
      )}
    </a>
  );
}
