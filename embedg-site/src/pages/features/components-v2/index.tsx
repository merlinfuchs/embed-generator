import React from "react";
import {
  ArrowTopRightOnSquareIcon,
  ChevronDownIcon,
  CursorArrowRippleIcon,
  DocumentIcon,
  EllipsisHorizontalIcon,
  MinusIcon,
  PhotoIcon,
  QueueListIcon,
  RectangleGroupIcon,
  Square2StackIcon,
  Bars3BottomLeftIcon,
  ViewColumnsIcon,
} from "@heroicons/react/24/outline";
import { SparklesIcon, TrophyIcon } from "@heroicons/react/24/solid";
import { Avatar, DiscordButton } from "../../../components/discord";
import {
  ClosingCta,
  Faq,
  Features,
  Hero,
  LandingPage,
  Questions,
  Section,
  Steps,
} from "../../../components/landing";

const TITLE = "Discord Components V2 Builder | Embed Generator";
const DESCRIPTION =
  "Build Discord Components V2 messages in a visual editor: containers, sections, collapsibles, overflow menus, media galleries and buttons, with a live preview. Free, no code.";
const EDITOR = { label: "Open the editor", href: "/app/editor" };

const swatches = ["#5A7DFF", "#57F287", "#FEE75C", "#EB459E", "#ED4245"];

const steps = [
  {
    title: "Switch the editor to Components V2",
    text: "Open the editor and click Components V2 in the menu bar. A message uses either embeds or components, so switching starts from an empty message.",
  },
  {
    title: "Stack your components",
    text: "Add a container with an accent color, put sections, text, separators, images and collapsibles inside it, and add buttons below. The preview shows how Discord renders it.",
  },
  {
    title: "Send it",
    text: "Paste a webhook URL, or log in and pick a channel to send it through the bot. Buttons with actions and select menus need the bot.",
  },
];

const features = [
  {
    icon: Square2StackIcon,
    name: "Containers",
    text: "A box with an optional accent color down the side, like an embed, that holds the other components.",
  },
  {
    icon: ViewColumnsIcon,
    name: "Sections",
    text: "Text with an accessory on the right: a thumbnail in large, medium or small, a button, or an overflow menu.",
  },
  {
    icon: Bars3BottomLeftIcon,
    name: "Text displays and separators",
    text: "Markdown paragraphs with headings, lists and links, and dividers with adjustable spacing that break the message into parts.",
  },
  {
    icon: QueueListIcon,
    name: "Collapsibles",
    text: "Up to 10 items that members open and close, each with a label and its own text, images or buttons. A whole FAQ fits in one short message.",
  },
  {
    icon: PhotoIcon,
    name: "Media galleries and files",
    text: "Up to ten images or videos in a grid, and files shown inline where they belong in the message.",
  },
  {
    icon: CursorArrowRippleIcon,
    name: "Buttons, select menus and overflow menus",
    text: 'Action rows anywhere in the layout, with buttons that hand out roles or reply when the bot sends the message. An overflow menu fits up to 8 more options behind a "..." button.',
    href: "/docs/guides/interactive-components",
  },
];

const faq: Faq[] = [
  {
    q: "What is Discord Components V2?",
    a: "Discord's newer message layout system, introduced in April 2025. A message is built from components you stack and nest, like containers, sections, text displays, separators and media galleries, instead of text plus embeds.",
  },
  {
    q: "Can a message have embeds and Components V2?",
    a: "No. A Components V2 message has no regular content or embeds. A container with an accent color takes the place of an embed.",
  },
  {
    q: "Can I turn an existing message into Components V2?",
    a: "Yes, by editing it with Components V2 turned on. It can't go back: Discord doesn't let an edit turn Components V2 off again, so send a new message instead.",
  },
  {
    q: "Does it work with webhooks?",
    a: "Yes. Webhooks can send Components V2 layouts with collapsibles and link buttons. Buttons with actions, select menus and overflow menu items that run actions need the Embed Generator bot.",
    link: { label: "Discord webhooks", href: "/features/discord-webhooks" },
  },
  {
    q: "How big can a Components V2 message be?",
    a: "Discord allows up to 40 components per message, nested ones included, and 4,000 characters of text across all of them. Everything inside a collapsible counts, but its items don't. An overflow menu and each of its items count.",
  },
  {
    q: "What are collapsibles and overflow menus?",
    a: 'Two components Discord added to Components V2 on December 18, 2026. A collapsible holds up to 10 items that members click to open and close. An overflow menu is a "..." button with up to 8 items that run actions or open links, like buttons do.',
  },
  {
    q: "Do saved and scheduled messages support it?",
    a: "Yes. Saved messages, scheduled messages and custom command responses all work with Components V2.",
    link: {
      label: "Scheduled messages",
      href: "/features/scheduled-messages",
    },
  },
];

