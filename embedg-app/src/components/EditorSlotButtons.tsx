import clsx from "clsx";

interface AddAction {
  label: string;
  onAdd: () => void;
}

interface Props {
  addLabel: string;
  clearLabel: string;
  canAdd: boolean;
  onAdd: () => void;
  onClear: () => void;
  /** Other kinds of children the slot takes, added with a less prominent button each. */
  moreAdds?: AddAction[];
}

function AddButton({
  label,
  canAdd,
  primary,
  onAdd,
}: {
  label: string;
  canAdd: boolean;
  primary: boolean;
  onAdd: () => void;
}) {
  return (
    <button
      type="button"
      disabled={!canAdd}
      className={clsx(
        "px-3 py-2 rounded-lg transition-colors whitespace-nowrap",
        !canAdd
          ? "bg-ink-900 cursor-not-allowed text-mist-300"
          : primary
            ? "bg-azure-500 hover:bg-azure-400 text-white"
            : "bg-ink-500 hover:bg-ink-600 text-white",
      )}
      onClick={() => canAdd && onAdd()}
    >
      {label}
    </button>
  );
}

/** The "Add X" / "Clear Xs" pair under every list of child components. */
export default function EditorSlotButtons({
  addLabel,
  clearLabel,
  canAdd,
  onAdd,
  onClear,
  moreAdds = [],
}: Props) {
  return (
    <div className="flex flex-wrap gap-3 mt-3">
      <AddButton label={addLabel} canAdd={canAdd} primary onAdd={onAdd} />
      {moreAdds.map((add) => (
        <AddButton
          key={add.label}
          label={add.label}
          canAdd={canAdd}
          primary={false}
          onAdd={add.onAdd}
        />
      ))}
      <button
        type="button"
        className="px-3 py-2 rounded-lg border-2 border-red/70 hover:bg-red hover:border-red transition-colors text-white whitespace-nowrap"
        onClick={onClear}
      >
        {clearLabel}
      </button>
    </div>
  );
}
