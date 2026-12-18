import { localStorageJSON } from "./storage";
import { useCurrentAttachmentsStore } from "./attachments";
import { createContext, useContext } from "react";
import { useShallow } from "zustand/react/shallow";
import debounce from "just-debounce-it";
import { type TemporalState, temporal } from "zundo";
import { create, useStore } from "zustand";
import { type PersistStorage, persist } from "zustand/middleware";
import { immer } from "zustand/middleware/immer";
import {
  ACTION_ROWS_LIMIT,
  COMPONENTS_V2_FLAG,
  COMPONENTS_V2_LIMIT,
  OVERFLOW_MENU_ITEMS_LIMIT,
  SUPPRESS_EMBEDS_FLAG,
  SUPPRESS_NOTIFICATIONS_FLAG,
} from "../discord/schema";
import type {
  EmbedAuthor,
  EmbedFooter,
  EmbedImage,
  EmbedProvider,
  EmbedThumbnail,
  Emoji,
  Message,
  MessageActionSet,
  EntitySelectType,
  MenuItemStyle,
  MessageComponentButtonStyle,
  ThumbnailSize,
  UnfurledMediaItem,
} from "../discord/schema";
import {
  defaultMessage,
  emptyComponentsV2Message,
} from "../discord/defaultMessage";
import { collectActionSetIds } from "../discord/importSchema";
import { getUniqueId } from "../util";
import { type ActionSetActions, createActionSetSlice } from "./actionSetSlice";
import {
  type ChildSlot,
  childIds,
  childSlots,
  fromMessage,
  setChildIds,
  toMessage,
} from "./documentConvert";

export type NodeId = string;

/**
 * `discordId` is the numeric `id` that lives on embeds, fields and components in
 * the Discord payload. It's kept separate from `NodeId` so the wire format can
 * change without touching how the editor addresses nodes.
 */
interface BaseNode {
  id: NodeId;
  parentId: NodeId | null;
  discordId: number;
}

export type MessageNode = BaseNode & {
  type: "message";
  content: string;
  username?: string;
  avatar_url?: string;
  tts: boolean;
  thread_name?: string;
  flags?: number;
  allowed_mentions?: Message["allowed_mentions"];
  poll?: Message["poll"];
  variables?: Message["variables"];
  embedIds: NodeId[];
  componentIds: NodeId[];
};

export type EmbedNode = BaseNode & {
  type: "embed";
  title?: string;
  description?: string;
  url?: string;
  timestamp?: string;
  /** Shows the time of sending instead of `timestamp`. */
  timestamp_now?: boolean;
  color?: number;
  footer?: EmbedFooter;
  author?: EmbedAuthor;
  provider?: EmbedProvider;
  image?: EmbedImage;
  thumbnail?: EmbedThumbnail;
  fieldIds: NodeId[];
};

export type EmbedFieldNode = BaseNode & {
  type: "embedField";
  name: string;
  value: string;
  inline?: boolean;
};

export type ActionRowNode = BaseNode & {
  type: "actionRow";
  childIds: NodeId[];
};

export type ButtonNode = BaseNode & {
  type: "button";
  style: MessageComponentButtonStyle;
  label: string;
  emoji?: Emoji | null;
  url?: string;
  disabled?: boolean;
  action_set_id: string;
};

export type SelectMenuNode = BaseNode & {
  type: "selectMenu";
  placeholder?: string;
  disabled?: boolean;
  /** Shows the placeholder again after each pick. */
  reset_selection?: boolean;
  optionIds: NodeId[];
};

/** A select menu that picks users, roles or channels instead of options. */
export type EntitySelectNode = BaseNode & {
  type: "entitySelect";
  /** The component type of the payload. */
  selectType: EntitySelectType;
  placeholder?: string;
  disabled?: boolean;
  /** Shows the placeholder again after each pick. */
  reset_selection?: boolean;
  min_values?: number;
  max_values?: number;
  action_set_id: string;
};

