import { z } from "zod";
import { getUniqueId } from "../util";

export const COMPONENTS_V2_FLAG = 1 << 15;
/** Sends the message without push or desktop notifications, like typing @silent. */
export const SUPPRESS_NOTIFICATIONS_FLAG = 1 << 12;
/** Hides the embeds of the message, including the link previews Discord adds itself. */
export const SUPPRESS_EMBEDS_FLAG = 1 << 2;

const VARIABLE_RE = /\{\{[^}]+\}\}/;
const ATTACHMENT_RE = /^attachment:\/\/.+/;

const HOSTNAME_RE = /\.[a-zA-Z]{2,}$/;
const urlRefinement: [(v: string) => boolean, string] = [
  (v) => {
    if (v.match(VARIABLE_RE)) return true;
    if (v.match(ATTACHMENT_RE)) return true;
    try {
      const url = new URL(v);
      return !!url.hostname.match(HOSTNAME_RE);
    } catch (_e) {
      return false;
    }
  },
  "Invalid URL",
];

// Discord only takes files sent with the message here, not links.
const attachmentRefinement: [
  (v: string) => boolean,
  (v: string) => { message: string },
] = [
  (v) => !!v.match(VARIABLE_RE) || !!v.match(ATTACHMENT_RE),
  (v) => ({
    message: v
      ? "Attach a file instead. Discord doesn't accept links here."
      : "Attach a file.",
  }),
];

const _IMAGE_PATH_RE = /\.(png|jpg|jpeg|webp|gif)$/;
const imageUrlRefinement: [(v: string) => boolean, string] = [
  (v) => {
    if (v.match(VARIABLE_RE)) return true;

    try {
      const url = new URL(v);
      return !!url.hostname.match(HOSTNAME_RE); // && !!url.pathname.match(IMAGE_PATH_RE) TODO: make better image url regex
    } catch {
      return false;
    }
  },
  "Invalid image URL",
];

export const uniqueIdSchema = z.number();

export type UniqueId = z.infer<typeof uniqueIdSchema>;

export const embedFooterTextSchema = z.optional(z.string().max(2048));

export type EmbedFooterText = z.infer<typeof embedFooterTextSchema>;

export const embedFooterIconUrlSchema = z.optional(
  z.string().refine(...imageUrlRefinement),
);

export type EmbedFooterIconUrl = z.infer<typeof embedFooterIconUrlSchema>;

export const embedFooterSchema = z.optional(
  z.object({
    text: embedFooterTextSchema,
    icon_url: embedFooterIconUrlSchema,
  }),
);

export type EmbedFooter = z.infer<typeof embedFooterSchema>;

export const embedImageUrlSchema = z.optional(
  z.string().refine(...urlRefinement),
);

export type EmbedImageUrl = z.infer<typeof embedImageUrlSchema>;

export const embedImageSchema = z.optional(
  z.object({
    url: embedImageUrlSchema,
  }),
);

export type EmbedImage = z.infer<typeof embedImageSchema>;

export const embedThumbnailUrlSchema = z.optional(
  z.string().refine(...urlRefinement),
);

export type EmbedThumbnailUrl = z.infer<typeof embedThumbnailUrlSchema>;

export const embedThumbnailSchema = z.optional(
  z.object({
    url: embedThumbnailUrlSchema,
  }),
);

export type EmbedThumbnail = z.infer<typeof embedThumbnailSchema>;

export const embedAuthorNameSchema = z.string().min(1).max(256);

export type EmbedAuthorName = z.infer<typeof embedAuthorNameSchema>;

export const embedAuthorUrlSchema = z.optional(
  z.string().refine(...urlRefinement),
);

export type EmbedAuthorUrl = z.infer<typeof embedAuthorUrlSchema>;

export const embedAuthorIconUrlSchema = z.optional(
  z.string().refine(...imageUrlRefinement),
);

export type EmbedAuthorIconUrl = z.infer<typeof embedAuthorIconUrlSchema>;

export const embedAuthorSchema = z.optional(
  z.object({
    name: embedAuthorNameSchema,
    url: embedAuthorUrlSchema,
    icon_url: embedAuthorIconUrlSchema,
  }),
);

export type EmbedAuthor = z.infer<typeof embedAuthorSchema>;

export const embedProviderNameSchema = z.string().min(1).max(256);

export type EmbedProviderName = z.infer<typeof embedProviderNameSchema>;

export const embedProviderUrlSchema = z.optional(
  z.string().refine(...urlRefinement),
);

export type EmbedProviderUrl = z.infer<typeof embedProviderUrlSchema>;

export const embedProviderSchema = z.optional(
  z.object({
    name: embedProviderNameSchema,
    url: embedProviderUrlSchema,
  }),
);

