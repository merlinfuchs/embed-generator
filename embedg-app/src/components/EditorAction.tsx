import { hasCheckBefore } from "../state/actionSetSlice";
import { useDocumentStoreApi, useDocument } from "../state/document";
import { useSendSettingsStore } from "../state/sendSettings";
import { usePremiumGuildFeatures } from "../util/premium";
import Action, { type ActionUserSource } from "./Action";

interface Props {
  setId: string;
  actionIndex: number;
  userSources?: ActionUserSource[];
}

export default function EditorAction({
  setId,
  actionIndex,
  userSources,
}: Props) {
  const features = usePremiumGuildFeatures();
  const maxActions = features?.max_actions_per_component || 0;
  const selectedGuildId = useSendSettingsStore((state) => state.guildId);

  const action = useDocument(
    (state) => state.actions[setId]?.actions[actionIndex],
  );

  const actionCount = useDocument(
    (state) => state.actions[setId]?.actions?.length || 0,
  );

  const checkedBefore = useDocument((state) =>
    hasCheckBefore(state.actions[setId], actionIndex),
  );

  const {
    moveActionUp,
    moveActionDown,
    duplicateAction,
    deleteAction,
    addCheckBefore,
    setActionType,
    setActionText,
    setActionTargetId,
    setActionChannelId,
    setActionMessage,
    setActionPublic,
    setActionAllowRoleMentions,
    setActionDisableDefaultResponse,
    setActionRoleIds,
    setActionPermissions,
    setActionUser,
    setActionConditions,
  } = useDocumentStoreApi().getState();

  return (
    <Action
      guildId={selectedGuildId}
      actionCount={actionCount}
      maxActions={maxActions}
      actionIndex={actionIndex}
      action={action}
      collapsableId={`actions.${setId}.actions.${action.id}`}
      valiationPathPrefix={`actions.${setId}.actions.${actionIndex}`}
      userSources={userSources}
      checkedBefore={checkedBefore}
      moveUp={() => moveActionUp(setId, actionIndex)}
      moveDown={() => moveActionDown(setId, actionIndex)}
      duplicate={() => duplicateAction(setId, actionIndex)}
      remove={() => deleteAction(setId, actionIndex)}
      addCheckBefore={() => addCheckBefore(setId, actionIndex)}
      setText={(text) => setActionText(setId, actionIndex, text)}
      setType={(type) => setActionType(setId, actionIndex, type)}
      setTargetId={(id) => setActionTargetId(setId, actionIndex, id)}
      setChannelId={(id) => setActionChannelId(setId, actionIndex, id)}
      setMessage={(message) => setActionMessage(setId, actionIndex, message)}
      setPublic={(public_) => setActionPublic(setId, actionIndex, public_)}
      setAllowRoleMentions={(allow) =>
        setActionAllowRoleMentions(setId, actionIndex, allow)
      }
      setDisableDefaultResponse={(disable) =>
        setActionDisableDefaultResponse(setId, actionIndex, disable)
      }
      setRoleIds={(ids) => setActionRoleIds(setId, actionIndex, ids)}
      setPermissions={(perms) =>
        setActionPermissions(setId, actionIndex, perms)
      }
      setUser={(user) => setActionUser(setId, actionIndex, user)}
      setConditions={(conditions) =>
        setActionConditions(setId, actionIndex, conditions)
      }
    />
  );
}
