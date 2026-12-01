import { QuestionMarkCircleIcon } from "@heroicons/react/24/outline";
import {
  type MessageNode,
  SUPPRESS_EMBEDS_FLAG,
  useDocumentStoreApi,
  useSuppressEmbeds,
} from "../state/document";
import { op } from "../util/analytics";
import CheckBox from "./CheckBox";
import Tooltip from "./Tooltip";

const HELP =
  "Hides the link previews Discord adds for links in the message. Discord hides the embeds of the message as well, so the embeds you build here are not shown either.";

export default function EditorSuppressEmbedsSetting() {
  const store = useDocumentStoreApi();
  const suppressed = useSuppressEmbeds();

  const toggle = () => {
    const { rootId, nodes, update } = store.getState();
    const root = nodes[rootId];
    if (root?.type !== "message") return;

    update<MessageNode>(rootId, {
      flags: (root.flags ?? 0) ^ SUPPRESS_EMBEDS_FLAG,
    });
    op.track("suppress_embeds_toggled", { enabled: !suppressed });
  };

  return (
    <div>
      <div className="uppercase text-mist-300 text-sm font-medium mb-1.5">
        Link previews
      </div>
      <div className="flex items-center space-x-2">
        <CheckBox
          label="Hide link previews"
          checked={suppressed}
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
    </div>
  );
}
