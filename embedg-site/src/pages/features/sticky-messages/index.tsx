import React from "react";
import { LifebuoyIcon } from "@heroicons/react/24/solid";
import {
  ArrowPathIcon,
  ClockIcon,
  ExclamationTriangleIcon,
  PauseCircleIcon,
  Squares2X2Icon,
  UserCircleIcon,
} from "@heroicons/react/24/outline";
import { Avatar, DiscordButton } from "../../../components/discord";
import {
  ClosingCta,
  Faq,
  Features,
  Hero,
  LandingPage,
  Questions,
  Screenshot,
  Section,
  Steps,
} from "../../../components/landing";

const TITLE =
  "Discord sticky messages for rules and instructions | Embed Generator";
const DESCRIPTION =
  "Keep a message at the bottom of a Discord channel. When someone writes, Embed Generator posts it again below, with embeds and buttons. 1 is free.";
const STICKY = { label: "Create a sticky message", href: "/app/sticky" };
const GUIDE = "/docs/guides/sticky-messages";
const IMG = "/img/features/sticky-messages";

const steps = [
  {
    title: "Build the message",
    text: "Make it in the editor with embeds, images, or buttons, and save it. Any saved message works, except one with a poll.",
  },
  {
    title: "Pick the channel",
    text: "Open Sticky Messages in the app, choose your server, and pick the saved message and the channel it should stay in.",
  },
  {
    title: "Choose the wait",
    text: "Set the least time between two posts, from 5 seconds to 15 minutes, and select Create. The message is posted within a few seconds.",
  },
];

const features = [
  {
    icon: Squares2X2Icon,
    name: "Embeds, buttons, and layouts",
    text: "A sticky message is one of your saved messages, so it can have embeds, images, and Components V2 layouts. Buttons and select menus keep working after every repost.",
  },
  {
    icon: UserCircleIcon,
    name: "Your own name and avatar",
    text: "It's posted through a webhook, so it shows the name and avatar you set in the message instead of the bot's.",
    href: "/docs/features/custom-branding",
  },
  {
    icon: ClockIcon,
    name: "Calm in busy channels",
    text: "The wait between posts keeps it from jumping after every single message. In a fast channel, it moves at most once per wait.",
    href: `${GUIDE}#wait-between-posts`,
  },
  {
    icon: ArrowPathIcon,
    name: "Edits show up on their own",
    text: "Change the saved message, and the next post uses the new version. To post it right away, open the sticky message and select Save.",
  },
  {
    icon: PauseCircleIcon,
    name: "Pause it any time",
    text: "Turn Enabled off, and the last copy stays where it is. Deleting the sticky message removes that copy too.",
    href: `${GUIDE}#pause-or-delete`,
  },
  {
    icon: ExclamationTriangleIcon,
    name: "Tells you when it stops",
    text: "If the channel or the saved message is deleted, it stops and shows the reason. Fix it and select Save to start it again.",
  },
];

const faq: Faq[] = [
  {
    q: "How do I make a sticky message in Discord?",
    a: "Save a message in the editor, open Sticky Messages, and pick the saved message and a channel. Embed Generator posts it there and moves it to the bottom when something new is sent.",
    link: { label: "Sticky messages guide", href: GUIDE },
  },
  {
    q: "Are sticky messages free?",
    a: "Yes. Every server gets 1 sticky message for free, 10 with Embed Generator Premium, and 25 with Ultimate.",
    link: { label: "Pricing", href: "/pricing" },
  },
  {
    q: "Can a channel have more than one sticky message?",
    a: "No. A channel can have one sticky message. With Embed Generator Premium, you can have one in each of up to 10 channels.",
  },
  {
    q: "How often does it move?",
    a: "At most once per wait you pick, from 5 seconds to 15 minutes. When nobody writes in the channel, it stays where it is.",
  },
  {
    q: "Does it work in forum channels?",
    a: "Not in the forum itself, since a forum has no messages of its own to stay below. Pick one of its posts instead. The same goes for media channels.",
  },
  {
    q: "Can a sticky message have a poll?",
    a: "No. Posting it again would lose the votes, so messages with a poll can't be sticky.",
  },
  {
    q: "Does Embed Generator read the messages in the channel?",
    a: "No. It only notices that a new message was sent, so it knows when to move the sticky message. It doesn't keep anything about other messages.",
  },
  {
    q: "Does the bot have to be in my server?",
    a: "Yes. The Embed Generator bot sees when something new is sent in the channel and posts the sticky message again.",
  },
];

interface ChatMessage {
  id: number;
  author: string;
  avatar: string;
  color: string;
  time: string;
  text: string;
}

const initialChat: ChatMessage[] = [
  {
    id: 1,
    author: "maple",
    avatar: "/img/avatars/default-2.png",
    color: "text-[#F47FFF]",
    time: "Today at 9:38",
    text: "the texture pack crashes on 1.21, anyone else?",
  },
  {
    id: 2,
    author: "rowan",
    avatar: "/img/avatars/default-4.png",
    color: "text-[#1ABC9C]",
    time: "Today at 9:40",
    text: "same, the old version still works for me",
  },
];

type Item = ChatMessage | "sticky";

