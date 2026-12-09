import { IdentificationIcon } from "@heroicons/react/24/solid";
import { type ChangeEvent, useEffect, useRef, useState } from "react";
import {
  useBotProfileResetMutation,
  useBotProfileUpdateMutation,
} from "../api/mutations";
import { useBotProfileQuery, useCustomBotQuery } from "../api/queries";
import { useSendSettingsStore } from "../state/sendSettings";
import { usePremiumGuildFeatures } from "../util/premium";
import { readAsDataUrl } from "../util/addAttachments";
import { useToasts } from "../util/toasts";
import { getRelativeUrl } from "../util/url";
import ConfirmModal from "./ConfirmModal";
import PremiumSuggest from "./PremiumSuggest";
import SettingsCustomBot from "./SettingsCustomBot";

// The server checks the same limits. These only spare an upload that would fail.
const MAX_NICK_LENGTH = 32;
const MAX_BIO_LENGTH = 190;
const MAX_IMAGE_SIZE = 8 * 1024 * 1024;
const IMAGE_TYPES = ["image/png", "image/jpeg", "image/gif", "image/webp"];

const DEFAULT_NAME = "Embed Generator";

// null keeps the current image, an empty string removes it, and a data URL replaces it. The
// update request takes the same values.
type ImageChange = null | string;

const secondaryButtonClass =
  "px-3 py-2 rounded-lg border-2 border-white/15 hover:bg-white/5 hover:border-white/30 transition-colors cursor-pointer text-white text-sm disabled:opacity-50 disabled:cursor-not-allowed";

export default function SettingsBotProfile() {
  const guildId = useSendSettingsStore((s) => s.guildId);
  const features = usePremiumGuildFeatures();
  const { data: customBot } = useCustomBotQuery(guildId);
  const [showCustomBot, setShowCustomBot] = useState(false);

  // A server that set up its own bot sees it right away, also while it's paused.
  const customBotConfigured = !!customBot?.success;
  const customBotActive = customBotConfigured && !customBot.data.plan_paused;
  const allowed = !!features?.bot_profile;

  // Without this, servers with Premium would see the upsell until the plan loads.
  if (!features) return null;

  return (
    <div className="space-y-5">
      <BotProfileForm allowed={allowed} customBotActive={customBotActive} />
      {customBotConfigured || showCustomBot ? (
        <SettingsCustomBot />
      ) : (
        allowed && (
          <div className="bg-ink-700 rounded-lg p-5 flex flex-col md:flex-row md:items-center gap-5">
            <div className="flex-auto">
              <div className="font-medium text-mist-300 mb-1">Custom bot</div>
              <div className="text-mist-400 font-light text-sm">
                A custom bot is a second bot you create in the Discord Developer
                Portal. It joins your server next to Embed Generator and has
                your name and avatar in every server. You need one for custom
                commands. It replies to buttons, select menus, and custom
                commands. Embed Generator keeps this profile for its own
                commands like /embed.
              </div>
            </div>
            <button
              type="button"
              className={`${secondaryButtonClass} flex-none`}
              onClick={() => setShowCustomBot(true)}
            >
              Use your own bot instead
            </button>
          </div>
        )
      )}
    </div>
  );
}