export type SelectOptionNode = BaseNode & {
  type: "selectOption";
  label: string;
  description?: string;
  emoji?: Emoji | null;
  action_set_id: string;
};

export type ContainerNode = BaseNode & {
  type: "container";
  accent_color?: number;
  spoiler?: boolean;
  childIds: NodeId[];
};

export type SectionNode = BaseNode & {
  type: "section";
  childIds: NodeId[];
  accessoryId: NodeId | null;
};

export type TextDisplayNode = BaseNode & {
  type: "textDisplay";
  content: string;
};

export type ThumbnailNode = BaseNode & {
  type: "thumbnail";
  media: UnfurledMediaItem;
  description?: string;
  spoiler?: boolean;
  size?: ThumbnailSize;
};

export type MediaGalleryNode = BaseNode & {
  type: "mediaGallery";
  itemIds: NodeId[];
};

export type MediaGalleryItemNode = BaseNode & {
  type: "mediaGalleryItem";
  media: UnfurledMediaItem;
  description?: string;
  spoiler?: boolean;
};

export type FileNode = BaseNode & {
  type: "file";
  file: UnfurledMediaItem;
  spoiler?: boolean;
};

export type SeparatorNode = BaseNode & {
  type: "separator";
  divider: boolean;
  spacing: 1 | 2;
};

export type CollapsibleNode = BaseNode & {
  type: "collapsible";
  itemIds: NodeId[];
};

export type CollapsibleItemNode = BaseNode & {
  type: "collapsibleItem";
  label: string;
  description?: string;
  expanded?: boolean;
  childIds: NodeId[];
};

export type OverflowMenuNode = BaseNode & {
  type: "overflowMenu";
  groupIds: NodeId[];
};

export type MenuGroupNode = BaseNode & {
  type: "menuGroup";
  label?: string;
  childIds: NodeId[];
};

export type MenuItemNode = BaseNode & {
  type: "menuItem";
  style: MenuItemStyle;
  label: string;
  description?: string;
  emoji?: Emoji | null;
  url?: string;
  disabled?: boolean;
  action_set_id: string;
};

export type Node =
  | MessageNode
  | EmbedNode
  | EmbedFieldNode
  | ActionRowNode
  | ButtonNode
  | SelectMenuNode
  | SelectOptionNode
  | EntitySelectNode
  | ContainerNode
  | SectionNode
  | TextDisplayNode
  | ThumbnailNode
  | MediaGalleryNode
  | MediaGalleryItemNode
  | FileNode
  | SeparatorNode
  | CollapsibleNode
  | CollapsibleItemNode
  | OverflowMenuNode
  | MenuGroupNode
  | MenuItemNode;

export type NodeType = Node["type"];

type Primitive = string | number | boolean | bigint | symbol;

/** Bookkeeping that is never addressed by validation. */
type Bookkeeping = "id" | "parentId" | "discordId" | "type";

/** The id lists standing in for the payload's child arrays. */
type ChildRefs =
  | "embedIds"
  | "componentIds"
  | "fieldIds"
  | "childIds"
  | "optionIds"
  | "itemIds"
  | "groupIds"
  | "accessoryId";

/**
 * The fields of a node as zod issue paths, e.g. `"author.name"`. Keeps a typo
 * from compiling into a lookup that silently matches nothing. Two levels deep,
 * which is as far as the message schema nests inside a node.
 *
 * Children are left out: the payload calls them `fields`, the node holds
 * `fieldIds`, and neither name is a path an issue ever sits at. `slotScope`
 * addresses those.
 */
export type FieldPath<T> = {
  [K in keyof Omit<T, Bookkeeping | ChildRefs> & string]: NonNullable<
    T[K]
  > extends Primitive | readonly unknown[]
    ? K
    : K | `${K}.${keyof NonNullable<T[K]> & string}`;
}[keyof Omit<T, Bookkeeping | ChildRefs> & string];

type DistributiveOmit<T, K extends keyof never> = T extends unknown
  ? Omit<T, K>
  : never;

/** Everything `insert` fills in itself. */
type DerivedKeys = Exclude<Bookkeeping, "type"> | ChildRefs | "action_set_id";