export type EmbedProvider = z.infer<typeof embedProviderSchema>;

export const embedFieldNameSchema = z.string().min(1).max(256);

export type EmbedFieldName = z.infer<typeof embedFieldNameSchema>;

export const embedFieldValueSchema = z.string().min(1).max(1024);

export type EmbedFieldValue = z.infer<typeof embedFieldValueSchema>;

export const embedFieldInlineSchma = z.optional(z.boolean());

export type EmbedFieldInline = z.infer<typeof embedFieldInlineSchma>;

export const embedFieldSchema = z.object({
  id: uniqueIdSchema.default(() => getUniqueId()),
  name: embedFieldNameSchema,
  value: embedFieldValueSchema,
  inline: embedFieldInlineSchma,
});

export type EmbedField = z.infer<typeof embedFieldSchema>;

export const embedTitleSchema = z.optional(z.string().max(256));

export type EmbedTitle = z.infer<typeof embedTitleSchema>;

export const embedDescriptionSchema = z.optional(z.string().max(4096));

export type EmbedDescription = z.infer<typeof embedDescriptionSchema>;

export const embedUrlSchema = z.optional(z.string().refine(...urlRefinement));

export type EmbedUrl = z.infer<typeof embedUrlSchema>;

const rfc3339Regex =
  /^(\d{4})-(\d{2})-(\d{2})T(\d{2}):(\d{2}):(\d{2})(?:\.\d+)?(?:Z|[+-](\d{2}):(\d{2}))$/;

/**
 * Whether the server can parse `value` as a timestamp: RFC 3339, the subset of ISO 8601 with
 * seconds and a Z or ±hh:mm offset, and a date that exists. zod's datetime() only checks the
 * shape, so it lets through "+0200" and the 45th of a month, which the server rejects.
 */
export function isRfc3339(value: string): boolean {
  const match = rfc3339Regex.exec(value);
  if (!match) return false;

  const [year, month, day, hour, minute, second, offsetHour, offsetMinute] =
    match.slice(1).map((v) => (v === undefined ? 0 : Number(v)));
  const daysInMonth = new Date(Date.UTC(year, month, 0)).getUTCDate();

  return (
    month >= 1 &&
    month <= 12 &&
    day >= 1 &&
    day <= daysInMonth &&
    hour < 24 &&
    minute < 60 &&
    second < 60 &&
    offsetHour < 24 &&
    offsetMinute < 60
  );
}

export const embedTimestampSchema = z.optional(
  z.string().refine(isRfc3339, "Must be a valid date"),
);

export type EmbedTimestamp = z.infer<typeof embedTimestampSchema>;

/** Shows the time the message is sent in the embed footer, instead of a fixed timestamp. */
export const embedTimestampNowSchema = z.optional(z.boolean());

export const embedColor = z.optional(z.number().max(16777215));

export type EmbedColor = z.infer<typeof embedColor>;

export const embedSchema = z
  .object({
    id: uniqueIdSchema.default(() => getUniqueId()),
    title: embedTitleSchema,
    description: embedDescriptionSchema,
    url: embedUrlSchema,
    timestamp: embedTimestampSchema,
    timestamp_now: embedTimestampNowSchema,
    color: embedColor,
    footer: embedFooterSchema,
    author: embedAuthorSchema,
    provider: embedProviderSchema,
    image: embedImageSchema,
    thumbnail: embedThumbnailSchema,
    fields: z.array(embedFieldSchema).max(25).default([]),
  })
  .superRefine((data, ctx) => {
    if (
      !data.description &&
      !data.title &&
      !data.author &&
      !data.provider &&
      !data.footer &&
      !data.fields.length &&
      !data.image &&
      !data.thumbnail
    ) {
      ctx.addIssue({
        code: z.ZodIssueCode.custom,
        path: ["description"],
        message: "Description is required when no other fields are set",
      });
    }
  });

export type MessageEmbed = z.infer<typeof embedSchema>;

/** How much text Discord allows across all embeds of a message. */
export const EMBEDS_TEXT_LIMIT = 6000;

/** The text of an embed that counts towards `EMBEDS_TEXT_LIMIT`. */
export function embedTextLength(
  embed: Pick<MessageEmbed, "title" | "description" | "footer" | "author">,
  fields: { name: string; value: string }[],
): number {
  return (
    (embed.title?.length ?? 0) +
    (embed.description?.length ?? 0) +
    (embed.footer?.text?.length ?? 0) +
    (embed.author?.name.length ?? 0) +
    fields.reduce((sum, f) => sum + f.name.length + f.value.length, 0)
  );
}

export const emojiSchema = z
  .object({
    id: z.optional(z.string()),
    name: z.string(),
    animated: z.boolean(),
  })
  .refine(
    (val) => val.id || val.name,
    "Emoji must have either an id or a name",
  );

