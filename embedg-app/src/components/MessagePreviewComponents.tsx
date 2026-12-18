import { ChevronDownIcon } from "@heroicons/react/20/solid";
import clsx from "clsx";
import { type ReactNode, useContext, useEffect, useState } from "react";
import type {
  MessageComponent,
  MessageComponentActionRow,
  MessageComponentButton,
  MessageComponentCollapsible,
  MessageComponentCollapsibleItem,
  MessageComponentContainer,
  MessageComponentEntitySelect,
  MessageComponentFile,
  MessageComponentMediaGallery,
  MessageComponentMenuItem,
  MessageComponentOverflowMenu,
  MessageComponentSection,
  MessageComponentSelectMenu,
  MessageComponentSeparator,
  MessageComponentThumbnail,
  MessageEmbed,
  UnfurledMediaItem,
} from "../discord/schema";
// @ts-expect-error untyped
import { toHTML } from "../discord/markdown";
import { emojiUrl } from "../discord/cdn";
import { colorIntToHex } from "../util/discord";
import { safeHref } from "../util/url";
import {
  type MessageAttachment,
  attachmentNames,
  embedImageUrls,
  PreviewAttachmentsContext,
  findAttachment,
  isSpoilerName,
  formatFileSize,
  isInlineImage,
  resolvePreviewUrl,
  usePreviewUrl,
} from "../state/attachments";
import Picker, { PickerItem, PickerOption, pickerTriggerProps } from "./Picker";
import Twemoji from "./Twemoji";

const buttonColors = {
  1: "discord-button-primary",
  2: "discord-button-secondary",
  3: "discord-button-success",
  4: "discord-button-destructive",
  5: "discord-button-secondary",
};

function ComponentEmoji({
  emoji,
}: {
  emoji: NonNullable<MessageComponentButton["emoji"]>;
}) {
  if (emoji.id) {
    return (
      <img
        src={emojiUrl({ id: emoji.id, animated: emoji.animated })}
        alt=""
        className="discord-button-emoji"
      />
    );
  }

  return <Twemoji className="discord-button-emoji">{emoji.name}</Twemoji>;
}

function LaunchIcon() {
  return (
    <svg
      className="discord-button-launch"
      aria-hidden="true"
      width="16"
      height="16"
      viewBox="0 0 24 24"
    >
      <path
        fill="currentColor"
        d="M10 5V3H5.375C4.06519 3 3 4.06519 3 5.375V18.625C3 19.936 4.06519 21 5.375 21H18.625C19.936 21 21 19.936 21 18.625V14H19V19H5V5H10Z"
      ></path>
      <path
        fill="currentColor"
        d="M21 2.99902H14V4.99902H17.586L9.29297 13.292L10.707 14.706L19 6.41302V9.99902H21V2.99902Z"
      ></path>
    </svg>
  );
}

export function PreviewButton({ button }: { button: MessageComponentButton }) {
  const content = (
    <>
      {button.emoji && <ComponentEmoji emoji={button.emoji} />}
      <span>{button.label}</span>
    </>
  );

  const className = clsx(
    "discord-button discord-button-hoverable",
    buttonColors[button.style],
    button.disabled && "discord-button-disabled",
  );

  if (button.style === 5) {
    return (
      <a
        className={className}
        target="_blank"
        href={safeHref(button.url)}
        rel="noreferrer"
      >
        {content}
        <LaunchIcon />
      </a>
    );
  }

  return <div className={className}>{content}</div>;
}

function PreviewMenuItem({
  item,
  onPick,
}: {
  item: MessageComponentMenuItem;
  onPick: () => void;
}) {
  const className = clsx(
    "discord-overflow-menu-item",
    item.style === 2 && "discord-overflow-menu-item-danger",
    item.disabled && "discord-overflow-menu-item-disabled",
  );
  const content = (
    <>
      {item.emoji && <ComponentEmoji emoji={item.emoji} />}
      <span className="discord-overflow-menu-item-text">
        <span>{item.label}</span>
        {item.description && (
          <span className="discord-overflow-menu-item-description">
            {item.description}
          </span>
        )}
      </span>
    </>
  );

  if (item.style === 3) {
    return (
      <PickerItem disabled={item.disabled}>
        {(props) => (
          <a
            {...props}
            className={className}
            target="_blank"
            href={safeHref(item.url)}
            rel="noreferrer"
            onClick={onPick}
          >
            {content}
            <LaunchIcon />
          </a>
        )}
      </PickerItem>
    );
  }
  return (
    <PickerOption
      disabled={item.disabled}
      className={className}
      onClick={onPick}
    >
      {content}
    </PickerOption>
  );
}