function BotProfileForm({
  allowed,
  customBotActive,
}: {
  allowed: boolean;
  customBotActive: boolean;
}) {
  const guildId = useSendSettingsStore((s) => s.guildId);
  const createToast = useToasts((s) => s.create);

  const { data: profile } = useBotProfileQuery(guildId);
  const updateMutation = useBotProfileUpdateMutation();
  const resetMutation = useBotProfileResetMutation();

  const [nick, setNick] = useState("");
  const [bio, setBio] = useState("");
  const [avatar, setAvatar] = useState<ImageChange>(null);
  const [banner, setBanner] = useState<ImageChange>(null);
  const [resetModal, setResetModal] = useState(false);

  const current = profile?.success ? profile.data : null;

  useEffect(() => {
    setNick(current?.nick ?? "");
    setBio(current?.bio ?? "");
    setAvatar(null);
    setBanner(null);
  }, [current]);

  const dirty =
    nick !== (current?.nick ?? "") ||
    bio !== (current?.bio ?? "") ||
    avatar !== null ||
    banner !== null;
  const hasProfile = !!current?.updated_at;

  // What the bot shows after saving. An empty string is a removed image.
  const avatarUrl = avatar ?? current?.avatar_url;
  const bannerUrl = banner ?? current?.banner_url;

  function save() {
    if (!guildId) return;

    updateMutation.mutate(
      {
        guildId,
        req: { nick, bio, avatar, banner },
      },
      {
        onSuccess: (res) => {
          if (res.success) {
            createToast({
              title: "Profile saved",
              message: "Members in this server see the new profile now.",
              type: "success",
            });
          } else {
            createToast({
              title: "The profile wasn't saved",
              message: res.error.message || "Try again in a minute.",
              type: "error",
            });
          }
        },
      },
    );
  }

  function reset() {
    if (!guildId) return;

    resetMutation.mutate(
      { guildId },
      {
        onSuccess: (res) => {
          setResetModal(false);
          if (!res.success) {
            createToast({
              title: "The profile wasn't reset",
              message: res.error.message || "Try again in a minute.",
              type: "error",
            });
          }
        },
      },
    );
  }

  return (
    <div className="bg-ink-700 rounded-lg p-5">
      <h2 className="text-mist-100 text-lg font-semibold mb-3 flex items-center gap-2.5">
        <IdentificationIcon className="h-5 w-5 text-mist-300" />
        Bot Profile
      </h2>
      <div className="text-mist-400 font-light text-sm mb-10">
        Give Embed Generator its own name, avatar, banner, and bio in this
        server. Members see them on the bot's replies and in the member list.
        Other servers and messages sent through webhooks aren't affected.
      </div>

      {customBotActive && (
        <div className="bg-ink-800 rounded-lg px-4 py-3 text-mist-300 text-sm mb-10">
          Your custom bot replies to buttons, select menus, and custom commands
          in this server. This profile is for Embed Generator, which stays in
          the member list and still answers its own commands like /embed.
        </div>
      )}

      {!allowed ? (
        <>
          {hasProfile && (
            <div className="flex items-center justify-between gap-5 mb-5">
              <div className="text-mist-300 text-sm">
                This server no longer has Premium. The profile stays for 7 days
                after Premium ends, then goes back to the default.
              </div>
              <button
                type="button"
                className={`${secondaryButtonClass} flex-none`}
                onClick={() => setResetModal(true)}
              >
                Reset now
              </button>
            </div>
          )}
          <PremiumSuggest />
        </>
      ) : (
        <div className="flex flex-col-reverse lg:flex-row gap-10">
          <div className="flex-auto space-y-8 min-w-0">
            <div>
              <div className="flex items-baseline justify-between mb-1">
                <label
                  htmlFor="bot-profile-nick"
                  className="font-medium text-mist-300"
                >
                  Name
                </label>
                <div className="text-mist-500 text-sm">
                  {[...nick].length} of {MAX_NICK_LENGTH}
                </div>
              </div>
              <div className="text-mist-400 font-light text-sm mb-3">
                Leave it empty to use Embed Generator.
              </div>
              <input
                id="bot-profile-nick"
                type="text"
                className="px-3 h-10 bg-ink-900 w-full rounded-lg focus:outline-none text-mist-300"
                placeholder={DEFAULT_NAME}
                value={nick}
                maxLength={MAX_NICK_LENGTH}
                onChange={(e) => setNick(e.target.value)}
              />
            </div>

            <ImageField
              label="Avatar"
              description="PNG, JPEG, GIF, or WebP, up to 8 MB. Square images fit best."
              hasImage={!!avatarUrl}
              onChange={setAvatar}
            />

            <ImageField
              label="Banner"
              description="Shows at the top of the bot's profile. Images around 680 by 240 pixels fit best."
              hasImage={!!bannerUrl}
              onChange={setBanner}
            />

            <div>
              <div className="flex items-baseline justify-between mb-1">
                <label
                  htmlFor="bot-profile-bio"
                  className="font-medium text-mist-300"
                >
                  Bio
                </label>
                <div className="text-mist-500 text-sm">
                  {[...bio].length} of {MAX_BIO_LENGTH}
                </div>
              </div>
              <div className="text-mist-400 font-light text-sm mb-3">
                Shows on the bot's profile in this server. Leave it empty to use
                Embed Generator's own bio.
              </div>
              <textarea
                id="bot-profile-bio"
                className="px-3 py-2 bg-ink-900 w-full rounded-lg focus:outline-none text-mist-300 h-24 resize-none"
                value={bio}
                maxLength={MAX_BIO_LENGTH}
                onChange={(e) => setBio(e.target.value)}
              />
            </div>

            <div className="flex flex-wrap justify-end gap-3">
              {hasProfile && (
                <button
                  type="button"
                  className={secondaryButtonClass}
                  onClick={() => setResetModal(true)}
                >
                  Reset to default
                </button>
              )}
              <button
                type="button"
                className="px-3 py-2 rounded-lg bg-azure-500 hover:bg-azure-400 text-white text-sm cursor-pointer disabled:opacity-50 disabled:cursor-not-allowed"
                onClick={save}
                disabled={!dirty || updateMutation.isPending}
              >
                {updateMutation.isPending ? "Saving..." : "Save"}
              </button>
            </div>
          </div>

          <ProfilePreview
            name={nick.trim() || DEFAULT_NAME}
            avatarUrl={avatarUrl || getRelativeUrl("/logo.svg")}
            bannerUrl={bannerUrl || null}
            bio={bio.trim()}
          />
        </div>
      )}

      {resetModal && (
        <ConfirmModal
          title="Reset the bot's profile in this server?"
          subTitle="Embed Generator goes back to its normal name, avatar, banner, and bio here."
          pending={resetMutation.isPending}
          onClose={() => setResetModal(false)}
          onConfirm={reset}
        />
      )}
    </div>
  );
}

