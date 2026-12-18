import type { Message } from "./schema";

type Json = Record<string, unknown>;

function withoutId({ id: _, ...rest }: Json): Json {
  return rest;
}

function exportComponent(component: Json): Json {
  const out = { ...component };
  if (Array.isArray(out.components)) {
    out.components = out.components.map(exportComponent);
  }
  if (out.accessory) out.accessory = exportComponent(out.accessory as Json);
  if (Array.isArray(out.options)) out.options = out.options.map(withoutId);
  if (Array.isArray(out.items)) out.items = out.items.map(exportItem);
  if (Array.isArray(out.groups)) out.groups = out.groups.map(exportItem);
  return out;
}

/**
 * A media gallery item, collapsible item or overflow menu group. Only the last two hold
 * components.
 */
function exportItem(item: Json): Json {
  const out = withoutId(item);
  if (Array.isArray(out.components)) {
    out.components = out.components.map(exportComponent);
  }
  return out;
}

/**
 * The message as JSON for other tools. The editor numbers embeds, fields, select options, gallery
 * items, collapsible items and menu groups to tell them apart, but Discord has no `id` on those. Components keep theirs:
 * Discord takes an `id` on every component.
 */
export function exportMessage(message: Message): Json {
  return {
    ...exportContent(message),
    actions:
      message.actions &&
      mapValues(message.actions, (set) => ({
        ...set,
        actions: set.actions.map((action) =>
          "message" in action
            ? { ...action, message: exportContent(action.message) }
            : action,
        ),
      })),
  };
}

/** The message itself, or one that an action responds with. */
function exportContent<T extends Pick<Message, "embeds" | "components">>(
  message: T,
): Json {
  return {
    ...message,
    embeds: message.embeds?.map((embed) => ({
      ...withoutId(embed),
      fields: embed.fields?.map(withoutId),
    })),
    components: message.components?.map((c) => exportComponent(c as Json)),
  };
}

function mapValues<T, U>(
  record: Record<string, T>,
  fn: (value: T) => U,
): Record<string, U> {
  return Object.fromEntries(
    Object.entries(record).map(([key, value]) => [key, fn(value)]),
  );
}