// A Components V2 announcement. The swatches change the container's accent color.
function MessagePreview(): JSX.Element {
  const [color, setColor] = React.useState(swatches[0]);

  return (
    <div>
      <div className="mb-2 flex flex-wrap items-center gap-x-4 gap-y-1 text-xs text-mist-500">
        <span>Pick the container's accent color.</span>
        <span className="flex items-center gap-1.5">
          {swatches.map((c) => (
            <button
              key={c}
              type="button"
              aria-label={`Set color ${c}`}
              onClick={() => setColor(c)}
              style={{ background: c }}
              className={[
                "h-4 w-4 cursor-pointer rounded-full border-2 border-solid p-0",
                color === c ? "border-white" : "border-transparent",
              ].join(" ")}
            />
          ))}
        </span>
      </div>
      <div className="rounded-2xl border border-solid border-white/5 bg-discord-bg p-5 shadow-card">
        <div className="flex gap-4">
          <Avatar icon={TrophyIcon} color="bg-amber-400" />
          <div className="min-w-0 flex-1">
            <div className="mb-1 flex items-center gap-2 text-sm">
              <span className="font-medium text-mist-100">Tournament Team</span>
              <span className="rounded bg-discord-button px-1.5 py-px text-[10px] font-semibold uppercase leading-4 text-white">
                App
              </span>
              <span className="text-xs text-mist-500">Today at 9:41</span>
            </div>
            <div
              className="mt-1 max-w-md rounded-lg border-0 border-l-4 border-solid bg-discord-embed p-4"
              style={{ borderColor: color }}
            >
              <div className="flex gap-4">
                <div className="min-w-0 flex-1">
                  <div className="mb-1 text-lg font-bold text-mist-100">
                    Summer Tournament
                  </div>
                  <div className="text-sm leading-relaxed text-mist-300">
                    Sign-ups are open until Friday. 32 teams, single
                    elimination.
                  </div>
                </div>
                <div className="flex h-16 w-16 flex-none items-center justify-center rounded-md bg-[linear-gradient(135deg,#F5B544,#E0631F)] text-white">
                  <TrophyIcon className="h-8 w-8" />
                </div>
              </div>
              <div className="my-3 h-px bg-white/10" />
              <div className="text-sm leading-relaxed text-mist-300">
                <strong className="text-mist-100">Prize pool:</strong> $500 ·{" "}
                <strong className="text-mist-100">Format:</strong> 5v5 ·{" "}
                <strong className="text-mist-100">Starts:</strong> Saturday, 6
                PM
              </div>
              <div className="mt-3 grid grid-cols-2 gap-1 overflow-hidden rounded-md">
                <div className="flex h-24 items-end bg-[linear-gradient(135deg,#3F5BD9,#7B4EF2)] p-2 text-xs font-semibold text-white/90">
                  Bracket
                </div>
                <div className="flex h-24 items-end bg-[linear-gradient(135deg,#1F8A5B,#57F287)] p-2 text-xs font-semibold text-white/90">
                  Map pool
                </div>
              </div>
              <div className="mt-3 flex flex-wrap gap-2">
                <DiscordButton style="primary">Sign up</DiscordButton>
                <DiscordButton style="secondary">Rules</DiscordButton>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}

const tree: { icon: typeof DocumentIcon; name: string; note?: string; depth: number }[] = [
  { icon: Square2StackIcon, name: "Container", note: "accent color", depth: 0 },
  { icon: ViewColumnsIcon, name: "Section", note: "thumbnail", depth: 1 },
  { icon: MinusIcon, name: "Separator", depth: 1 },
  { icon: Bars3BottomLeftIcon, name: "Text Display", depth: 1 },
  { icon: PhotoIcon, name: "Media Gallery", note: "2 images", depth: 1 },
  { icon: RectangleGroupIcon, name: "Action Row", note: "2 buttons", depth: 1 },
];

// The announcement above as the editor lays it out.
function ComponentTree(): JSX.Element {
  return (
    <div className="rounded-2xl border border-solid border-white/5 bg-ink-800 p-5 shadow-card">
      <div className="mb-4 flex items-center justify-between">
        <div className="text-xs font-medium uppercase text-mist-400">
          Components
        </div>
        <div className="inline-flex rounded-lg bg-ink-900 p-1 text-sm">
          <span className="px-3 py-1 text-mist-500">Embeds V1</span>
          <span className="rounded-md bg-ink-700 px-3 py-1 font-medium text-mist-100">
            Components V2
          </span>
        </div>
      </div>
      <ul className="m-0 grid list-none gap-2 p-0">
        {tree.map((c) => (
          <li
            key={c.name}
            className="flex items-center gap-3 rounded-lg bg-ink-900 px-3 py-2.5 text-sm"
            style={{ marginLeft: c.depth * 24 }}
          >
            <c.icon className="h-4 w-4 flex-none text-azure-300" />
            <span className="text-mist-100">{c.name}</span>
            {c.note && <span className="text-mist-500">{c.note}</span>}
          </li>
        ))}
      </ul>
    </div>
  );
}

const rules = [
  {
    label: "How do I get roles?",
    description: "Colors, pings, and games",
    text: "Head to #roles and click the buttons under the role menu. Click a role again to remove it.",
  },
  {
    label: "Can I post my own server?",
    text: "Only in #self-promo, once a week. Links anywhere else get removed.",
  },
  {
    label: "Who do I ask for help?",
    text: "Anyone with the Helper role. For anything private, use Report a member in the menu above.",
  },
];

const menu: {
  heading?: string;
  items: { label: string; link?: boolean; danger?: boolean; reply?: string }[];
}[] = [
  {
    items: [
      { label: "Read the full rules", link: true },
      {
        label: "Report a member",
        reply: "Thanks. The staff team got your report and will look at it.",
      },
    ],
  },
  {
    heading: "Staff",
    items: [
      {
        label: "Lock this channel",
        danger: true,
        reply: "You need the Manage Channels permission to use this.",
      },
    ],
  },
];

// A Components V2 welcome message. The collapsible items open and close and the "..." menu opens,
// like they do in Discord.
function CollapsiblePreview(): JSX.Element {
  const [open, setOpen] = React.useState<number[]>([0]);
  const [menuOpen, setMenuOpen] = React.useState(false);
  const [reply, setReply] = React.useState<string | null>(null);

  const toggle = (i: number) =>
    setOpen((o) => (o.includes(i) ? o.filter((x) => x !== i) : [...o, i]));

  return (
    <div className="max-w-xl">
      <div className="mb-2 text-xs text-mist-500">
        Click the items and the "..." button.
      </div>
      <div className="rounded-2xl border border-solid border-white/5 bg-discord-bg p-5 shadow-card">
        <div className="flex gap-4">
          <Avatar icon={SparklesIcon} color="bg-violet-500" />
          <div className="min-w-0 flex-1">
            <div className="mb-1 flex items-center gap-2 text-sm">
              <span className="font-medium text-mist-100">Pixel Park</span>
              <span className="rounded bg-discord-button px-1.5 py-px text-[10px] font-semibold uppercase leading-4 text-white">
                App
              </span>
              <span className="text-xs text-mist-500">Today at 9:41</span>
            </div>
            <div className="mt-1 max-w-md rounded-lg border-0 border-l-4 border-solid border-violet-400 bg-discord-embed p-4">
              <div className="flex gap-4">
                <div className="min-w-0 flex-1">
                  <div className="mb-1 text-lg font-bold text-mist-100">
                    Welcome to Pixel Park
                  </div>
                  <div className="text-sm leading-relaxed text-mist-300">
                    A server for pixel artists. Read the basics below before you
                    post.
                  </div>
                </div>
                <div className="relative flex-none">
                  <button
                    type="button"
                    aria-label="More options"
                    aria-expanded={menuOpen}
                    onClick={() => setMenuOpen((m) => !m)}
                    className="flex cursor-pointer items-center rounded border-0 bg-[#4E5058] px-2.5 py-1 text-white transition-colors hover:bg-[#6D6F78]"
                  >
                    <EllipsisHorizontalIcon className="h-5 w-5" />
                  </button>
                  {menuOpen && (
                    <div className="absolute right-0 top-[calc(100%+4px)] z-20 w-56 rounded-lg border border-solid border-white/10 bg-[#2b2d31] px-2 py-1.5 shadow-card">
                      {menu.map((g, gi) => (
                        <div
                          key={gi}
                          className={
                            gi > 0
                              ? "mt-1.5 border-0 border-t border-solid border-white/10 pt-1.5"
                              : ""
                          }
                        >
                          {g.heading && (
                            <div className="px-2 pb-1 pt-2 text-sm text-mist-500">
                              {g.heading}
                            </div>
                          )}
                          {g.items.map((item) => (
                            <button
                              key={item.label}
                              type="button"
                              onClick={() => {
                                setMenuOpen(false);
                                setReply(item.reply ?? null);
                              }}
                              className={[
                                "flex w-full cursor-pointer items-center justify-between gap-2 rounded border-0 bg-transparent p-2 text-left text-[15px] font-medium hover:bg-white/5",
                                item.danger ? "text-[#f57976]" : "text-mist-100",
                              ].join(" ")}
                            >
                              {item.label}
                              {item.link && (
                                <ArrowTopRightOnSquareIcon className="h-4 w-4 text-mist-400" />
                              )}
                            </button>
                          ))}
                        </div>
                      ))}
                    </div>
                  )}
                </div>
              </div>
              <div className="mt-3 rounded-lg border border-solid border-white/10 bg-[#2b2d31] px-4 py-1">
                {rules.map((r, i) => {
                  const isOpen = open.includes(i);
                  return (
                    <div
                      key={r.label}
                      className={
                        i > 0 ? "border-0 border-t border-solid border-white/10" : ""
                      }
                    >
                      <button
                        type="button"
                        aria-expanded={isOpen}
                        onClick={() => toggle(i)}
                        className="flex w-full cursor-pointer items-center gap-2 border-0 bg-transparent py-2.5 text-left"
                      >
                        <span className="min-w-0 flex-1">
                          <span className="block text-[15px] font-medium text-mist-100">
                            {r.label}
                          </span>
                          {r.description && (
                            <span className="block text-[13px] text-mist-400">
                              {r.description}
                            </span>
                          )}
                        </span>
                        <ChevronDownIcon
                          className={[
                            "h-5 w-5 flex-none text-mist-300 transition-transform",
                            isOpen ? "" : "-rotate-90",
                          ].join(" ")}
                        />
                      </button>
                      {isOpen && (
                        <div className="pb-3 text-sm leading-relaxed text-mist-300">
                          {r.text}
                        </div>
                      )}
                    </div>
                  );
                })}
              </div>
            </div>
            {reply && (
              <div className="mt-3 max-w-md text-sm text-mist-300 [animation:fadeIn_.2s_ease-out]">
                <div>{reply}</div>
                <div className="mt-1 text-xs text-mist-500">
                  Only you can see this
                </div>
              </div>
            )}
          </div>
        </div>
      </div>
    </div>
  );
}

export default function ComponentsV2(): JSX.Element {
  return (
    <LandingPage title={TITLE} description={DESCRIPTION} faq={faq}>
      <Hero
        title={
          <>
            Discord <span className="text-azure-400">Components V2</span>{" "}
            builder
          </>
        }
        text="Components V2 is Discord's newer message layout. Stack containers, sections, images and buttons in any order instead of one block of text plus embeds, and see the result as you build it."
        cta={EDITOR}
        stats={[
          { value: "Free", label: "no account needed" },
          { value: "40", label: "components per message" },
          { value: "Live", label: "preview as you type" },
        ]}
        aside={<MessagePreview />}
      />
      <Steps
        title="Build a Components V2 message in three steps."
        steps={steps}
        aside={<ComponentTree />}
      />
      <Features title="Every Components V2 block." features={features} />
      <Section title="Collapsibles and overflow menus.">
        <p className="mb-8 mt-0 max-w-2xl text-lg leading-relaxed text-mist-400">
          Discord added both on December 18, 2026, and the editor already has
          them. Put a long FAQ or a list of rules into items members open and
          close. Tuck extra options, like reporting a message or a staff tool,
          behind a "..." button instead of a row of buttons.
        </p>
        <CollapsiblePreview />
      </Section>
      <Questions faq={faq} />
      <ClosingCta
        title="Ready to build?"
        text="Switch the editor to Components V2 and start stacking."
        cta={EDITOR}
      />
    </LandingPage>
  );
}
