import type {
  ActionCondition,
  ActionUserRef,
  MessageAction,
  MessageActionSet,
  ResponseMessage,
} from "../discord/schema";
import { getUniqueId } from "../util";

/** The state an action set slice needs; both stores that mount it have it. */
export interface ActionSetState {
  actions: Record<string, MessageActionSet>;
}

export interface ActionSetActions {
  setActionSet: (id: string, actionSet: MessageActionSet) => void;
  addAction: (id: string, action: MessageAction) => void;
  clearActions: (id: string) => void;
  deleteAction: (id: string, i: number) => void;
  moveActionUp: (id: string, i: number) => void;
  moveActionDown: (id: string, i: number) => void;
  duplicateAction: (id: string, i: number) => void;
  /**
   * Puts a Check Conditions action that requires Manage Roles in front of the
   * action at index i.
   */
  addCheckBefore: (id: string, i: number) => void;
  setActionType: (id: string, i: number, type: number) => void;
  setActionText: (id: string, i: number, text: string) => void;
  setActionTargetId: (id: string, i: number, target: string) => void;
  setActionChannelId: (id: string, i: number, channelId: string) => void;
  setActionMessage: (id: string, i: number, message: ResponseMessage) => void;
  setActionPublic: (id: string, i: number, val: boolean) => void;
  setActionAllowRoleMentions: (id: string, i: number, val: boolean) => void;
  setActionDisableDefaultResponse: (
    id: string,
    i: number,
    val: boolean,
  ) => void;
  setActionPermissions: (id: string, i: number, val: string) => void;
  setActionRoleIds: (id: string, i: number, val: string[]) => void;
  /** Sets the conditions of a Check Conditions action. */
  setActionConditions: (id: string, i: number, val: ActionCondition[]) => void;
  /** Sets the member a role action acts on, undefined for whoever used it. */
  setActionUser: (
    id: string,
    i: number,
    val: ActionUserRef | undefined,
  ) => void;
}

/**
 * Whether a check that limits who can use the set runs before the action at
 * index i. One that requires nothing lets everyone through.
 */
export function hasCheckBefore(set: MessageActionSet | undefined, i: number) {
  const action = set?.actions[i];
  const target = action && "user" in action ? action.user : undefined;
  return !!set?.actions.slice(0, i).some((a) => limitsWhoCanUse(a, target));
}

function limitsWhoCanUse(action: MessageAction, target?: ActionUserRef) {
  if (action.type === 10) {
    const permissions = action.permissions || "0";
    return permissions !== "0" || action.role_ids.length > 0;
  }
  if (action.type === 15) {
    return action.conditions.some((c) => conditionLimitsWhoCanUse(c, target));
  }
  return false;
}

/**
 * Whether the condition requires something of whoever uses the set, or keeps
 * them from acting on target when they don't rank above it.
 */
function conditionLimitsWhoCanUse(
  condition: ActionCondition,
  target?: ActionUserRef,
) {
  switch (condition.type) {
    case "has_permissions":
    case "has_roles":
      return !condition.user || condition.user.source === "invoker";
    case "outranks":
      return (
        !!target &&
        condition.user.source === target.source &&
        condition.user.name === target.name
      );
    default:
      return false;
  }
}

const manageRolesPermission = (1n << 28n).toString();

/** The conditions that check what a Check Permissions action checks. */
function permissionCheckConditions(
  action: Extract<MessageAction, { type: 10 }>,
): ActionCondition[] {
  const conditions: ActionCondition[] = [];
  const permissions = action.permissions || "0";
  if (permissions !== "0") {
    conditions.push({ type: "has_permissions", permissions });
  }
  if (action.role_ids.length) {
    conditions.push({ type: "has_roles", role_ids: action.role_ids });
  }
  return conditions;
}

export function isRoleAction(type: number) {
  return type === 2 || type === 3 || type === 4;
}

/**
 * The roles a role action gives or takes. Actions saved before they could
 * have more than one only have target_id.
 */