export type NewNode = DistributiveOmit<Node, DerivedKeys>;

export interface DocumentData {
  nodes: Record<NodeId, Node>;
  rootId: NodeId;
  actions: Record<string, MessageActionSet>;
}

export interface DocumentStore extends DocumentData, ActionSetActions {
  update<T extends Node>(
    id: NodeId,
    patch: Partial<Omit<T, "id" | "type" | "parentId">>,
  ): void;
  insert(
    parentId: NodeId,
    slot: ChildSlot,
    index: number | "end",
    node: NewNode,
  ): NodeId;
  remove(id: NodeId): void;
  removeChildren(parentId: NodeId, slot: ChildSlot): void;
  move(id: NodeId, delta: -1 | 1): void;
  duplicate(id: NodeId): NodeId;
  replaceAll(message: Message): void;
  clear(): void;
  setComponentsV2(enabled: boolean): void;
}

export {
  COMPONENTS_V2_FLAG,
  SUPPRESS_EMBEDS_FLAG,
  SUPPRESS_NOTIFICATIONS_FLAG,
};

/**
 * How many children a slot holds, as the message schema enforces it. Kept here
 * so the counter, the add button and the duplicate button agree.
 */
const SLOT_LIMITS: Record<string, number> = {
  "message.embeds": 10,
  "embed.fields": 25,
  "actionRow.components": 5,
  "section.components": 3,
  "container.components": 10,
  "selectMenu.options": 25,
  "mediaGallery.items": 10,
  "collapsible.items": 10,
  "collapsibleItem.components": 10,
};

export function slotLimit(parentType: NodeType, slot: ChildSlot): number {
  return SLOT_LIMITS[`${parentType}.${slot}`] ?? 1;
}

/** The limit of the slot a node sits in, for its duplicate button. */
export const useSlotLimit = (id: NodeId) =>
  useDocument((state) => {
    const node = state.nodes[id];
    const parent = node?.parentId ? state.nodes[node.parentId] : undefined;
    const slot = parent && slotOfChild(parent, id);

    if (parent?.type === "message" && slot === "components") {
      return selectMessageComponentLimit(state);
    }
    // The limit on items is for the whole menu, so a copy only fits into what's left of it.
    const menuId =
      parent?.type === "overflowMenu"
        ? parent.id
        : parent?.type === "menuGroup"
          ? parent.parentId
          : null;
    if (parent && slot && menuId) {
      const copied = node.type === "menuGroup" ? node.childIds.length : 1;
      const siblings = childIds(parent, slot).length;
      return menuItemsLeft(state, menuId) >= copied ? siblings + 1 : siblings;
    }
    return parent && slot ? slotLimit(parent.type, slot) : 1;
  });

/** How many more items fit into the overflow menu, across all its groups. */
function menuItemsLeft(state: DocumentData, menuId: NodeId): number {
  const items = childIds(state.nodes[menuId], "groups").reduce(
    (n, groupId) => n + childIds(state.nodes[groupId], "components").length,
    0,
  );
  return OVERFLOW_MENU_ITEMS_LIMIT - items;
}

/** How many more items fit into the overflow menu, for its add buttons. */
export const useMenuItemsLeft = (menuId: NodeId) =>
  useDocument((state) => menuItemsLeft(state, menuId));

/** Components v2 limits all components of the message, the others its action rows. */
function selectMessageComponentLimit(state: DocumentData) {
  return selectComponentsV2Enabled(state)
    ? COMPONENTS_V2_LIMIT
    : ACTION_ROWS_LIMIT;
}

/** The nodes that sit under a component without being components themselves. */
const NOT_COMPONENTS = new Set<NodeType>([
  "selectOption",
  "mediaGalleryItem",
  "collapsibleItem",
  "menuGroup",
]);

/**
 * All components under the given ones, accessories included, as the schema's `componentCount`.
 * The items of a collapsible don't count, only what's in them. The items of an overflow menu do.
 */
