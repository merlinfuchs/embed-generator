import { ChevronLeftIcon } from "@heroicons/react/24/outline";
import type { ReactNode } from "react";
import { Link } from "react-router-dom";

interface Props {
  title: ReactNode;
  /** Shown before the title. */
  icon?: ReactNode;
  /** Shown after the title, like how much of the plan's limit is used. */
  count?: ReactNode;
  /** A link to the page above this one. */
  back?: { to: string; label: string };
  /** The description under the title. */
  children?: ReactNode;
}

export default function PageHeader({
  title,
  icon,
  count,
  back,
  children,
}: Props) {
  return (
    <header className="mb-8">
      {back && (
        <Link
          to={back.to}
          className="inline-flex items-center gap-1 mb-3 text-sm text-mist-400 hover:text-mist-100 transition-colors"
        >
          <ChevronLeftIcon className="h-4 w-4" />
          {back.label}
        </Link>
      )}
      <div className="flex items-center gap-2.5 mb-1.5">
        {icon}
        <h1 className="text-xl font-semibold tracking-tight text-mist-100">
          {title}
        </h1>
        {count !== undefined && (
          <span className="flex-none rounded-full bg-white/5 px-2 py-0.5 text-xs font-medium tabular-nums text-mist-400">
            {count}
          </span>
        )}
      </div>
      {children && (
        <div className="max-w-3xl text-sm text-mist-400">{children}</div>
      )}
    </header>
  );
}