export type Emoji = z.infer<typeof emojiSchema>;

export const unfurledMediaItemSchema = z.object({
  url: z.string().refine(...urlRefinement),
});

export type UnfurledMediaItem = z.infer<typeof unfurledMediaItemSchema>;

export const componentButtonStyleSchema = z
  .literal(1)
  .or(z.literal(2))
  .or(z.literal(3))
  .or(z.literal(4))
  .or(z.literal(5));

export type MessageComponentButtonStyle = z.infer<
  typeof componentButtonStyleSchema
>;

export const componentButtonLabelSchema = z.string().max(80);

export const componentButtonSchema = z
  .object({
    id: uniqueIdSchema.default(() => getUniqueId()),
    type: z.literal(2),
    style: z.literal(1).or(z.literal(2)).or(z.literal(3)).or(z.literal(4)),
    label: componentButtonLabelSchema,
    emoji: z.optional(z.nullable(emojiSchema)),
    disabled: z.optional(z.boolean()),
    action_set_id: z.string().default(() => getUniqueId().toString()),
  })
  .or(
    z.object({
      id: uniqueIdSchema.default(() => getUniqueId()),
      type: z.literal(2),
      style: z.literal(5),
      label: componentButtonLabelSchema,
      emoji: z.optional(z.nullable(emojiSchema)),
      url: z.string().refine(...urlRefinement),
      disabled: z.optional(z.boolean()),
      action_set_id: z.string().default(() => getUniqueId().toString()),
    }),
  )
  .superRefine((data, ctx) => {
    if (!data.emoji && !data.label) {
      ctx.addIssue({
        code: z.ZodIssueCode.custom,
        path: ["label"],
        message: "Label is required when no emoji is set",
      });
    }
  });

export type MessageComponentButton = z.infer<typeof componentButtonSchema>;

export const componentSelectMenuOptionSchema = z.object({
  id: uniqueIdSchema.default(() => getUniqueId()),
  label: z.string().min(1).max(100),
  description: z.optional(z.string().min(1).max(100)),
  emoji: z.optional(z.nullable(emojiSchema)),
  action_set_id: z.string().default(() => getUniqueId().toString()),
});

export type MessageComponentSelectMenuOption = z.infer<
  typeof componentSelectMenuOptionSchema
>;

export const componentSelectMenuSchema = z.object({
  id: uniqueIdSchema.default(() => getUniqueId()),
  type: z.literal(3),
  placeholder: z.optional(z.string().max(150)),
  disabled: z.optional(z.boolean()),
  reset_selection: z.optional(z.boolean()),
  options: z.array(componentSelectMenuOptionSchema).min(1).max(25),
});

export type MessageComponentSelectMenu = z.infer<
  typeof componentSelectMenuSchema
>;

/** The select menus that pick users (5), roles (6), both (7) or channels (8). */
export const entitySelectTypeSchema = z
  .literal(5)
  .or(z.literal(6))
  .or(z.literal(7))
  .or(z.literal(8));

export type EntitySelectType = z.infer<typeof entitySelectTypeSchema>;

export const componentEntitySelectSchema = z
  .object({
    id: uniqueIdSchema.default(() => getUniqueId()),
    type: entitySelectTypeSchema,
    placeholder: z.optional(z.string().max(150)),
    disabled: z.optional(z.boolean()),
    reset_selection: z.optional(z.boolean()),
    min_values: z.optional(z.number().int().min(0).max(25)),
    max_values: z.optional(z.number().int().min(1).max(25)),
    action_set_id: z.string().default(() => getUniqueId().toString()),
  })
  .superRefine((data, ctx) => {
    // Discord takes one pick at most unless max_values says otherwise.
    if ((data.min_values ?? 0) > (data.max_values ?? 1)) {
      ctx.addIssue({
        code: z.ZodIssueCode.custom,
        path: ["min_values"],
        message: "Min choices can't be more than max choices",
      });
    }
  });

export type MessageComponentEntitySelect = z.infer<
  typeof componentEntitySelectSchema
>;

/** Default (1), danger (2) or link (3). */
export const menuItemStyleSchema = z.union([
  z.literal(1),
  z.literal(2),
  z.literal(3),
]);

export type MenuItemStyle = z.infer<typeof menuItemStyleSchema>;

export const componentMenuItemSchema = z
  .object({
    id: uniqueIdSchema.default(() => getUniqueId()),
    type: z.literal(26),
    style: menuItemStyleSchema,
    label: componentButtonLabelSchema.min(1),
    description: z.optional(z.string().max(100)),
    emoji: z.optional(z.nullable(emojiSchema)),
    url: z.optional(
      z
        .string()
        .max(512)
        .refine(...urlRefinement),
    ),
    disabled: z.optional(z.boolean()),
    action_set_id: z.string().default(() => getUniqueId().toString()),
  })
  .superRefine((data, ctx) => {
    if (data.style === 3 && !data.url) {
      ctx.addIssue({
        code: z.ZodIssueCode.custom,
        path: ["url"],
        message: "A Direct Link item needs a URL",
      });
    }
  });