function countComponents(state: DocumentData, ids: NodeId[]): number {
  return ids
    .flatMap((id) => descendants(state.nodes, id))
    .filter((id) => !NOT_COMPONENTS.has(state.nodes[id].type)).length;
}

/** The message's components against their limit, counted the way the limit counts them. */
export const useMessageComponentBudget = () =>
  useDocument(
    useShallow((state) => {
      const ids = childIds(state.nodes[state.rootId], "components");
      return {
        count: selectComponentsV2Enabled(state)
          ? countComponents(state, ids)
          : ids.length,
        limit: selectMessageComponentLimit(state),
      };
    }),
  );

export const DOCUMENT_STORE_KEY = "current-document";

/** 3 is the first version that owns the whole message. */
export const DOCUMENT_VERSION = 3;

/** Where the message store kept its draft, read once while migrating. */
export const MESSAGE_STORE_KEY = "current-message";

const hadPersistedDocument =
  typeof localStorage !== "undefined" &&
  localStorage.getItem(DOCUMENT_STORE_KEY) !== null;

/** Set by `migrate` when an older document is loaded. */
let migratedFrom: number | null = null;

function freshId(nodes: Record<NodeId, Node>): NodeId {
  let id = getUniqueId().toString();
  while (nodes[id]) {
    id = getUniqueId().toString();
  }
  return id;
}

/** The empty child arrays that a node of this type needs. */
function emptyChildren(type: NodeType) {
  switch (type) {
    case "message":
      return { embedIds: [], componentIds: [] };
    case "embed":
      return { fieldIds: [] };
    case "actionRow":
    case "container":
    case "collapsibleItem":
    case "menuGroup":
      return { childIds: [] };
    case "overflowMenu":
      return { groupIds: [] };
    case "section":
      return { childIds: [], accessoryId: null };
    case "selectMenu":
      return { optionIds: [] };
    case "mediaGallery":
    case "collapsible":
      return { itemIds: [] };
    default:
      return {};
  }
}

/** The nodes that run an action set. */
type ActionSetNode =
  | ButtonNode
  | SelectOptionNode
  | EntitySelectNode
  | MenuItemNode;

function usesActionSet(node: Node): node is ActionSetNode {
  return (
    node.type === "button" ||
    node.type === "selectOption" ||
    node.type === "entitySelect" ||
    node.type === "menuItem"
  );
}

/** Collects `id` and every node below it, deepest last. */
function descendants(nodes: Record<NodeId, Node>, id: NodeId): NodeId[] {
  const node = nodes[id];
  if (!node) return [];

  const found = [id];
  for (const slot of childSlots(node)) {
    for (const childId of childIds(node, slot)) {
      found.push(...descendants(nodes, childId));
    }
  }
  return found;
}

function slotOfChild(parent: Node, childId: NodeId): ChildSlot | null {
  for (const slot of childSlots(parent)) {
    if (childIds(parent, slot).includes(childId)) return slot;
  }
  return null;
}

/** For a document that lives only as long as the editor it's open in. */
const noStorage: PersistStorage<unknown> = {
  getItem: () => null,
  setItem: () => {},
  removeItem: () => {},
};