export function actionRoleIds(action: {
  target_id: string;
  role_ids?: string[] | null;
}): string[] {
  if (action.role_ids?.length) return action.role_ids;
  return action.target_id ? [action.target_id] : [];
}

/** The fields that come with an action type, beyond `type` and `id`. */
function defaultsForType(type: number): Omit<MessageAction, "type" | "id"> {
  if (type === 10) {
    return {
      permissions: "0",
      role_ids: [],
      disable_default_response: false,
    } as Omit<MessageAction, "type" | "id">;
  }

  if (type === 15) {
    return { conditions: [], disable_default_response: false } as Omit<
      MessageAction,
      "type" | "id"
    >;
  }

  if (type === 13) {
    return { target_id: "" } as Omit<MessageAction, "type" | "id">;
  }

  if (type === 14) {
    return { text: "", disable_default_response: false } as Omit<
      MessageAction,
      "type" | "id"
    >;
  }

  const channelBase = {
    channel_id: "",
    allow_role_mentions: false,
    disable_default_response: false,
  };
  if (type === 11) {
    return { ...channelBase, text: "" } as Omit<MessageAction, "type" | "id">;
  }
  if (type === 12) {
    return { ...channelBase, target_id: "" } as Omit<
      MessageAction,
      "type" | "id"
    >;
  }

  const base = { public: false, allow_role_mentions: false };

  if (type === 1 || type === 6 || type === 8) {
    return { ...base, text: "" } as Omit<MessageAction, "type" | "id">;
  }
  if (type === 5 || type === 7 || type === 9) {
    return { ...base, target_id: "" } as Omit<MessageAction, "type" | "id">;
  }

  return {
    ...base,
    target_id: "",
    disable_default_response: false,
  } as Omit<MessageAction, "type" | "id">;
}

/**
 * The action set reducers, shared by the document store (message action sets)
 * and the command actions store. Both keep their sets in `state.actions`.
 */