export type MessageComponentMenuItem = z.infer<typeof componentMenuItemSchema>;

/** How many items Discord allows in an overflow menu, across all its groups. */
export const OVERFLOW_MENU_ITEMS_LIMIT = 8;

export const componentMenuGroupSchema = z.object({
  id: uniqueIdSchema.default(() => getUniqueId()),
  label: z.optional(z.string().max(80)),
  // Limited by the items of the whole menu.
  components: z.array(componentMenuItemSchema).min(1),
});

export type MessageComponentMenuGroup = z.infer<
  typeof componentMenuGroupSchema
>;

export const componentOverflowMenuSchema = z
  .object({
    id: uniqueIdSchema.default(() => getUniqueId()),
    type: z.literal(25),
    // Each group has an item, so the limit on items limits the groups too.
    groups: z.array(componentMenuGroupSchema).min(1),
  })
  .superRefine((data, ctx) => {
    const items = data.groups.reduce((n, g) => n + g.components.length, 0);
    if (items > OVERFLOW_MENU_ITEMS_LIMIT) {
      ctx.addIssue({
        code: z.ZodIssueCode.custom,
        path: ["groups"],
        message: `An overflow menu can have at most ${OVERFLOW_MENU_ITEMS_LIMIT} items`,
      });
    }
  });

export type MessageComponentOverflowMenu = z.infer<
  typeof componentOverflowMenuSchema
>;

export const componentActionRowSchema = z
  .object({
    id: uniqueIdSchema.default(() => getUniqueId()),
    type: z.literal(1),
    components: z
      .array(
        z.union([
          componentButtonSchema,
          componentSelectMenuSchema,
          componentEntitySelectSchema,
          componentOverflowMenuSchema,
        ]),
      )
      .min(1)
      .max(5),
  })
  .superRefine((data, ctx) => {
    const hasMenu = data.components.some((c) => c.type === 25);
    const hasSelect = data.components.some(
      (c) => c.type !== 2 && c.type !== 25,
    );
    if (hasMenu && hasSelect) {
      ctx.addIssue({
        code: z.ZodIssueCode.custom,
        path: ["components"],
        message: "An overflow menu can't share a row with a select menu",
      });
    }
  });

export type MessageComponentActionRow = z.infer<
  typeof componentActionRowSchema
>;

export const componentTextDisplaySchema = z.object({
  id: uniqueIdSchema.default(() => getUniqueId()),
  type: z.literal(10),
  content: z.string().min(1),
});

export type MessageComponentTextDisplay = z.infer<
  typeof componentTextDisplaySchema
>;

/** Large (0) and medium (2) shrink a size when the message has less room. */
export const thumbnailSizeSchema = z.union([
  z.literal(0),
  z.literal(1),
  z.literal(2),
  z.literal(3),
  z.literal(4),
]);

export type ThumbnailSize = z.infer<typeof thumbnailSizeSchema>;

export const componentThumbnailSchema = z.object({
  id: uniqueIdSchema.default(() => getUniqueId()),
  type: z.literal(11),
  media: unfurledMediaItemSchema,
  description: z.optional(z.string().max(1024)),
  spoiler: z.optional(z.boolean()),
  size: z.optional(thumbnailSizeSchema),
});

export type MessageComponentThumbnail = z.infer<
  typeof componentThumbnailSchema
>;

export const componentAccessorySchema = z.union([
  componentThumbnailSchema,
  componentButtonSchema,
  componentOverflowMenuSchema,
]);

export type MessageComponentAccessory = z.infer<
  typeof componentAccessorySchema
>;

export const componentSectionSchema = z.object({
  id: uniqueIdSchema.default(() => getUniqueId()),
  type: z.literal(9),
  components: z.array(componentTextDisplaySchema).min(1).max(3),
  accessory: componentAccessorySchema,
});

export type MessageComponentSection = z.infer<typeof componentSectionSchema>;

export const componentMediaGalleryItemSchema = z.object({
  id: uniqueIdSchema.default(() => getUniqueId()),
  media: unfurledMediaItemSchema,
  description: z.optional(z.string().max(1024)),
  spoiler: z.optional(z.boolean()),
});

export type MessageComponentMediaGalleryItem = z.infer<
  typeof componentMediaGalleryItemSchema
>;