/** Without a key, nothing is persisted. */
export const createDocumentStore = (
  key: string | null,
  initialMessage: Message = defaultMessage,
) =>
  create<DocumentStore>()(
    immer(
      persist(
        temporal(
          (set, get) => ({
            ...fromMessage(initialMessage),

            update: (id, patch) =>
              set((state) => {
                const node = state.nodes[id];
                if (!node) return;
                Object.assign(node, patch);
              }),

            insert: (parentId, slot, index, node) => {
              const id = freshId(get().nodes);

              set((state) => {
                const parent = state.nodes[parentId];
                if (!parent) return;

                // An accessory slot holds a single node, so inserting replaces.
                if (slot === "accessory") {
                  for (const existing of childIds(parent, slot)) {
                    removeSubtree(state, existing);
                  }
                }

                const created = {
                  ...node,
                  ...emptyChildren(node.type),
                  id,
                  parentId,
                  discordId: getUniqueId(),
                } as Node;

                if (usesActionSet(created)) {
                  const actionSetId = getUniqueId().toString();
                  created.action_set_id = actionSetId;
                  state.actions[actionSetId] = { actions: [] };
                }

                state.nodes[id] = created;

                const ids = [...childIds(parent, slot)];
                ids.splice(index === "end" ? ids.length : index, 0, id);
                setChildIds(parent, slot, ids);
              });

              return id;
            },

            remove: (id) =>
              set((state) => {
                if (id === state.rootId) return;
                removeSubtree(state, id);
              }),

            removeChildren: (parentId, slot) =>
              set((state) => {
                const parent = state.nodes[parentId];
                if (!parent) return;

                for (const childId of [...childIds(parent, slot)]) {
                  removeSubtree(state, childId);
                }
              }),

            move: (id, delta) =>
              set((state) => {
                const node = state.nodes[id];
                if (!node?.parentId) return;

                const parent = state.nodes[node.parentId];
                if (!parent) return;

                const slot = slotOfChild(parent, id);
                if (!slot) return;

                const ids = [...childIds(parent, slot)];
                const index = ids.indexOf(id);
                const target = index + delta;
                if (target < 0 || target >= ids.length) return;

                ids.splice(index, 1);
                ids.splice(target, 0, id);
                setChildIds(parent, slot, ids);
              }),

            duplicate: (id) => {
              const copyId = freshId(get().nodes);
              let copied = false;

              set((state) => {
                const node = state.nodes[id];
                if (!node?.parentId) return;

                const parent = state.nodes[node.parentId];
                if (!parent) return;

                const slot = slotOfChild(parent, id);
                // An accessory slot only holds one node, nothing to duplicate into.
                if (!slot || slot === "accessory") return;

                copySubtree(state, id, node.parentId, copyId);
                copied = true;

                const ids = [...childIds(parent, slot)];
                ids.splice(ids.indexOf(id) + 1, 0, copyId);
                setChildIds(parent, slot, ids);
              });

              // Nothing was copied for a root or accessory node, so the caller
              // gets the node it asked about rather than a dangling id.
              return copied ? copyId : id;
            },

            ...createActionSetSlice<DocumentStore>(set),

            replaceAll: (message) => set(fromMessage(message)),

            clear: () => set(fromMessage(initialMessage)),

            // The two modes cannot hold each other's content, so the toggle
            // replaces the message rather than editing it. Components valid
            // in the new mode carry over with their actions, as do who
            // gets pinged, whether it's silent and whether link previews
            // are hidden.
            setComponentsV2: (enabled) => {
              const { message } = toMessage(get());
              // Everything is valid in components v2, only action rows without overflow menus
              // outside of it.
              const components = enabled
                ? message.components
                : message.components.flatMap((c) => {
                    if (c.type !== 1) return [];
                    const kept = c.components.filter(
                      (child) => child.type !== 25,
                    );
                    return kept.length ? [{ ...c, components: kept }] : [];
                  });
              const kept = new Set<string>();
              collectActionSetIds(components, kept);

              const template = enabled
                ? emptyComponentsV2Message
                : defaultMessage;

              set(
                fromMessage({
                  ...template,
                  // Silent and hidden link previews are about sending, not
                  // about the content.
                  flags:
                    (template.flags ?? 0) |
                    ((message.flags ?? 0) &
                      (SUPPRESS_NOTIFICATIONS_FLAG | SUPPRESS_EMBEDS_FLAG)),
                  allowed_mentions: message.allowed_mentions,
                  variables: message.variables,
                  components,
                  actions: Object.fromEntries(
                    Object.entries(message.actions).filter(([id]) =>
                      kept.has(id),
                    ),
                  ),
                }),
              );
            },
          }),
          {
            limit: 10,
            handleSet: (handleSet) => debounce(handleSet, 1000, true),
            partialize: (state) => ({
              nodes: state.nodes,
              rootId: state.rootId,
              actions: state.actions,
            }),
          },
        ),
        {
          name: key ?? "",
          version: DOCUMENT_VERSION,
          storage: key ? localStorageJSON : noStorage,
          // The node tree itself is unchanged between versions; what a version
          // says is which parts of the message this store owns, which
          // `seedDocumentStore` reconciles once both stores have rehydrated.
          migrate: (persisted, version) => {
            migratedFrom = version;
            return persisted as DocumentStore;
          },
        },
      ),
    ),
  );

