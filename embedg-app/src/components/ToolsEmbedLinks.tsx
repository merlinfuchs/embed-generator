import { type ReactNode, useMemo, useRef, useState } from "react";
import MessagePreview from "./MessagePreview";
import EditorInput from "./EditorInput";
import type { Message } from "../discord/schema";
import { getUniqueId } from "../util";
import ColorPicker from "./ColorPicker";
import { useEmbedLinkCreateMutation } from "../api/mutations";
import { useToasts } from "../util/toasts";
import { colorIntToHex } from "../util/discord";
import CheckBox from "./CheckBox";
import Collapsable from "./Collapsable";
import clsx from "clsx";
import { PADDED } from "./editorCard";
import { usePremiumUserFeatures } from "../util/premium";
import { useUserQuery } from "../api/queries";
import {
  useAttributionPriceId,
  useCheckout,
  usePaddlePrices,
} from "../util/checkout";
import ComponentEmbedEditor from "./ComponentEmbedEditor";
import {
  componentEmbedPayload,
  replaceComponentEmbed,
  useComponentEmbedContainer,
} from "../state/componentEmbed";
import { CodeBracketSquareIcon } from "@heroicons/react/20/solid";
import EditorIconButton from "./EditorIconButton";
import ToolsEmbedLinksJson from "./ToolsEmbedLinksJson";
import type { EmbedLinkFields } from "../util/embedLinkJson";

/** The line the server adds to the end of the preview for anyone without a
 * paid plan. */
const ATTRIBUTION =
  "-# Link preview from [message.style](https://message.style)";

/** Subscribes to the component embed on its own, so typing in the editor
 * doesn't re-render the whole tool. */
function ComponentEmbedPreview({
  msg,
  attribution,
}: {
  msg: Message;
  attribution: boolean;
}) {
  const container = useComponentEmbedContainer();
  const attributionId = useMemo(getUniqueId, []);

  const unfurled =
    container && attribution
      ? {
          ...container,
          components: [
            ...container.components,
            { id: attributionId, type: 10 as const, content: ATTRIBUTION },
          ],
        }
      : container;

  return <MessagePreview msg={msg} unfurledComponent={unfurled ?? undefined} />;
}

