import { useShallow } from "zustand/react/shallow";
import {
  PencilSquareIcon,
  RectangleStackIcon,
  StarIcon,
  Cog6ToothIcon,
  ArrowLeftOnRectangleIcon,
  ChevronDoubleRightIcon,
  ChevronUpDownIcon,
  ChevronDoubleLeftIcon,
  PlusCircleIcon,
  CommandLineIcon,
  ClipboardDocumentListIcon,
  CalendarDaysIcon,
  WrenchScrewdriverIcon,
  QuestionMarkCircleIcon,
  BookOpenIcon,
  EllipsisHorizontalIcon,
  AdjustmentsHorizontalIcon,
} from "@heroicons/react/24/outline";
import clsx from "clsx";
import logo from "../assets/logo.svg";
import { type ComponentType, useEffect, useMemo, useState } from "react";
import { Link, NavLink, useLocation, useMatch } from "react-router-dom";
import Picker, { PickerItem, PickerOption, pickerTriggerProps } from "./Picker";
import { useGuildsQuery, useUserQuery } from "../api/queries";
import type { UserWire } from "../api/wire";
import { guildIconUrl, userAvatarUrl } from "../discord/cdn";
import { useSendSettingsStore } from "../state/sendSettings";
import { useDefaultGuild } from "../util/guilds";
import { usePremiumGuildFeatures } from "../util/premium";
import LoginLink from "./LoginLink";
import MascotLoader from "./MascotLoader";
import LogoutLink from "./LogoutLink";
import Tooltip from "./Tooltip";
import DiscordIcon from "./DiscordIcon";
import PinIcon from "./PinIcon";
import { useSettingsStore } from "../state/settings";

// The sidebar starts expanded from this width, except in the editor, which
// needs the room for the preview.
const expandedQuery = "(min-width: 1280px)";

type Icon = ComponentType<{ className?: string }>;

function useWideScreen() {
  const [wide, setWide] = useState(() => matchMedia(expandedQuery).matches);

  useEffect(() => {
    const query = matchMedia(expandedQuery);
    const onChange = () => setWide(query.matches);
    query.addEventListener("change", onChange);
    return () => query.removeEventListener("change", onChange);
  }, []);

  return wide;
}