export const componentMediaGallerySchema = z.object({
  id: uniqueIdSchema.default(() => getUniqueId()),
  type: z.literal(12),
  items: z.array(componentMediaGalleryItemSchema).min(1).max(10),
});

export type MessageComponentMediaGallery = z.infer<
  typeof componentMediaGallerySchema
>;

export const componentFileSchema = z.object({
  id: uniqueIdSchema.default(() => getUniqueId()),
  type: z.literal(13),
  file: z.object({
    url: z.string().refine(...attachmentRefinement),
  }),
  spoiler: z.optional(z.boolean()),
});

export type MessageComponentFile = z.infer<typeof componentFileSchema>;

export const componentSeparatorSchema = z.object({
  id: uniqueIdSchema.default(() => getUniqueId()),
  type: z.literal(14),
  divider: z.boolean().default(true),
  spacing: z.union([z.literal(1), z.literal(2)]).default(1),
});

export type MessageComponentSeparator = z.infer<
  typeof componentSeparatorSchema
>;

/** What a collapsible item holds: what a container holds, except another collapsible. */
export const componentCollapsibleSubComponentSchema = z.union([
  componentActionRowSchema,
  componentTextDisplaySchema,
  componentSectionSchema,
  componentMediaGallerySchema,
  componentSeparatorSchema,
  componentFileSchema,
]);

export type MessageComponentCollapsibleSubComponent = z.infer<
  typeof componentCollapsibleSubComponentSchema
>;

export const componentCollapsibleItemSchema = z.object({
  id: uniqueIdSchema.default(() => getUniqueId()),
  label: z.string().min(1).max(100),
  description: z.optional(z.string().max(100)),
  expanded: z.optional(z.boolean()),
  components: z.array(componentCollapsibleSubComponentSchema).min(1).max(10),
});

export type MessageComponentCollapsibleItem = z.infer<
  typeof componentCollapsibleItemSchema
>;

export const componentCollapsibleSchema = z.object({
  id: uniqueIdSchema.default(() => getUniqueId()),
  type: z.literal(24),
  items: z.array(componentCollapsibleItemSchema).min(1).max(10),
});

export type MessageComponentCollapsible = z.infer<
  typeof componentCollapsibleSchema
>;

export const componentContainerSubComponentSchema = z.union([
  componentActionRowSchema,
  componentTextDisplaySchema,
  componentSectionSchema,
  componentMediaGallerySchema,
  componentSeparatorSchema,
  componentFileSchema,
  componentCollapsibleSchema,
]);

export type MessageComponentContainerSubComponent = z.infer<
  typeof componentContainerSubComponentSchema
>;

export const componentContainerSchema = z.object({
  id: uniqueIdSchema.default(() => getUniqueId()),
  type: z.literal(17),
  components: z.array(componentContainerSubComponentSchema).min(1).max(10),
  accent_color: embedColor,
  spoiler: z.optional(z.boolean()),
});

export type MessageComponentContainer = z.infer<
  typeof componentContainerSchema
>;

export const componentSchema = z.union([
  componentActionRowSchema,
  componentButtonSchema,
  componentSelectMenuSchema,
  componentEntitySelectSchema,
  componentSectionSchema,
  componentTextDisplaySchema,
  componentThumbnailSchema,
  componentMediaGallerySchema,
  componentFileSchema,
  componentSeparatorSchema,
  componentContainerSchema,
  componentCollapsibleSchema,
  componentOverflowMenuSchema,
]);

export type MessageComponent = z.infer<typeof componentSchema>;

export const messageContentSchema = z.string().max(2000);

export type MessageContent = z.infer<typeof messageContentSchema>;

export const webhookUsernameSchema = z.optional(
  z
    .string()
    .max(80)
    .refine(
      (val) =>
        !val.toLowerCase().includes("clyde") &&
        !val.toLowerCase().includes("discord"),
      "Username can't contain 'clyde' or 'discord'",
    )
    .refine(
      (val) => val.toLowerCase() !== "everyone" && val.toLowerCase() !== "here",
      "Username can't be 'everyone'  or 'here'",
    ),
);

export type WebhookUsername = z.infer<typeof webhookUsernameSchema>;

export const webhookAvatarUrlSchema = z.optional(
  z.string().refine(...imageUrlRefinement),
);

export type WebhookAvatarUrl = z.infer<typeof webhookAvatarUrlSchema>;

export const messageTtsSchema = z.boolean();

export type MessageTts = z.infer<typeof messageTtsSchema>;

export const mentionTypeSchema = z.enum(["users", "roles", "everyone"]);

export const messageAllowedMentionsSchema = z.optional(
  z.object({
    parse: z.array(mentionTypeSchema),
    roles: z.array(z.string()),
    users: z.array(z.string()),
    replied_user: z.boolean(),
  }),
);

export const messageThreadName = z.optional(z.string().max(100));