export default function ToolsEmbedLinks() {
  const [title, setTitle] = useState("");
  const [url, setUrl] = useState("");
  const [description, setDescription] = useState("");
  const [color, setColor] = useState<number | undefined>(undefined);
  const [imageUrl, setImageUrl] = useState("");

  const [providerName, setProviderName] = useState("");
  const [providerUrl, setProviderUrl] = useState("");

  const [authorName, setAuthorName] = useState("");
  const [authorUrl, setAuthorUrl] = useState("");

  const [twitterCard, setTwitterCard] = useState(true);

  const [componentEmbed, setComponentEmbed] = useState(false);
  const previewEmbedId = useMemo(getUniqueId, []);
  const attribution = usePremiumUserFeatures()?.embed_link_attribution ?? true;

  // What the fallback preview is built from, and what Discord shows when
  // there is no custom component.
  const fallbackEmbed = {
    id: previewEmbedId,
    url: url || undefined,
    title: title || undefined,
    description: description || undefined,
    color: color,
    author: authorName
      ? { name: authorName, url: authorUrl || undefined }
      : undefined,
    provider: providerName
      ? { name: providerName, url: providerUrl || undefined }
      : undefined,
    fields: [],
    thumbnail: imageUrl && !twitterCard ? { url: imageUrl } : undefined,
    image: imageUrl && twitterCard ? { url: imageUrl } : undefined,
  };

  const previewMsg = {
    content: "https://message.style/e/123",
    tts: false,
    username: "Some User",
    embeds: componentEmbed ? [] : [fallbackEmbed],
    components: [],
    actions: {},
  } satisfies Message;

  const [newLinkUrl, setNewLinkUrl] = useState("");
  // Taken when the JSON code opens, it only reads the fields once.
  const [jsonFieldsOpen, setJsonFieldsOpen] = useState<EmbedLinkFields | null>(
    null,
  );

  function jsonFields(): EmbedLinkFields {
    return {
      url,
      title,
      description,
      color,
      image_url: imageUrl,
      large_image: twitterCard,
      provider: { name: providerName, url: providerUrl },
      author: { name: authorName, url: authorUrl },
      component: componentEmbed
        ? (componentEmbedPayload()?.component ?? null)
        : null,
    };
  }

  function applyJsonFields(fields: EmbedLinkFields) {
    // First, as it throws on a component that isn't a container.
    if (fields.component) replaceComponentEmbed(fields.component);
    setComponentEmbed(!!fields.component);

    setUrl(fields.url);
    setTitle(fields.title);
    setDescription(fields.description);
    setColor(fields.color);
    setImageUrl(fields.image_url);
    setTwitterCard(fields.large_image);
    setProviderName(fields.provider.name);
    setProviderUrl(fields.provider.url);
    setAuthorName(fields.author.name);
    setAuthorUrl(fields.author.url);
    // Back to the form, so the imported link can be created.
    setNewLinkUrl("");
  }

  const jsonButton = (
    <EditorIconButton
      label="JSON Code"
      onClick={() => setJsonFieldsOpen(jsonFields())}
    >
      <CodeBracketSquareIcon />
    </EditorIconButton>
  );

  const embedLinkCreateMutation = useEmbedLinkCreateMutation();
  const createToast = useToasts((s) => s.create);

  function createEmbedLink() {
    if (!url) {
      createToast({
        title: "Some required fields are missing",
        message:
          "Please fill at least the  URL field before creating the embed link",
        type: "error",
      });
      return;
    }

    if (!isWebUrl(url)) {
      createToast({
        title: "Enter a full URL",
        message:
          "Start the URL with https:// or http://, like https://discord.gg/your-invite",
        type: "error",
      });
      return;
    }

    if (componentEmbed && !title && !description) {
      createToast({
        title: "The fallback preview is missing",
        message:
          "Add a title or description for Discord to fall back on and for platforms that don't render custom components",
        type: "error",
      });
      return;
    }

    embedLinkCreateMutation.mutate(
      {
        url,
        theme_color: color ? colorIntToHex(color) : null,
        og_title: title,
        og_description: description,
        og_image: imageUrl,
        og_site_name: providerName,
        oe_type: null,
        oe_author_name: authorName,
        oe_author_url: authorUrl,
        oe_provider_name: providerName,
        oe_provider_url: providerUrl,
        tw_card: twitterCard ? "summary_large_image" : null,
        component_embed: componentEmbed ? componentEmbedPayload() : null,
      },
      {
        onSuccess: (res) => {
          if (res.success) {
            setNewLinkUrl(res.data.url);
          } else {
            createToast({
              title: "Failed to create embed link",
              message: res.error.message,
              type: "error",
            });
          }
        },
      },
    );
  }

  const inputRef = useRef<HTMLInputElement>(null);

  function copy() {
    if (inputRef.current) {
      inputRef.current.select();
      inputRef.current.setSelectionRange(0, 99999);
      document.execCommand("copy");
      createToast({
        title: "Copied URL",
        message: "The URL has been copied to your clipboard",
        type: "success",
      });
    }
  }

  return (
    <div className="flex flex-col lg:flex-row lg:items-start h-full flex-auto w-full space-y-10 lg:space-y-0 lg:space-x-10">
      {newLinkUrl ? (
        <div className="w-full lg:w-7/12 space-y-5">
          <div className="flex items-center">
            <input
              type="text"
              className="bg-ink-900 rounded-l-lg px-3 py-2 text-mist-100 w-full focus:outline-none"
              value={newLinkUrl}
              readOnly
              ref={inputRef}
            />
            <button
              className="px-3 py-2 rounded-r-lg bg-azure-500 hover:bg-azure-400 text-white flex-none"
              onClick={copy}
            >
              Copy Link
            </button>
          </div>
          <div className="flex items-center space-x-2">
            <button
              className="px-3 py-2 rounded-lg border-2 border-white/15 hover:bg-white/5 hover:border-white/30 transition-colors cursor-pointer text-white"
              onClick={() => setNewLinkUrl("")}
            >
              Create New
            </button>
            {jsonButton}
          </div>
          {componentEmbed && attribution && (
            <AttributionUpsell>
              This link ends with the "Link preview from message.style" line.
              Links you create after buying the one-time removal won't have it.
            </AttributionUpsell>
          )}
        </div>
      ) : (
        <div className="w-full lg:w-7/12 space-y-5">
          <EditorInput
            label="URL"
            description="The URL that users will be redirected to when clicking your embed link."
            value={url}
            onChange={setUrl}
            type="url"
          />
          <Collapsable
            id="embedLink.preview"
            title={componentEmbed ? "Fallback Preview" : "Preview"}
            size="large"
            extra={
              componentEmbed ? (
                <div className="text-sm italic font-light text-mist-400">
                  everywhere but Discord
                </div>
              ) : undefined
            }
          >
            <div className={clsx(PADDED, "space-y-3")}>
              <div className="flex items-end space-x-3">
                <EditorInput
                  className="flex-1 min-w-0"
                  label="Title"
                  value={title}
                  onChange={setTitle}
                  maxLength={256}
                />
                <div>
                  <div className="text-xs font-semibold uppercase tracking-wide text-mist-400 mb-1.5">
                    Color
                  </div>
                  <ColorPicker value={color} onChange={setColor} />
                </div>
              </div>
              <div className="flex items-end space-x-3">
                <EditorInput
                  className="flex-1 min-w-0"
                  label="Provider"
                  value={providerName}
                  onChange={setProviderName}
                  maxLength={256}
                />
                <EditorInput
                  className="flex-1 min-w-0"
                  label="Provider URL"
                  value={providerUrl}
                  onChange={setProviderUrl}
                />
              </div>
              <div className="flex items-end space-x-3">
                <EditorInput
                  className="flex-1 min-w-0"
                  label="Author"
                  value={authorName}
                  onChange={setAuthorName}
                  maxLength={256}
                />
                <EditorInput
                  className="flex-1 min-w-0"
                  label="Author URL"
                  value={authorUrl}
                  onChange={setAuthorUrl}
                />
              </div>
              <EditorInput
                label="Description"
                value={description}
                onChange={setDescription}
                type="textarea"
                maxLength={4096}
              />
              <div className="flex space-x-3">
                <div>
                  <div className="text-xs font-semibold uppercase tracking-wide text-mist-400 mb-1.5">
                    Large
                  </div>
                  <CheckBox
                    label="Large"
                    checked={!twitterCard}
                    onChange={setTwitterCard}
                    height={10}
                  />
                </div>
                <EditorInput
                  label="Image URL"
                  value={imageUrl}
                  onChange={setImageUrl}
                  type="url"
                  imageUpload={true}
                  className="w-full"
                />
              </div>
            </div>
          </Collapsable>
          <Collapsable
            id="embedLink.customComponent"
            title="Custom Component"
            size="large"
            extra={
              <div className="text-sm italic font-light text-mist-400">
                Discord only
              </div>
            }
            buttons={
              <CheckBox
                label="Custom Component"
                checked={componentEmbed}
                onChange={setComponentEmbed}
              />
            }
          >
            {componentEmbed ? (
              <ComponentEmbedEditor />
            ) : (
              <div className={clsx(PADDED, "text-sm font-light text-mist-400")}>
                Replace the Discord preview with components: markdown, images,
                galleries and link buttons.
              </div>
            )}
          </Collapsable>
          <div className="sticky bottom-0 -mx-4 px-4 py-3 bg-ink-800/90 backdrop-blur border-t border-white/5 flex justify-between items-center">
            {jsonButton}
            <button
              className="px-3 py-2 rounded-lg text-white bg-azure-500 hover:bg-azure-400"
              onClick={createEmbedLink}
            >
              Create Link
            </button>
          </div>
        </div>
      )}
      <div className="w-full lg:w-5/12 space-y-3 lg:sticky lg:top-5">
        <div className="flex items-center space-x-2">
          <div className="uppercase text-mist-300 text-sm font-medium">
            Discord Preview
          </div>
          {componentEmbed && (
            <div className="text-sm italic font-light text-mist-400">
              other platforms get the fallback
            </div>
          )}
        </div>
        {componentEmbed ? (
          <>
            <ComponentEmbedPreview msg={previewMsg} attribution={attribution} />
            {attribution && !newLinkUrl && (
              <AttributionUpsell>
                Links made without a paid plan end with this line. Buy the
                one-time removal to leave it out of every link you create while
                logged in. Premium and Ultimate leave it out too.
              </AttributionUpsell>
            )}
          </>
        ) : (
          <MessagePreview msg={previewMsg} />
        )}
      </div>
      {jsonFieldsOpen && (
        <ToolsEmbedLinksJson
          fields={jsonFieldsOpen}
          onSave={applyJsonFields}
          onClose={() => setJsonFieldsOpen(null)}
        />
      )}
    </div>
  );
}