function ImageField({
  label,
  description,
  hasImage,
  onChange,
}: {
  label: string;
  description: string;
  hasImage: boolean;
  onChange: (value: ImageChange) => void;
}) {
  const inputRef = useRef<HTMLInputElement>(null);
  const createToast = useToasts((s) => s.create);

  function onFile(e: ChangeEvent<HTMLInputElement>) {
    const file = e.target.files?.[0];
    // Reset, or picking the same file again does nothing.
    e.target.value = "";
    if (!file) return;

    const name = label.toLowerCase();
    const problem = !IMAGE_TYPES.includes(file.type)
      ? "has to be a PNG, JPEG, GIF, or WebP image"
      : file.size > MAX_IMAGE_SIZE
        ? "can be at most 8 MB"
        : null;
    if (problem) {
      createToast({
        title: `The ${name} wasn't added`,
        message: `The ${name} ${problem}.`,
        type: "error",
      });
      return;
    }

    readAsDataUrl(file).then(onChange, () =>
      createToast({
        title: `The ${name} wasn't added`,
        message: "The file couldn't be read. Try another one.",
        type: "error",
      }),
    );
  }

  return (
    <div>
      <div className="font-medium text-mist-300 mb-1">{label}</div>
      <div className="text-mist-400 font-light text-sm mb-3">{description}</div>
      <input
        type="file"
        className="hidden"
        ref={inputRef}
        onChange={onFile}
        accept={IMAGE_TYPES.join(",")}
      />
      <div className="flex gap-3">
        <button
          type="button"
          className="px-3 h-10 rounded-lg bg-ink-500 hover:bg-ink-600 text-white text-sm cursor-pointer"
          onClick={() => inputRef.current?.click()}
        >
          {hasImage
            ? `Change ${label.toLowerCase()}`
            : `Upload ${label.toLowerCase()}`}
        </button>
        {hasImage && (
          <button
            type="button"
            className="px-3 h-10 rounded-lg text-mist-300 hover:text-white text-sm cursor-pointer"
            onClick={() => onChange("")}
          >
            Remove
          </button>
        )}
      </div>
    </div>
  );
}

// Roughly how Discord shows the bot's profile when a member clicks its name.
function ProfilePreview({
  name,
  avatarUrl,
  bannerUrl,
  bio,
}: {
  name: string;
  avatarUrl: string;
  bannerUrl: string | null;
  bio: string;
}) {
  return (
    <div className="lg:w-72 flex-none">
      <div className="text-mist-500 text-sm mb-2">Preview</div>
      <div className="bg-ink-900 rounded-lg overflow-hidden">
        {bannerUrl ? (
          <img src={bannerUrl} alt="" className="h-24 w-full object-cover" />
        ) : (
          <div className="h-24 bg-azure-500/40" />
        )}
        <div className="px-4 pb-4">
          <img
            src={avatarUrl}
            alt=""
            className="h-20 w-20 rounded-full border-[6px] border-ink-900 bg-ink-900 -mt-10 object-cover"
          />
          <div className="mt-2 flex items-center gap-1.5 min-w-0">
            <div className="text-white text-lg font-semibold truncate">
              {name}
            </div>
            <span className="bg-azure-500 text-white text-[10px] font-semibold px-1 rounded flex-none">
              APP
            </span>
          </div>
          {bio && (
            <div className="text-mist-300 text-sm mt-3 whitespace-pre-wrap break-words">
              {bio}
            </div>
          )}
        </div>
      </div>
    </div>
  );
}
