import { useDocumentStoreApi, useDocument } from "../state/document";
import EditorAction from "./EditorAction";
import type { ActionUserSource } from "./Action";
import Collapsable from "./Collapsable";
import { getUniqueId } from "../util";
import { AutoAnimate } from "../util/autoAnimate";
import { usePremiumGuildFeatures } from "../util/premium";
import LimitButton from "./LimitButton";
import { ScopedVariables } from "./VariablesProvider";

interface Props {
  setId: string;
  /** Who else the role actions can act on, like the members picked in a user select. */
  userSources?: ActionUserSource[];
}

export default function EditorActionSet({ setId, userSources }: Props) {
  const features = usePremiumGuildFeatures();
  const maxActions = features?.max_actions_per_component || 0;

  const actions = useDocument((state) => state.actions[setId]?.actions);

  const { addAction, clearActions } = useDocumentStoreApi().getState();

  function add() {
    addAction(setId, {
      id: getUniqueId(),
      type: 1,
      text: "",
      public: false,
      allow_role_mentions: false,
    });
  }

  return (
    <ScopedVariables scope="component">
      <Collapsable
        id={`actions.${setId}`}
        validationPathPrefix={`actions.${setId}`}
        title="Actions"
        extra={
          <div className="text-sm italic font-light text-mist-400">
            {actions?.length ?? 0} / {maxActions}
          </div>
        }
      >
        <AutoAnimate className="space-y-2">
          {(actions ?? []).map((action, i) => (
            <EditorAction
              setId={setId}
              actionIndex={i}
              key={action.id}
              userSources={userSources}
            />
          ))}
        </AutoAnimate>
        <div className="flex flex-wrap gap-3 mt-3 text-sm">
          <LimitButton
            limit="max_actions_per_component"
            features={features}
            count={actions?.length ?? 0}
            className="bg-azure-500 px-3 py-2 rounded-lg transition-colors hover:bg-azure-400 text-white whitespace-nowrap"
            onClick={add}
          >
            Add Action
          </LimitButton>
          <button
            className="px-3 py-2 rounded-lg border-2 border-red/70 hover:bg-red hover:border-red transition-colors text-white whitespace-nowrap"
            onClick={() => clearActions(setId)}
          >
            Clear Actions
          </button>
        </div>
      </Collapsable>
    </ScopedVariables>
  );
}