/** A "..." button that opens the menu below it, closed again by picking an item. */
function PreviewOverflowMenu({ menu }: { menu: MessageComponentOverflowMenu }) {
  const [open, setOpen] = useState(false);

  return (
    <Picker
      open={open}
      onOpenChange={setOpen}
      className="discord-overflow-menu"
    >
      <button
        type="button"
        {...pickerTriggerProps}
        aria-label="More options"
        aria-expanded={open}
        className="discord-button discord-button-hoverable discord-button-secondary discord-overflow-menu-button"
        onClick={() => setOpen(!open)}
      >
        <svg aria-hidden="true" width="20" height="20" viewBox="0 0 24 24">
          <path
            fill="currentColor"
            d="M4 14a2 2 0 1 0 0-4 2 2 0 0 0 0 4ZM12 14a2 2 0 1 0 0-4 2 2 0 0 0 0 4ZM20 14a2 2 0 1 0 0-4 2 2 0 0 0 0 4Z"
          />
        </svg>
      </button>
      {open && (
        <div className="discord-overflow-menu-popout">
          {menu.groups.map((group) => (
            <div key={group.id} className="discord-overflow-menu-group">
              {group.label && (
                <div className="discord-overflow-menu-group-label">
                  {group.label}
                </div>
              )}
              {group.components.map((item) => (
                <PreviewMenuItem
                  key={item.id}
                  item={item}
                  onPick={() => setOpen(false)}
                />
              ))}
            </div>
          ))}
        </div>
      )}
    </Picker>
  );
}

export function PreviewSelectMenu({
  selectMenu,
}: {
  selectMenu: MessageComponentSelectMenu | MessageComponentEntitySelect;
}) {
  return (
    <div
      className={clsx(
        "discord-select-menu discord-select-menu-hoverable",
        selectMenu.disabled && "discord-select-menu-disabled",
      )}
    >
      <span className="discord-select-menu-placeholder">
        {selectMenu.placeholder || "Make a selection"}
      </span>
      <svg
        className="discord-select-menu-icon"
        aria-hidden="true"
        role="img"
        width="24"
        height="24"
        viewBox="0 0 24 24"
      >
        <path
          fill="currentColor"
          d="M16.59 8.59003L12 13.17L7.41 8.59003L6 10L12 16L18 10L16.59 8.59003Z"
        ></path>
      </svg>
    </div>
  );
}

function PreviewActionRow({ row }: { row: MessageComponentActionRow }) {
  return (
    <div className="discord-action-row">
      {row.components.map((component) =>
        component.type === 2 ? (
          <PreviewButton key={component.id} button={component} />
        ) : component.type === 25 ? (
          <PreviewOverflowMenu key={component.id} menu={component} />
        ) : (
          <PreviewSelectMenu key={component.id} selectMenu={component} />
        ),
      )}
    </div>
  );
}

/** Blurs its content until it is clicked, the way Discord hides a spoiler. */
function Spoiler({
  spoiler,
  children,
}: {
  spoiler?: boolean;
  children: ReactNode;
}) {
  const [revealed, setRevealed] = useState(false);

  // Unmarking forgets the reveal, so marking it again hides it.
  useEffect(() => {
    if (!spoiler) setRevealed(false);
  }, [spoiler]);

  if (!spoiler || revealed) return <>{children}</>;

  return (
    <button
      type="button"
      className="discord-component-spoiler"
      aria-label="Reveal spoiler"
      onClick={() => setRevealed(true)}
    >
      {children}
      <span className="discord-component-spoiler-label">Spoiler</span>
    </button>
  );
}