/** Detaches `id` from its parent and drops it and everything below it. */
function removeSubtree(state: DocumentData, id: NodeId) {
  const node = state.nodes[id];
  if (!node) return;

  if (node.parentId) {
    const parent = state.nodes[node.parentId];
    const slot = parent && slotOfChild(parent, id);
    if (parent && slot) {
      setChildIds(
        parent,
        slot,
        childIds(parent, slot).filter((childId) => childId !== id),
      );
    }
  }

  for (const removedId of descendants(state.nodes, id)) {
    const removed = state.nodes[removedId];
    if (removed && usesActionSet(removed)) {
      delete state.actions[removed.action_set_id];
    }
    delete state.nodes[removedId];
  }
}

/** Deep copies `id` under `parentId`, giving every node fresh ids. */
function copySubtree(
  state: DocumentData,
  id: NodeId,
  parentId: NodeId | null,
  copyId: NodeId,
): NodeId {
  const node = state.nodes[id];
  const copy = {
    ...node,
    id: copyId,
    parentId,
    discordId: getUniqueId(),
  } as Node;

  if (usesActionSet(copy)) {
    const source = copy.action_set_id;
    const actionSetId = getUniqueId().toString();
    copy.action_set_id = actionSetId;
    state.actions[actionSetId] = {
      actions: state.actions[source]
        ? state.actions[source].actions.map((action) => ({ ...action }))
        : [],
    };
  }

  state.nodes[copyId] = copy;

  for (const slot of childSlots(node)) {
    const copies = childIds(node, slot).map((childId) =>
      copySubtree(state, childId, copyId, freshId(state.nodes)),
    );
    setChildIds(copy, slot, copies);
  }

  return copyId;
}

/**
 * What was in storage before this store rehydrated: no document at all, one
 * written by an older version, or one this version already owns. The key has
 * to be read before the store is created, because the persist middleware
 * writes it as soon as it rehydrates; the version comes from `migrate`, which
 * only runs when there is something older to upgrade.
 */
export function persistedDocument(): "none" | "current" | number {
  if (!hadPersistedDocument) return "none";

  return migratedFrom ?? "current";
}

export type DocumentStoreApi = ReturnType<typeof createDocumentStore>;

/** The document behind the message editor. */
export const messageDocumentStore = createDocumentStore(DOCUMENT_STORE_KEY);

/**
 * Which document the editor components below this point edit. Unset means the
 * message, so only a surface that edits something else - the component embed
 * of a link - has to provide a store.
 */
export const DocumentStoreContext =
  createContext<DocumentStoreApi>(messageDocumentStore);

export const useDocumentStoreApi = (): DocumentStoreApi =>
  useContext(DocumentStoreContext);

export function useDocument<T>(selector: (state: DocumentStore) => T): T {
  return useStore(useDocumentStoreApi(), selector);
}

/** The undo stack only tracks the document itself, not the store actions. */
export const useDocumentUndoStore = <T>(
  selector: (state: TemporalState<DocumentData>) => T,
) => useStore(useDocumentStoreApi().temporal, selector);

export const useNode = <T extends Node>(id: NodeId) =>
  useDocument((state) => state.nodes[id] as T | undefined);

export const useChildIds = (id: NodeId, slot: ChildSlot) =>
  useDocument(useShallow((state) => childIds(state.nodes[id], slot)));

