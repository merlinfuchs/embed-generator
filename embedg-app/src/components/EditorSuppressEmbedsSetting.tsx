import { QuestionMarkCircleIcon } from "@heroicons/react/24/outline";
import {
  type MessageNode,
  SUPPRESS_EMBEDS_FLAG,
  useDocumentStoreApi,
  useHasEmbeds,
  useHidesLinkPreviews,
} from "../state/document";
import { op } from "../util/analytics";
import CheckBox from "./CheckBox";
import Tooltip from "./Tooltip";

const HELP =
  "Discord won't show a preview under the links in this message. It only works on messages without embeds, because Discord would hide the embeds too.";

export default function EditorSuppressEmbedsSetting() {
  const store = useDocumentStoreApi();
  const hidden = useHidesLinkPreviews();
  const hasEmbeds = useHasEmbeds();

  const toggle = () => {
    const { rootId, nodes, update } = store.getState();
    const root = nodes[rootId];
    if (root?.type !== "message") return;

    update<MessageNode>(rootId, {
      flags: (root.flags ?? 0) ^ SUPPRESS_EMBEDS_FLAG,
    });
    op.track("suppress_embeds_toggled", { enabled: !hidden });
  };

  return (
    <div>
      <div className="uppercase text-mist-300 text-sm font-medium mb-1.5">
        Link previews
      </div>
      {hasEmbeds ? (
        <div className="text-mist-300 text-sm">
          Link previews can't be hidden on a message with embeds, because
          Discord would hide your embeds too.
        </div>
      ) : (
        <div className="flex items-center space-x-2">
          <CheckBox
            label="Hide link previews"
            checked={hidden}
            onChange={toggle}
          />
          <div className="text-mist-100">Hide link previews</div>
          <Tooltip text={HELP} wide>
            <QuestionMarkCircleIcon
              aria-label="What does hiding link previews do?"
              className="h-5 w-5 text-mist-400 hover:text-mist-100"
            />
          </Tooltip>
        </div>
      )}
    </div>
  );
}