// A channel whose sticky message moves below whatever you type, like it does in Discord.
function StickyPreview(): JSX.Element {
  const [items, setItems] = React.useState<Item[]>([...initialChat, "sticky"]);
  const [posts, setPosts] = React.useState(0);
  const [draft, setDraft] = React.useState("");
  const nextId = React.useRef(initialChat.length + 1);
  const timer = React.useRef<ReturnType<typeof setTimeout>>();

  React.useEffect(() => () => clearTimeout(timer.current), []);

  function send(e: React.FormEvent) {
    e.preventDefault();
    const text = draft.trim();
    if (!text) return;
    const m: ChatMessage = {
      id: nextId.current++,
      author: "you",
      avatar: "/img/avatars/default-0.png",
      color: "text-mist-100",
      time: "Today at 9:42",
      text,
    };
    // Keep the last 3 member messages so the channel doesn't grow.
    setItems((all) => {
      const next = [...all, m];
      const extra = next.filter((i) => i !== "sticky").length - 3;
      let dropped = 0;
      return next.filter((i) => i === "sticky" || dropped++ >= extra);
    });
    setDraft("");
    clearTimeout(timer.current);
    timer.current = setTimeout(() => {
      setItems((all) => [...all.filter((i) => i !== "sticky"), "sticky"]);
      setPosts((p) => p + 1);
    }, 900);
  }

  return (
    <div>
      <div className="mb-2 text-xs text-mist-500">
        Send a message to see the sticky message move.
      </div>
      <div className="overflow-hidden rounded-2xl border border-solid border-white/5 bg-discord-bg shadow-card">
        <div className="border-0 border-b border-solid border-white/5 px-5 py-3 text-sm font-semibold text-mist-100">
          <span className="mr-1 text-mist-500">#</span>support
        </div>
        <div className="flex min-h-[380px] flex-col justify-end gap-4 px-5 pb-2 pt-5">
          {items.map((i) =>
            i === "sticky" ? (
              <div key={`sticky-${posts}`} className="animate-[fadeIn_300ms_ease-out]">
                <Sticky />
              </div>
            ) : (
              <Line key={i.id} m={i} />
            )
          )}
        </div>
        <form onSubmit={send} className="px-4 pb-4">
          <input
            value={draft}
            maxLength={120}
            onChange={(e) => setDraft(e.target.value)}
            placeholder="Message #support"
            aria-label="Message #support"
            className="box-border w-full rounded-lg border-0 bg-ink-700 px-4 py-3 font-sans text-sm text-mist-100 outline-none placeholder:text-mist-500 focus:ring-2 focus:ring-discord-button"
          />
        </form>
      </div>
    </div>
  );
}

function Line({ m }: { m: ChatMessage }): JSX.Element {
  return (
    <div className="flex animate-[fadeIn_200ms_ease-out] gap-4">
      <Avatar src={m.avatar} />
      <div className="min-w-0">
        <div className="mb-0.5 flex items-center gap-2 text-sm">
          <span className={`font-medium ${m.color}`}>{m.author}</span>
          <span className="text-xs text-mist-500">{m.time}</span>
        </div>
        <div className="break-words text-sm text-mist-300">{m.text}</div>
      </div>
    </div>
  );
}

function Sticky(): JSX.Element {
  return (
    <div className="flex gap-4">
      <Avatar icon={LifebuoyIcon} color="bg-[#E67E22]" />
      <div className="min-w-0 flex-1">
        <div className="mb-1 flex items-center gap-2 text-sm">
          <span className="font-medium text-mist-100">Pixel Lounge</span>
          <span className="rounded bg-discord-button px-1.5 py-px text-[10px] font-semibold uppercase leading-4 text-white">
            App
          </span>
          <span className="text-xs text-mist-500">Today at 9:42</span>
        </div>
        <div className="max-w-md rounded-md border-0 border-l-4 border-solid border-[#E67E22] bg-discord-embed p-4">
          <div className="mb-1 text-base font-semibold text-mist-100">
            Before you ask
          </div>
          <div className="text-sm leading-relaxed text-mist-300">
            Say which version you're on and what you already tried. Most
            crashes are answered in the FAQ.
          </div>
        </div>
        <div className="mt-2 flex flex-wrap gap-2">
          <DiscordButton>
            <span className="mr-1.5">📖</span>
            Read the FAQ
          </DiscordButton>
        </div>
      </div>
    </div>
  );
}

export default function StickyMessages(): JSX.Element {
  return (
    <LandingPage title={TITLE} description={DESCRIPTION} faq={faq}>
      <Hero
        title={
          <>
            <span className="text-azure-400">Sticky messages</span> that stay
            at the bottom of your Discord channel
          </>
        }
        text="Pick a saved message and a channel. When someone writes there, Embed Generator posts your message again below it and deletes the old copy. Your rules or instructions stay in view."
        cta={STICKY}
        stats={[
          { value: "1", label: "free per server" },
          { value: "10", label: "with Premium" },
          { value: "5 sec", label: "shortest wait between posts" },
        ]}
        aside={<StickyPreview />}
      />
      <Steps
        title="Set up a sticky message in three steps."
        steps={steps}
        aside={
          <Screenshot
            src={`${IMG}/form.webp`}
            alt="A sticky message with a saved message, the support channel, and a wait of 15 seconds"
          />
        }
      />
      <Features
        title="Built from the messages you already have."
        features={features}
      />
      <Section title="See what's running.">
        <p className="mb-8 mt-0 max-w-2xl text-base leading-relaxed text-mist-400">
          The list shows each sticky message with its channel, its wait, and
          when it was last posted. A stopped one says why, like a saved message
          that was deleted.
        </p>
        <Screenshot
          src={`${IMG}/list.webp`}
          alt="The list of sticky messages with active, paused, and stopped ones"
        />
      </Section>
      <Questions faq={faq} />
      <ClosingCta
        title="Ready for your first sticky message?"
        text="Pick a saved message and a channel, and it's posted within a few seconds. Every server gets 1 sticky message for free, with no payment details needed."
        cta={STICKY}
      />
    </LandingPage>
  );
}