/** How much text Discord allows across all text displays of a message. */
const TEXT_DISPLAYS_TEXT_LIMIT = 4000;

/** How many action rows Discord allows in a message without components v2. */
export const ACTION_ROWS_LIMIT = 5;

/** How many components Discord allows in a components v2 message, nested ones included. */
export const COMPONENTS_V2_LIMIT = 40;

/** A component anywhere in a message, the items of overflow menus included. */
export type AnyMessageComponent = MessageComponent | MessageComponentMenuItem;

/**
 * Every component directly under the component: the components of an action row, section or
 * container, the accessory of a section, the components of each collapsible item, and the items
 * of an overflow menu.
 */
export function childComponents(
  component: AnyMessageComponent,
): AnyMessageComponent[] {
  const children: AnyMessageComponent[] =
    "components" in component ? [...component.components] : [];
  if ("accessory" in component && component.accessory) {
    children.push(component.accessory);
  }
  if (component.type === 24) {
    for (const item of component.items) children.push(...item.components);
  }
  if (component.type === 25) {
    for (const group of component.groups) children.push(...group.components);
  }
  return children;
}

/**
 * All components, nested ones and accessories included, as Discord counts them. The items of a
 * collapsible don't count, only what's in them. The items of an overflow menu do.
 */
function componentCount(components: AnyMessageComponent[]): number {
  return components.reduce(
    (count, component) =>
      count + 1 + componentCount(childComponents(component)),
    0,
  );
}

/** Every text display in the components, with the path to it. */
function textDisplays(
  components: MessageComponent[],
  path: (string | number)[],
): { content: string; path: (string | number)[] }[] {
  return components.flatMap((component, i) => {
    if (component.type === 10) {
      return [{ content: component.content, path: [...path, i] }];
    }
    if ("components" in component) {
      return textDisplays(component.components, [...path, i, "components"]);
    }
    if (component.type === 24) {
      return component.items.flatMap((item, j) =>
        textDisplays(item.components, [...path, i, "items", j, "components"]),
      );
    }
    return [];
  });
}

/** Discord's limits on a poll. */
export const POLL_QUESTION_LIMIT = 300;
export const POLL_ANSWER_LIMIT = 55;
export const POLL_ANSWERS_LIMIT = 10;
/** How long Discord lets a poll stay open, in hours: 32 days. */
export const POLL_MAX_DURATION = 768;
/** What Discord uses for a poll without a duration. */
export const POLL_DEFAULT_DURATION = 24;

export const pollAnswerSchema = z.object({
  poll_media: z.object({
    text: z.string().min(1).max(POLL_ANSWER_LIMIT),
    emoji: z.optional(emojiSchema),
  }),
});

export type PollAnswer = z.infer<typeof pollAnswerSchema>;

export const pollSchema = z.object({
  // Discord only takes text for the question, no emoji.
  question: z.object({
    text: z.string().min(1).max(POLL_QUESTION_LIMIT),
  }),
  answers: z.array(pollAnswerSchema).min(1).max(POLL_ANSWERS_LIMIT),
  /** In hours. */
  duration: z.number().int().min(1).max(POLL_MAX_DURATION),
  allow_multiselect: z.boolean(),
});

export type Poll = z.infer<typeof pollSchema>;

/**
 * The engine that fills in variables. "expr" is `{user.mention}`, leaving it out is the legacy
 * Go templates like `{{ .Interaction.User.Mention }}`.
 */
export const variablesSchema = z.literal("expr").optional();

const messageFieldsSchema = z.object({
  content: messageContentSchema.default(""),
  username: webhookUsernameSchema,
  avatar_url: webhookAvatarUrlSchema,
  tts: messageTtsSchema.default(false),
  embeds: z.array(embedSchema).max(10).default([]),
  allowed_mentions: messageAllowedMentionsSchema,
  components: z.array(componentSchema).default([]),
  poll: z.optional(pollSchema),
  thread_name: messageThreadName,
  flags: z.number().optional(),
  variables: variablesSchema,
});