/** Position of a node among its siblings, for move and duplicate buttons. */
export const useNodeIndex = (id: NodeId) =>
  useDocument(
    useShallow((state) => {
      const node = state.nodes[id];
      const parent = node?.parentId ? state.nodes[node.parentId] : undefined;
      const slot = parent && slotOfChild(parent, id);
      const ids = slot ? childIds(parent, slot) : [];

      return { index: ids.indexOf(id), count: ids.length, slot };
    }),
  );

/**
 * The move, duplicate and remove buttons of a node, hidden at the ends of its
 * slot and once `max` siblings exist.
 */
export function useNodeActions(id: NodeId) {
  const { index, count, slot } = useNodeIndex(id);
  const max = useSlotLimit(id);
  const { move, duplicate, remove } = useDocumentStoreApi().getState();

  return {
    moveUp: index > 0 ? () => move(id, -1) : undefined,
    moveDown: index < count - 1 ? () => move(id, 1) : undefined,
    duplicate: count < max ? () => duplicate(id) : undefined,
    // An accessory slot always holds exactly one node, so there is no valid state to remove it
    // into: the section is invalid without one and the type dropdown can't put one back.
    remove: slot === "accessory" ? undefined : () => remove(id),
  };
}

/** Just the field: the root node changes with every keystroke in the content. */
export function selectAllowedMentions(state: DocumentData) {
  const root = state.nodes[state.rootId];
  return root?.type === "message" ? root.allowed_mentions : undefined;
}

export const useAllowedMentions = () => useDocument(selectAllowedMentions);

/** Just the poll: the root node changes with every keystroke in the content. */
export function selectPoll(state: DocumentData) {
  const root = state.nodes[state.rootId];
  return root?.type === "message" ? root.poll : undefined;
}

export const usePoll = () => useDocument(selectPoll);

/** Whether the message has components only the bot can handle, which webhooks can't send. */
export const useHasInteractiveComponents = () =>
  useDocument((state) =>
    Object.values(state.nodes).some(
      (node) =>
        node.type === "selectMenu" ||
        node.type === "entitySelect" ||
        (node.type === "button" && node.style !== 5) ||
        (node.type === "menuItem" && node.style !== 3),
    ),
  );

function selectHasFlag(state: DocumentData, flag: number) {
  const root = state.nodes[state.rootId];

  return root?.type === "message" ? ((root.flags ?? 0) & flag) !== 0 : false;
}

function selectComponentsV2Enabled(state: DocumentData) {
  return selectHasFlag(state, COMPONENTS_V2_FLAG);
}

/** Whether the message has components or is a Components V2 one, which Fluxer can't send. */
export const useHasComponents = () =>
  useDocument((state) => {
    const root = state.nodes[state.rootId];

    return (
      (root?.type === "message" && childIds(root, "components").length > 0) ||
      selectComponentsV2Enabled(state)
    );
  });

export const useComponentsV2Enabled = () =>
  useDocument(selectComponentsV2Enabled);

/**
 * Whether the message would be sent with a poll and files, which Discord rejects. A Components V2
 * message is sent without its poll.
 */
export function usePollWithAttachments() {
  const pollSent = useDocument(
    (state) => !!selectPoll(state) && !selectComponentsV2Enabled(state),
  );
  const hasAttachments = useCurrentAttachmentsStore(
    (state) => state.attachments.length > 0,
  );
  return pollSent && hasAttachments;
}

/** Whether the message is sent without notifying anyone. */
export const useSilent = () =>
  useDocument((state) => selectHasFlag(state, SUPPRESS_NOTIFICATIONS_FLAG));

function selectHasEmbeds(state: DocumentData) {
  const root = state.nodes[state.rootId];
  return root?.type === "message" && childIds(root, "embeds").length > 0;
}

/** Whether the message has embeds of its own. */
export const useHasEmbeds = () => useDocument(selectHasEmbeds);

/**
 * Whether the message is sent with its link previews hidden. The server drops the flag from a
 * message with embeds, which Discord would hide too.
 */
export const useHidesLinkPreviews = () =>
  useDocument(
    (state) =>
      selectHasFlag(state, SUPPRESS_EMBEDS_FLAG) && !selectHasEmbeds(state),
  );