export default function SideNav() {
  const alwaysCollapseSidebar = useSettingsStore(
    (s) => s.alwaysCollapseSidebar,
  );
  const wide = useWideScreen();
  const onEditor = !!useMatch("/editor/*");

  // Toggling it in the editor doesn't change it on the other pages, and the
  // other way around.
  const [toggled, setToggled] = useState<{
    editor?: boolean;
    pages?: boolean;
  }>({});
  useEffect(() => setToggled({}), [alwaysCollapseSidebar]);

  const page = onEditor ? "editor" : "pages";
  const collapsed =
    toggled[page] ?? (onEditor || alwaysCollapseSidebar || !wide);

  const { data: user } = useUserQuery();
  const loggedIn = !!user?.success;

  return (
    <nav
      aria-label="Main"
      className={clsx(
        "hidden lg:flex flex-col relative h-dvh bg-ink-900 border-r border-white/5 flex-none transition-[width] z-30",
        collapsed ? "w-16" : "w-60",
      )}
    >
      <div className="flex-none">
        <div
          className={clsx(
            "flex items-center border-b border-white/5",
            collapsed ? "flex-col gap-3 py-3" : "h-14 justify-between px-4",
          )}
        >
          <a href="/" className="flex items-center gap-2.5 min-w-0">
            <img
              src={logo}
              alt=""
              className={clsx(
                "rounded-lg flex-none",
                collapsed ? "h-10 w-10" : "h-8 w-8",
              )}
            />
            {!collapsed && (
              <span className="font-display font-bold tracking-tight text-mist-100 truncate">
                Embed Generator
              </span>
            )}
          </a>
          <button
            type="button"
            className="flex-none rounded-md p-1 text-mist-500 hover:bg-white/5 hover:text-mist-100 transition-colors"
            onClick={() => setToggled((t) => ({ ...t, [page]: !collapsed }))}
            aria-label={collapsed ? "Expand sidebar" : "Collapse sidebar"}
          >
            {collapsed ? (
              <ChevronDoubleRightIcon className="h-5 w-5" />
            ) : (
              <ChevronDoubleLeftIcon className="h-5 w-5" />
            )}
          </button>
        </div>
        <div className={clsx("pt-4 pb-3", collapsed ? "px-2" : "px-3")}>
          {loggedIn ? (
            <NavigationGuildSelect collapsed={collapsed} />
          ) : (
            <LoginCard collapsed={collapsed} />
          )}
        </div>
      </div>

      <div
        className={clsx(
          "flex-1 min-h-0 overflow-y-auto overflow-x-hidden overscroll-contain thin-scrollbar pb-3",
          collapsed ? "px-2" : "px-3",
        )}
      >
        <div className="space-y-0.5">
          <NavigationItem
            href="/editor"
            label="Message Editor"
            icon={PencilSquareIcon}
            collapsed={collapsed}
          />
          <NavigationItem
            href="/messages"
            label="Saved Messages"
            icon={RectangleStackIcon}
            collapsed={collapsed}
          />
          <NavigationItem
            href="/tools"
            label="Utility Tools"
            icon={WrenchScrewdriverIcon}
            collapsed={collapsed}
          />
        </div>

        {collapsed ? (
          <div className="h-px w-6 mx-auto bg-white/10 my-3" />
        ) : (
          <div className="px-2.5 mt-6 mb-2 text-xs font-semibold uppercase tracking-wider text-mist-500">
            Server
          </div>
        )}

        <div className="space-y-0.5">
          <NavigationItem
            href="/scheduled"
            label="Scheduled Messages"
            icon={CalendarDaysIcon}
            collapsed={collapsed}
          />
          <NavigationItem
            href="/sticky"
            label="Sticky Messages"
            icon={PinIcon}
            collapsed={collapsed}
          />
          <NavigationItem
            href="/forms"
            label="Forms"
            icon={ClipboardDocumentListIcon}
            collapsed={collapsed}
          />
          <NavigationItem
            href="/commands"
            label="Commands"
            icon={CommandLineIcon}
            collapsed={collapsed}
          />
          <NavigationItem
            href="/settings"
            label="Server Settings"
            icon={Cog6ToothIcon}
            collapsed={collapsed}
          />
        </div>
      </div>

      <div
        className={clsx(
          "flex-none border-t border-white/5 pt-3 pb-2",
          collapsed ? "px-2" : "px-3",
        )}
      >
        <PlanCard collapsed={collapsed} />
        <div
          className={clsx(
            "mt-2",
            collapsed ? "space-y-0.5" : "grid grid-cols-2 gap-0.5",
          )}
        >
          <NavigationItem
            href="/docs"
            label="Docs"
            icon={BookOpenIcon}
            collapsed={collapsed}
            external
            compact
          />
          <NavigationItem
            href="/discord"
            label="Support"
            icon={QuestionMarkCircleIcon}
            collapsed={collapsed}
            external
            compact
          />
        </div>
        {loggedIn && (
          <div className="mt-2 pt-2 border-t border-white/5">
            <UserMenu user={user.data} collapsed={collapsed} />
          </div>
        )}
      </div>
    </nav>
  );
}

function itemClasses(active: boolean, collapsed: boolean, compact?: boolean) {
  return clsx(
    "flex items-center rounded-lg transition-colors",
    compact ? "gap-2 h-9 text-sm" : "gap-3 h-10 text-[15px]",
    collapsed ? "w-10 mx-auto justify-center" : "px-2.5",
    active
      ? "bg-azure-500/15 text-mist-100"
      : "text-mist-400 hover:bg-white/5 hover:text-mist-100",
  );
}

function NavigationItem({
  href,
  label,
  icon: Icon,
  collapsed,
  external,
  compact,
  iconClassName,
}: {
  href: string;
  label: string;
  icon: Icon;
  /** Replaces the icon's color when the item isn't active. */
  iconClassName?: string;
  collapsed: boolean;
  external?: boolean;
  /** Smaller, for the links side by side at the bottom. */
  compact?: boolean;
}) {
  const content = (active: boolean) => (
    <>
      <Icon
        className={clsx(
          "h-5 w-5 flex-none",
          active ? "text-azure-400" : iconClassName,
        )}
      />
      {!collapsed && <span className="truncate">{label}</span>}
    </>
  );

  const link = external ? (
    <a
      href={href}
      target="_blank"
      rel="noopener"
      aria-label={collapsed ? label : undefined}
      className={itemClasses(false, collapsed, compact)}
    >
      {content(false)}
    </a>
  ) : (
    <NavLink
      to={href}
      aria-label={collapsed ? label : undefined}
      className={({ isActive }) => itemClasses(isActive, collapsed, compact)}
    >
      {({ isActive }) => content(isActive)}
    </NavLink>
  );

  return collapsed ? (
    <Tooltip text={label} side="right">
      {link}
    </Tooltip>
  ) : (
    link
  );
}