/** Discord's rules for a message as a whole, beyond those of its fields. */
function refineMessage(
  data: Pick<
    z.infer<typeof messageFieldsSchema>,
    "content" | "embeds" | "components" | "poll" | "flags"
  >,
  ctx: z.RefinementCtx,
) {
  const flags = data.flags ?? 0;
  if (flags & COMPONENTS_V2_FLAG) {
    if (data.components.length === 0) {
      ctx.addIssue({
        code: z.ZodIssueCode.custom,
        path: ["components"],
        message: "Components are required when components v2 is enabled",
      });
    }

    if (data.poll) {
      ctx.addIssue({
        code: z.ZodIssueCode.custom,
        path: ["poll"],
        message: "A message can't have a poll when components v2 is enabled",
      });
    }

    const count = componentCount(data.components);
    if (count > COMPONENTS_V2_LIMIT) {
      ctx.addIssue({
        code: z.ZodIssueCode.custom,
        path: ["components"],
        message: `A message can't have more than ${COMPONENTS_V2_LIMIT} components, nested ones included (currently ${count})`,
      });
    }

    const displays = textDisplays(data.components, ["components"]);
    const length = displays.reduce((sum, d) => sum + d.content.length, 0);
    if (length > TEXT_DISPLAYS_TEXT_LIMIT) {
      // On every text display, as any of them can be shortened to fix it.
      for (const display of displays) {
        ctx.addIssue({
          code: z.ZodIssueCode.custom,
          path: [...display.path, "content"],
          message: `All text displays together can't have more than ${TEXT_DISPLAYS_TEXT_LIMIT} characters (currently ${length})`,
        });
      }
    }
  } else {
    // this currently doesn't take attachments into account
    if (
      !data.content &&
      !data.embeds.length &&
      !data.components.length &&
      !data.poll
    ) {
      ctx.addIssue({
        code: z.ZodIssueCode.custom,
        path: ["content"],
        message: "Content is required when no other fields are set",
      });
    }

    if (data.components.length > ACTION_ROWS_LIMIT) {
      ctx.addIssue({
        code: z.ZodIssueCode.custom,
        path: ["components"],
        message: `A message can't have more than ${ACTION_ROWS_LIMIT} action rows without components v2`,
      });
    }

    // Discord only documents overflow menus for components v2.
    data.components.forEach((row, i) => {
      if (row.type !== 1) return;
      row.components.forEach((c, j) => {
        if (c.type !== 25) return;
        ctx.addIssue({
          code: z.ZodIssueCode.custom,
          path: ["components", i, "components", j],
          message:
            "Overflow menus only work in Components V2 messages. Turn on Components V2 or remove the menu.",
        });
      });
    });

    const length = data.embeds.reduce(
      (sum, embed) => sum + embedTextLength(embed, embed.fields),
      0,
    );
    if (length > EMBEDS_TEXT_LIMIT) {
      ctx.addIssue({
        code: z.ZodIssueCode.custom,
        path: ["embeds"],
        message: `All embeds together can't have more than ${EMBEDS_TEXT_LIMIT} characters (currently ${length})`,
      });
    }
  }
}

/** What a message has that a response doesn't send. */
export const RESPONSE_MESSAGE_OMIT = {
  username: true,
  avatar_url: true,
  tts: true,
  thread_name: true,
  // The server doesn't take polls in responses.
  poll: true,
} as const;

/**
 * A message that an action responds with itself instead of naming a saved
 * message. It can only have link buttons, so it has no actions of its own.
 */
export const responseMessageSchema = messageFieldsSchema
  .omit(RESPONSE_MESSAGE_OMIT)
  .superRefine(refineMessage);

export type ResponseMessage = z.infer<typeof responseMessageSchema>;

// The fields shared by the actions that send to another channel.
const channelActionFields = {
  id: uniqueIdSchema.default(() => getUniqueId()),
  channel_id: z.string().min(1),
  allow_role_mentions: z.boolean().default(false),
  disable_default_response: z.boolean().default(false),
};

/**
 * The member a role action acts on. Without one it's whoever used the component,
 * command or form.
 */
export const actionUserRefSchema = z.object({
  source: z.enum(["invoker", "option", "form_field", "selected"]),
  /** The name of the command option or the key of the form field. */
  name: z.string().optional(),
});

export type ActionUserRef = z.infer<typeof actionUserRefSchema>;

export const ACTION_CONDITIONS_LIMIT = 10;
export const ACTION_CONDITION_ROLES_LIMIT = 25;
export const ACTION_CONDITION_TEXT_LIMIT = 2000;

/**
 * Something a Check Conditions action checks. Without a user, it checks
 * whoever used it.
 */
export const actionConditionSchema = z.union([
  z.object({
    type: z.literal("has_permissions"),
    user: actionUserRefSchema.optional(),
    permissions: z
      .string()
      .refine((p) => p !== "0", "Pick at least one permission"),
  }),
  z.object({
    type: z.literal("has_roles").or(z.literal("lacks_roles")),
    user: actionUserRefSchema.optional(),
    role_ids: z
      .array(z.string())
      .min(1, "Pick at least one role")
      .max(ACTION_CONDITION_ROLES_LIMIT),
  }),
  z.object({
    type: z.literal("not_self").or(z.literal("outranks")),
    user: actionUserRefSchema,
  }),
  z
    .object({
      type: z.literal("compare"),
      text: z.string().min(1).max(ACTION_CONDITION_TEXT_LIMIT),
      operator: z.enum(["equals", "not_equals", "contains"]),
      // The server leaves an empty value out.
      value: z.string().max(ACTION_CONDITION_TEXT_LIMIT).default(""),
    })
    .refine((c) => c.operator !== "contains" || c.value !== "", {
      // Every text contains an empty one, so the condition would always pass.
      message: "Enter the text to look for",
      path: ["value"],
    }),
]);