export function Markup({ content }: { content: string }) {
  return (
    <div
      className="discord-message-markup"
      dangerouslySetInnerHTML={{ __html: toHTML(content, {}) }}
    />
  );
}

function PreviewThumbnail({
  thumbnail,
}: {
  thumbnail: MessageComponentThumbnail;
}) {
  const src = usePreviewUrl(thumbnail.media.url);
  if (!src) return null;

  return (
    <Spoiler spoiler={thumbnail.spoiler}>
      <img
        src={src}
        alt={thumbnail.description ?? ""}
        className="discord-component-thumbnail"
        data-size={thumbnail.size ?? 0}
      />
    </Spoiler>
  );
}

function PreviewSection({ section }: { section: MessageComponentSection }) {
  return (
    <div className="discord-component-section">
      <div className="discord-component-section-content">
        {section.components.map((component) => (
          <Markup key={component.id} content={component.content} />
        ))}
      </div>
      {/* The editor leaves the accessory out while it is being picked. */}
      {section.accessory && (
        <div className="discord-component-section-accessory">
          {section.accessory.type === 11 ? (
            <PreviewThumbnail thumbnail={section.accessory} />
          ) : section.accessory.type === 25 ? (
            <PreviewOverflowMenu menu={section.accessory} />
          ) : (
            <PreviewButton button={section.accessory} />
          )}
        </div>
      )}
    </div>
  );
}

/** How many columns fill evenly, so a row is never left half empty. */
function galleryColumns(count: number): number {
  if (count === 1) return 1;
  if (count === 2 || count === 4) return 2;
  return 3;
}

/**
 * A simplified gallery: Discord sizes items by their count and aspect ratio,
 * this lays them out in an even grid of up to three columns.
 */
function PreviewMediaGallery({
  gallery,
}: {
  gallery: MessageComponentMediaGallery;
}) {
  const attachments = useContext(PreviewAttachmentsContext);
  const items = gallery.items
    .map((item) => ({
      item,
      src: resolvePreviewUrl(attachments, item.media.url),
    }))
    .filter((entry) => entry.src);
  if (!items.length) return null;

  return (
    <div
      className={clsx(
        "discord-component-gallery",
        items.length === 1 && "discord-component-gallery-single",
      )}
      style={{
        gridTemplateColumns: `repeat(${galleryColumns(items.length)}, 1fr)`,
      }}
    >
      {items.map(({ item, src }) => (
        <Spoiler key={item.id} spoiler={item.spoiler}>
          <img
            src={src}
            alt={item.description ?? ""}
            className="discord-component-gallery-item"
          />
        </Spoiler>
      ))}
    </div>
  );
}

function fileName(media: UnfurledMediaItem): string {
  const names = attachmentNames(media.url);
  if (names) return names[1] || "file";

  try {
    const path = new URL(media.url).pathname;
    return decodeURIComponent(path.slice(path.lastIndexOf("/") + 1)) || "file";
  } catch {
    return media.url || "file";
  }
}

function FileRow({ name, size }: { name: string; size?: number }) {
  return (
    <div className="discord-component-file">
      <svg width="20" height="20" viewBox="0 0 24 24" aria-hidden="true">
        <path
          fill="currentColor"
          d="M13 2H6C4.9 2 4 2.9 4 4V20C4 21.1 4.9 22 6 22H18C19.1 22 20 21.1 20 20V9L13 2ZM13 10V3.5L18.5 10H13Z"
        ></path>
      </svg>
      <span>{name}</span>
      {size !== undefined && (
        <span className="discord-component-file-size">
          {formatFileSize(size)}
        </span>
      )}
    </div>
  );
}

function PreviewFile({ file }: { file: MessageComponentFile }) {
  const attachment = findAttachment(
    useContext(PreviewAttachmentsContext),
    file.file.url,
  );

  return (
    <Spoiler spoiler={file.spoiler}>
      <FileRow
        name={attachment?.name ?? fileName(file.file)}
        size={attachment?.size}
      />
    </Spoiler>
  );
}

/**
 * The attachments Discord shows between the body of a message that isn't using Components V2 and
 * its embeds, which leaves out the ones an embed has taken for its images.
 */