function LoginCard({ collapsed }: { collapsed: boolean }) {
  const button =
    "flex items-center justify-center rounded-lg bg-blurple text-white transition-colors hover:bg-blurple/85";

  if (collapsed) {
    return (
      <Tooltip text="Log in with Discord" side="right">
        <LoginLink
          aria-label="Log in with Discord"
          className={clsx(button, "h-10 w-10 mx-auto")}
        >
          <DiscordIcon className="h-5 w-5" />
        </LoginLink>
      </Tooltip>
    );
  }

  return (
    <div>
      <LoginLink
        className={clsx(button, "h-10 w-full gap-2 text-[15px] font-medium")}
      >
        <DiscordIcon className="h-5 w-5 flex-none" />
        Log in with Discord
      </LoginLink>
      <p className="mt-2 px-1 text-center text-xs text-mist-500">
        Pick a server and save messages.
      </p>
    </div>
  );
}

function PlanCard({ collapsed }: { collapsed: boolean }) {
  const features = usePremiumGuildFeatures();

  if (collapsed || !features) {
    return (
      <NavigationItem
        href="/premium"
        label={features?.is_premium ? features.plan : "Premium"}
        icon={StarIcon}
        iconClassName={features ? "text-amber-300" : undefined}
        collapsed={collapsed}
      />
    );
  }

  if (features.is_premium) {
    return (
      <NavLink
        to="/premium"
        className={({ isActive }) =>
          clsx(
            "block rounded-xl border p-3 transition-colors",
            isActive
              ? "border-amber-400/30 bg-amber-400/5"
              : "border-white/5 bg-ink-800 hover:border-white/15",
          )
        }
      >
        <div className="flex items-center gap-2 text-[15px] font-medium text-mist-100">
          <StarIcon className="h-4 w-4 flex-none text-amber-300" />
          {features.plan}
        </div>
        <div className="text-sm text-mist-500 mt-1">Active on this server</div>
      </NavLink>
    );
  }

  return (
    <NavLink
      to="/premium"
      className="group block rounded-xl border border-amber-400/15 bg-ink-800 p-3 transition-colors hover:border-amber-400/30"
    >
      <div className="flex items-center gap-2 text-[15px] font-medium text-mist-100">
        <StarIcon className="h-4 w-4 flex-none text-amber-300" />
        Free plan
      </div>
      <div className="text-sm text-mist-400 mt-1">
        Get Premium for a custom bot and higher limits
      </div>
      <div className="mt-3 flex h-8 items-center justify-center rounded-lg bg-amber-400 text-sm font-semibold text-ink-900 transition-colors group-hover:bg-amber-300">
        Get Premium
      </div>
    </NavLink>
  );
}

function UserMenu({ user, collapsed }: { user: UserWire; collapsed: boolean }) {
  const [open, setOpen] = useState(false);

  const location = useLocation();
  useEffect(() => {
    setOpen(false);
  }, [location.pathname]);

  const menuItem =
    "flex items-center gap-2.5 rounded-lg px-2.5 py-2 text-sm text-mist-300 data-[active]:bg-white/5 data-[active]:text-mist-100";

  return (
    <Picker open={open} onOpenChange={setOpen} className="relative">
      <button
        type="button"
        {...pickerTriggerProps}
        aria-label="Account"
        aria-expanded={open}
        className={clsx(
          "flex items-center gap-2.5 w-full rounded-lg hover:bg-white/5 transition-colors",
          collapsed ? "justify-center p-1.5" : "px-2 py-1.5",
        )}
        onClick={() => setOpen((o) => !o)}
      >
        <img
          src={userAvatarUrl(user, 64)}
          alt=""
          className="h-7 w-7 rounded-full flex-none"
        />
        {!collapsed && (
          <>
            <span className="flex-auto truncate text-left text-[15px] text-mist-300">
              {user.name}
            </span>
            <EllipsisHorizontalIcon className="h-5 w-5 flex-none text-mist-500" />
          </>
        )}
      </button>

      {open && (
        <div
          className={clsx(
            "absolute bottom-full mb-2 rounded-xl border border-white/10 bg-ink-800 p-1 shadow-card z-10",
            collapsed ? "left-0 w-52" : "inset-x-0",
          )}
        >
          <PickerItem>
            {(props) => (
              <Link {...props} to="/app-settings" className={menuItem}>
                <AdjustmentsHorizontalIcon className="h-5 w-5 flex-none text-mist-400" />
                App Settings
              </Link>
            )}
          </PickerItem>
          <PickerItem>
            {(props) => (
              <LogoutLink {...props} className={menuItem}>
                <ArrowLeftOnRectangleIcon className="h-5 w-5 flex-none text-mist-400" />
                Log out
              </LogoutLink>
            )}
          </PickerItem>
        </div>
      )}
    </Picker>
  );
}