export type ActionCondition = z.infer<typeof actionConditionSchema>;

export const messageActionSchema = z
  .object({
    type: z.literal(1).or(z.literal(6)).or(z.literal(8)), // text response
    id: uniqueIdSchema.default(() => getUniqueId()),
    text: z.string().min(1).max(2000),
    public: z.boolean().default(false),
    allow_role_mentions: z.boolean().default(false),
  })
  .or(
    z.object({
      type: z.literal(5).or(z.literal(7)).or(z.literal(9)), // responses with a message of their own
      id: uniqueIdSchema.default(() => getUniqueId()),
      message: responseMessageSchema,
      public: z.boolean().default(false),
      allow_role_mentions: z.boolean().default(false),
    }),
  )
  .or(
    z.object({
      type: z.literal(5).or(z.literal(7)).or(z.literal(9)), // saved messages responses
      id: uniqueIdSchema.default(() => getUniqueId()),
      target_id: z.string().min(1),
      public: z.boolean().default(false),
      allow_role_mentions: z.boolean().default(false),
    }),
  )
  .or(
    z.object({
      type: z.literal(2).or(z.literal(3)).or(z.literal(4)), // toggle, add, remove role
      id: uniqueIdSchema.default(() => getUniqueId()),
      target_id: z.string().min(1),
      public: z.boolean().default(false),
      allow_role_mentions: z.boolean().default(false),
      disable_default_response: z.boolean().default(false),
      user: actionUserRefSchema.optional(),
    }),
  )
  .or(
    z.object({
      type: z.literal(11), // text message to another channel
      ...channelActionFields,
      text: z.string().min(1).max(2000),
    }),
  )
  .or(
    z.object({
      type: z.literal(12), // message of its own to another channel
      ...channelActionFields,
      message: responseMessageSchema,
    }),
  )
  .or(
    z.object({
      type: z.literal(12), // saved message to another channel
      ...channelActionFields,
      target_id: z.string().min(1),
    }),
  )
  .or(
    z.object({
      type: z.literal(13), // opens a form
      id: uniqueIdSchema.default(() => getUniqueId()),
      target_id: z.string().min(1),
    }),
  )
  .or(
    z.object({
      type: z.literal(14), // sends a form's answers to a URL
      id: uniqueIdSchema.default(() => getUniqueId()),
      text: z
        .string()
        .max(2000)
        .regex(/^https:\/\/\S+$/, "Enter a URL that starts with https://"),
      disable_default_response: z.boolean().default(false),
    }),
  )
  .or(
    z.object({
      type: z.literal(10), // permission check with default response
      id: uniqueIdSchema.default(() => getUniqueId()),
      permissions: z.string().default("0"),
      role_ids: z.array(z.string()),
      disable_default_response: z.literal(false),
    }),
  )
  .or(
    z.object({
      type: z.literal(10), // permission check with custom response
      id: uniqueIdSchema.default(() => getUniqueId()),
      permissions: z.string().default("0"),
      role_ids: z.array(z.string()),
      disable_default_response: z.literal(true),
      text: z.string().min(1).max(2000),
    }),
  )
  .or(
    z.object({
      type: z.literal(15), // condition check with default response
      id: uniqueIdSchema.default(() => getUniqueId()),
      conditions: z
        .array(actionConditionSchema)
        .min(1, "Add at least one condition")
        .max(ACTION_CONDITIONS_LIMIT),
      disable_default_response: z.literal(false),
    }),
  )
  .or(
    z.object({
      type: z.literal(15), // condition check with custom response
      id: uniqueIdSchema.default(() => getUniqueId()),
      conditions: z
        .array(actionConditionSchema)
        .min(1, "Add at least one condition")
        .max(ACTION_CONDITIONS_LIMIT),
      disable_default_response: z.literal(true),
      text: z.string().min(1).max(2000),
    }),
  );

export type MessageAction = z.infer<typeof messageActionSchema>;

export const messageActionSetSchema = z.object({
  actions: z.array(messageActionSchema), // .max(5), //.min(1),
  variables: variablesSchema,
});

export type MessageActionSet = z.infer<typeof messageActionSetSchema>;

export const messageSchema = messageFieldsSchema
  .extend({
    actions: z.record(z.string(), messageActionSetSchema).default({}),
  })
  .superRefine(refineMessage);

export type Message = z.infer<typeof messageSchema>;
