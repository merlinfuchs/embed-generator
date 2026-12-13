import { type EntitySelectNode, type NodeId, useNode } from "../state/document";
import type { ActionUserSource } from "./Action";
import EditorActionSet from "./EditorActionSet";
import EditorSelectMenuSettings from "./EditorSelectMenuSettings";

interface Props {
  id: NodeId;
}

/** User and mentionable selects can give roles to the members picked in them. */
const pickedMemberSources: ActionUserSource[] = [
  { ref: { source: "selected" }, label: "Who was picked" },
];

export default function EditorComponentEntitySelect({ id }: Props) {
  const data = useNode<EntitySelectNode>(id);

  if (!data) return null;

  return (
    <div className="space-y-4">
      <div className="text-sm text-mist-300">
        Members pick from your server, so there are no options to set up. Use{" "}
        <code>{"{{.Selected}}"}</code> in an action to mention what they picked.
      </div>
      <EditorSelectMenuSettings id={id} />
      <EditorActionSet
        setId={data.action_set_id}
        userSources={
          data.selectType === 5 || data.selectType === 7
            ? pickedMemberSources
            : undefined
        }
      />
    </div>
  );
}