function NavigationGuildSelect({ collapsed }: { collapsed: boolean }) {
  const { data: guilds, isLoading } = useGuildsQuery();

  const [guildId, setGuildId] = useSendSettingsStore(
    useShallow((state) => [state.guildId, state.setGuildId]),
  );

  const guild = useMemo(
    () => guilds?.success && guilds.data.find((g) => g.id === guildId),
    [guilds, guildId],
  );

  useDefaultGuild(guildId, setGuildId);

  function selectGuild(guildId: string) {
    setGuildId(guildId);
    setOpen(false);
  }

  const [open, setOpen] = useState(false);

  return (
    <Picker open={open} onOpenChange={setOpen} className="relative">
      <button
        type="button"
        {...pickerTriggerProps}
        aria-label={guild ? `Server: ${guild.name}` : "Select a server"}
        aria-expanded={open}
        title={collapsed && guild ? guild.name : undefined}
        className={clsx(
          "relative flex items-center cursor-pointer w-full text-left group",
          collapsed
            ? "justify-center"
            : "gap-2.5 bg-ink-800 border border-white/5 hover:border-white/15 transition-colors rounded-xl px-2 py-1.5",
        )}
        onClick={() => setOpen((prev) => !prev)}
      >
        {isLoading ? (
          <div
            className={clsx(
              "flex-none flex items-center justify-center",
              collapsed ? "h-10 w-10" : "h-8 w-8",
            )}
          >
            <MascotLoader muted className={collapsed ? "h-6 w-6" : "h-5 w-5"} />
          </div>
        ) : guild ? (
          <img
            src={guildIconUrl(guild)}
            className={clsx(
              "rounded-full flex-none",
              collapsed ? "h-10 w-10 border border-white/10" : "h-8 w-8",
            )}
            alt=""
          />
        ) : collapsed ? (
          <div className="h-10 w-10 rounded-full flex-none flex items-center justify-center border border-white/10 bg-ink-800">
            <ChevronUpDownIcon className="text-mist-300 h-5 w-5" />
          </div>
        ) : null}
        {!collapsed && (
          <>
            <div className="text-[15px] font-medium text-mist-100 truncate flex-auto">
              {isLoading
                ? "Loading servers"
                : guild
                  ? guild.name
                  : "Select a server"}
            </div>
            <ChevronUpDownIcon className="text-mist-500 h-5 w-5 flex-none" />
          </>
        )}
        {collapsed && guild && (
          <div className="hidden group-hover:flex absolute inset-0 m-auto h-10 w-10 bg-black/40 rounded-full items-center justify-center">
            <ChevronUpDownIcon className="text-mist-100 h-5 w-5" />
          </div>
        )}
      </button>

      {open && (
        <div
          className={clsx(
            "absolute top-full mt-2 bg-ink-800 rounded-xl shadow-card w-64 max-h-128 flex flex-col border border-white/10 z-10",
            collapsed ? "left-0" : "inset-x-0 w-auto",
          )}
        >
          {/* The invite stays below the list, so it can be reached without scrolling past every server. */}
          <div className="overflow-y-auto p-1 min-h-0">
            {guilds?.success &&
              guilds.data.map((g) => (
                <PickerOption
                  key={g.id}
                  selected={g.id === guildId}
                  className={clsx(
                    "py-2 flex gap-2.5 items-center rounded-lg px-2.5 cursor-pointer w-full text-left data-[active]:bg-white/10",
                    g.id === guildId && "bg-white/5",
                  )}
                  onClick={() => selectGuild(g.id)}
                >
                  <img
                    src={guildIconUrl(g)}
                    alt=""
                    className="h-7 w-7 rounded-full flex-none"
                  />
                  <div className="text-sm text-mist-300 truncate">{g.name}</div>
                </PickerOption>
              ))}
          </div>
          <div className="flex-none border-t border-white/10 p-1">
            <PickerItem>
              {(props) => (
                <a
                  {...props}
                  className="py-2 flex gap-2.5 items-center data-[active]:bg-white/10 rounded-lg cursor-pointer px-2.5"
                  href="/invite"
                >
                  <PlusCircleIcon className="w-7 h-7 text-mist-400" />
                  <div className="text-sm text-mist-300">Invite the bot</div>
                </a>
              )}
            </PickerItem>
          </div>
        </div>
      )}
    </Picker>
  );
}