export function createActionSetSlice<T extends ActionSetState>(
  set: (updater: (state: T) => void) => void,
): ActionSetActions {
  /** Runs `fn` against an existing action set. */
  const withSet = (id: string, fn: (actionSet: MessageActionSet) => void) =>
    set((state) => {
      const actionSet = state.actions[id];
      if (actionSet) fn(actionSet);
    });

  /** Runs `fn` against an existing action. */
  const withAction = (
    id: string,
    i: number,
    fn: (action: MessageAction, actionSet: MessageActionSet) => void,
  ) =>
    withSet(id, (actionSet) => {
      const action = actionSet.actions[i];
      if (action) fn(action, actionSet);
    });

  return {
    setActionSet: (id, actionSet) =>
      set((state) => {
        state.actions[id] = actionSet;
      }),

    addAction: (id, action) =>
      set((state) => {
        const actionSet = state.actions[id];
        if (actionSet) {
          actionSet.actions.push(action);
        } else {
          state.actions[id] = { actions: [action], variables: "expr" };
        }
      }),

    clearActions: (id) =>
      withSet(id, (actionSet) => {
        actionSet.actions = [];
      }),

    deleteAction: (id, i) =>
      withSet(id, (actionSet) => {
        actionSet.actions.splice(i, 1);
      }),

    moveActionUp: (id, i) =>
      withAction(id, i, (action, actionSet) => {
        actionSet.actions.splice(i, 1);
        actionSet.actions.splice(i - 1, 0, action);
      }),

    moveActionDown: (id, i) =>
      withAction(id, i, (action, actionSet) => {
        actionSet.actions.splice(i, 1);
        actionSet.actions.splice(i + 1, 0, action);
      }),

    duplicateAction: (id, i) =>
      withAction(id, i, (action, actionSet) => {
        actionSet.actions.splice(i + 1, 0, { ...action, id: getUniqueId() });
      }),

    addCheckBefore: (id, i) =>
      withSet(id, (actionSet) => {
        actionSet.actions.splice(i, 0, {
          type: 15,
          id: getUniqueId(),
          conditions: [
            { type: "has_permissions", permissions: manageRolesPermission },
          ],
          disable_default_response: false,
        });
      }),

    setActionType: (id, i, type) =>
      withAction(id, i, (action, actionSet) => {
        const next = {
          type,
          id: action.id,
          ...defaultsForType(type),
        } as MessageAction;
        // Switching between toggle, add and remove keeps who the role is for
        // and the roles. Only role actions have a member.
        if (isRoleAction(type) && "user" in action && action.user) {
          Object.assign(next, { user: action.user });
        }
        if (isRoleAction(type) && isRoleAction(action.type)) {
          const roleIds = actionRoleIds(
            action as { target_id: string; role_ids?: string[] | null },
          );
          Object.assign(next, {
            target_id: roleIds[0] ?? "",
            role_ids: roleIds,
          });
        }
        // Switching an old Check Permissions action to Check Conditions keeps
        // what it checks and its response.
        if (action.type === 10 && type === 15) {
          Object.assign(next, {
            conditions: permissionCheckConditions(action),
            disable_default_response: action.disable_default_response,
            ...(action.disable_default_response ? { text: action.text } : {}),
          });
        }
        actionSet.actions[i] = next;
      }),

    // The schema is a union of action shapes, so each field is set where the
    // shape actually carries it.
    setActionText: (id, i, text) =>
      withAction(id, i, (action) => {
        if ("text" in action) action.text = text;
      }),

    setActionTargetId: (id, i, target) =>
      withAction(id, i, (action) => {
        if ("target_id" in action) action.target_id = target;
      }),

    setActionChannelId: (id, i, channelId) =>
      withAction(id, i, (action) => {
        if ("channel_id" in action) action.channel_id = channelId;
      }),

    // Replaces the saved message of a response, if it has one, with a message
    // of its own.
    setActionMessage: (id, i, message) =>
      withAction(id, i, (action, actionSet) => {
        if (
          action.type !== 5 &&
          action.type !== 7 &&
          action.type !== 9 &&
          action.type !== 12
        ) {
          return;
        }

        const { target_id: _, ...rest } = action as typeof action & {
          target_id?: string;
        };
        actionSet.actions[i] = { ...rest, message } as MessageAction;
      }),

    setActionPublic: (id, i, val) =>
      withAction(id, i, (action) => {
        if ("public" in action) action.public = val;
      }),

    setActionAllowRoleMentions: (id, i, val) =>
      withAction(id, i, (action) => {
        if ("allow_role_mentions" in action) action.allow_role_mentions = val;
      }),

    setActionDisableDefaultResponse: (id, i, val) =>
      withAction(id, i, (action) => {
        if ("disable_default_response" in action) {
          action.disable_default_response = val;
        }
        // A check with its own error response carries the text of it.
        if (
          val &&
          (action.type === 10 || action.type === 15) &&
          !("text" in action)
        ) {
          Object.assign(action, { text: "" });
        }
      }),

    setActionPermissions: (id, i, val) =>
      withAction(id, i, (action) => {
        if (action.type === 10) action.permissions = val;
      }),

    setActionRoleIds: (id, i, val) =>
      withAction(id, i, (action) => {
        if (action.type === 10) action.role_ids = val;
        // A role action keeps its first role in target_id too, for older
        // servers and the actions that only read that.
        if (action.type === 2 || action.type === 3 || action.type === 4) {
          action.role_ids = val;
          action.target_id = val[0] ?? "";
        }
      }),

    setActionConditions: (id, i, val) =>
      withAction(id, i, (action) => {
        if (action.type === 15) action.conditions = val;
      }),

    setActionUser: (id, i, val) =>
      withAction(id, i, (action) => {
        if (action.type !== 2 && action.type !== 3 && action.type !== 4) return;
        if (val) {
          action.user = val;
        } else {
          delete action.user;
        }
      }),
  };
}