export function PreviewAttachments({ embeds }: { embeds: MessageEmbed[] }) {
  const attachments = useContext(PreviewAttachmentsContext);

  const used = new Set<MessageAttachment | undefined>();
  for (const embed of embeds) {
    for (const url of embedImageUrls(embed)) {
      used.add(findAttachment(attachments, url));
    }
  }

  const shown = attachments.filter((a) => !used.has(a));
  if (!shown.length) return null;

  return (
    <div className="discord-attachments">
      {shown.map((attachment) =>
        isInlineImage(attachment.data_url) ? (
          // Discord blurs an image whose file name marks it as a spoiler. Other files show as they are.
          <Spoiler key={attachment.id} spoiler={isSpoilerName(attachment.name)}>
            <img
              src={attachment.data_url}
              alt={attachment.name}
              className="discord-attachment-image"
            />
          </Spoiler>
        ) : (
          <FileRow
            key={attachment.id}
            name={attachment.name}
            size={attachment.size}
          />
        ),
      )}
    </div>
  );
}

function PreviewSeparator({
  separator,
}: {
  separator: MessageComponentSeparator;
}) {
  return (
    <div
      className={clsx(
        "discord-component-separator",
        separator.spacing === 2 && "discord-component-separator-large",
      )}
    >
      {separator.divider && <div className="discord-component-divider" />}
    </div>
  );
}

function PreviewContainer({
  container,
}: {
  container: MessageComponentContainer;
}) {
  // The card stays crisp and its contents are what a spoiler hides.
  return (
    <div
      className="discord-component-container"
      style={
        container.accent_color !== undefined
          ? {
              borderLeftColor: colorIntToHex(container.accent_color),
              borderLeftWidth: 4,
            }
          : undefined
      }
    >
      <Spoiler spoiler={container.spoiler}>
        <PreviewComponents components={container.components} />
      </Spoiler>
    </div>
  );
}

function PreviewCollapsibleItem({
  item,
}: {
  item: MessageComponentCollapsibleItem;
}) {
  const [open, setOpen] = useState(item.expanded ?? false);

  return (
    <div className="discord-component-collapsible-item">
      <button
        type="button"
        className="discord-component-collapsible-header"
        aria-expanded={open}
        onClick={() => setOpen(!open)}
      >
        <div className="discord-component-collapsible-text">
          <div className="discord-component-collapsible-label">
            {item.label}
          </div>
          {item.description && (
            <div className="discord-component-collapsible-description">
              {item.description}
            </div>
          )}
        </div>
        <ChevronDownIcon
          className={clsx(
            "discord-component-collapsible-chevron",
            open && "discord-component-collapsible-chevron-open",
          )}
          aria-hidden="true"
        />
      </button>
      {open && (
        <div className="discord-component-collapsible-content">
          <PreviewComponents components={item.components} />
        </div>
      )}
    </div>
  );
}

function PreviewCollapsible({
  collapsible,
}: {
  collapsible: MessageComponentCollapsible;
}) {
  return (
    <div className="discord-component-collapsible">
      {collapsible.items.map((item) => (
        // A new key when Open by Default changes starts the item over in its new state.
        <PreviewCollapsibleItem
          key={`${item.id}:${!!item.expanded}`}
          item={item}
        />
      ))}
    </div>
  );
}

function PreviewComponent({ component }: { component: MessageComponent }) {
  switch (component.type) {
    case 1:
      return <PreviewActionRow row={component} />;
    case 9:
      return <PreviewSection section={component} />;
    case 10:
      return <Markup content={component.content} />;
    case 11:
      return <PreviewThumbnail thumbnail={component} />;
    case 12:
      return <PreviewMediaGallery gallery={component} />;
    case 13:
      return <PreviewFile file={component} />;
    case 14:
      return <PreviewSeparator separator={component} />;
    case 17:
      return <PreviewContainer container={component} />;
    case 24:
      return <PreviewCollapsible collapsible={component} />;
    default:
      return null;
  }
}

export default function PreviewComponents({
  components,
}: {
  components: MessageComponent[];
}) {
  return (
    <div className="discord-components">
      {components.map((component) => (
        <PreviewComponent key={component.id} component={component} />
      ))}
    </div>
  );
}