const upsellButtonClass =
  "px-3 py-2 rounded-lg bg-amber-400 hover:bg-amber-300 text-ink-900 font-semibold transition-colors whitespace-nowrap disabled:opacity-60 disabled:cursor-default";

function AttributionUpsell({ children }: { children: ReactNode }) {
  const priceId = useAttributionPriceId();
  const { data: user } = useUserQuery();
  // Buying on the website needs a login, the purchase belongs to the account. Discord's store
  // doesn't.
  const onWebsite = priceId !== "" && !!user?.success;

  return (
    <div className="rounded-lg border border-white/10 bg-ink-900/60 p-4 flex flex-col sm:flex-row sm:items-center gap-3">
      <div className="text-sm text-mist-300 flex-auto">{children}</div>
      <div className="flex-none flex flex-col items-start sm:items-end gap-1">
        {onWebsite ? (
          <AttributionCheckoutButton priceId={priceId} />
        ) : (
          <a
            href="/premium/embed-links"
            target="_blank"
            rel="noopener"
            className={upsellButtonClass}
          >
            Remove the line
          </a>
        )}
        <div className="text-xs text-mist-400">
          Paid once, no subscription
          {onWebsite && (
            <>
              {". "}
              <a
                href="/premium/embed-links"
                target="_blank"
                rel="noopener"
                className="underline hover:text-mist-100"
              >
                Buy in Discord
              </a>
            </>
          )}
        </div>
      </div>
    </div>
  );
}

/** Mounted only when the removal can be bought on the website, so Paddle loads only then. */
function AttributionCheckoutButton({ priceId }: { priceId: string }) {
  const { buy, pending, waiting } = useCheckout();
  const price = usePaddlePrices([priceId])[priceId];

  return (
    <button
      className={upsellButtonClass}
      disabled={pending || waiting}
      onClick={() => buy(priceId, null)}
    >
      {waiting
        ? "Removing the line…"
        : price
          ? `Remove the line for ${price}`
          : "Remove the line"}
    </button>
  );
}

// The link page only redirects to http and https URLs.
function isWebUrl(url: string) {
  return /^https?:\/\/[^/?#\s]/i.test(url);
}
