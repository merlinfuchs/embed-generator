import { Suspense, useMemo } from "react";
import { useVariablesPreviewQuery } from "../api/queries";
import type { Message } from "../discord/schema";
import {
  type PlaceholderValue,
  applyVariablesPreview,
  messageTexts,
  scanVariables,
} from "../discord/variables";
import { useDebouncedDocument } from "../state/currentMessage";
import { useDocumentStoreApi } from "../state/document";
import { useVariablesSettings } from "../state/variables";
import { lazyView } from "../util/lazyView";
import {
  PreviewAttachmentsContext,
  useCurrentAttachmentsStore,
} from "../state/attachments";

const LazyMessagePreview = lazyView(() => import("./MessagePreview"));

interface Props {
  /** Whether the message is sent with the attachments of the editor, which a response is not. */
  attachments?: boolean;
}

export default function EditorMessagePreview({ attachments = true }: Props) {
  // We debounce the message preview to prevent it from updating too often.
  const msg = useDebouncedDocument(useDocumentStoreApi(), 250)?.message;
  const files = useCurrentAttachmentsStore((state) =>
    attachments ? state.attachments : undefined,
  );
  const shown = useVariablesPreview(msg);

  if (!shown) return null;

  const preview = <LazyMessagePreview msg={shown} />;

  return (
    <Suspense>
      {files ? (
        <PreviewAttachmentsContext.Provider value={files}>
          {preview}
        </PreviewAttachmentsContext.Provider>
      ) : (
        preview
      )}
    </Suspense>
  );
}

/**
 * The message with its variables filled in like the server would, with the
 * selected server and channel and the logged in user. Placeholders that aren't
 * filled in show as written, which is what gets sent.
 */
function useVariablesPreview(msg: Message | undefined) {
  const settings = useVariablesSettings();

  // Only the texts with placeholders are sent, so editing other text doesn't
  // ask again.
  const texts = useMemo(() => {
    if (!msg || !settings?.enabled) return null;
    const all = messageTexts(msg);
    const indices = all.flatMap((t, i) =>
      scanVariables(t).some((s) => s.placeholder) ? [i] : [],
    );
    return { count: all.length, indices, texts: indices.map((i) => all[i]) };
  }, [msg, settings?.enabled]);
  const req =
    settings && texts?.indices.length
      ? {
          scope: settings.scope,
          guild_id: settings.guildId,
          channel_id: settings.channelId,
          texts: texts.texts,
        }
      : null;
  const { data, isPlaceholderData } = useVariablesPreviewQuery(req);
  // A webhook fills in nothing, which the inputs already say.
  const mark = settings?.scope !== "webhook";

  return useMemo(() => {
    if (!msg || !req || !texts || isPlaceholderData || !data?.success) {
      return msg;
    }
    if (data.data.texts.length !== texts.indices.length) return msg;
    const values: PlaceholderValue[][] = Array.from(
      { length: texts.count },
      () => [],
    );
    texts.indices.forEach((textIndex, i) => {
      values[textIndex] = data.data.texts[i];
    });
    return applyVariablesPreview(msg, values, mark);
  }, [msg, req === null, data, isPlaceholderData, texts, mark]);
}
