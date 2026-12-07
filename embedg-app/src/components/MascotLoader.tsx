import clsx from "clsx";
import "./MascotLoader.css";

const BAR =
  "M48 44A6 6 0 0 1 54 50V206A6 6 0 0 1 48 212A20 20 0 0 1 28 192V64A20 20 0 0 1 48 44Z";
const CARD =
  "M84 44H192A36 36 0 0 1 228 80V176A36 36 0 0 1 192 212H84A16 16 0 0 1 68 196V60A16 16 0 0 1 84 44Z";

const COLORS = {
  brand: { tile: "#2E5BFF", bar: "#A6BBFF", face: "white" },
  // Grey like the UI's other icons, for small spots next to other controls.
  muted: { tile: "#404249", bar: "#949BA4", face: "#B5BAC1" },
};

/** The logo as a tile, animated. The face's coordinates match logo.svg. */
export default function MascotLoader({
  className,
  shadow,
  muted,
}: {
  className?: string;
  shadow?: boolean;
  muted?: boolean;
}) {
  const colors = muted ? COLORS.muted : COLORS.brand;

  return (
    <svg
      // Room above the tile for the hop, and below it for the shadow. Without a shadow, the hop
      // pokes out of the box a little instead of shrinking the tile.
      viewBox={shadow ? "-8 -24 272 312" : "0 0 256 256"}
      fill="none"
      aria-hidden="true"
      className={clsx("overflow-visible", className)}
    >
      {shadow && (
        <ellipse
          className="mascot-shadow"
          cx="128"
          cy="276"
          rx="100"
          ry="8"
          fill="black"
          fillOpacity="0.3"
        />
      )}
      <g className="mascot-hop">
        <rect width="256" height="256" rx="56" fill={colors.tile} />
        <g transform="translate(30.72 30.72) scale(0.76)">
          <path d={BAR} fill={colors.bar} />
          <path d={CARD} fill={colors.face} />
          <g className="mascot-eyes">
            <g className="mascot-blink">
              <rect
                x="122"
                y="89"
                width="24"
                height="54"
                rx="12"
                fill={colors.tile}
              />
              <rect
                x="174"
                y="89"
                width="24"
                height="54"
                rx="12"
                fill={colors.tile}
              />
            </g>
          </g>
        </g>
      </g>
    </svg>
  );
}

/**
 * A centered mascot with a line of text, for a page or section that is still loading. It takes up
 * most of the screen's height so it sits in the middle of an otherwise empty page. Pass inline when
 * other controls follow it.
 */
export function MascotLoadingState({
  label,
  inline,
  className,
}: {
  label: string;
  inline?: boolean;
  className?: string;
}) {
  return (
    <div
      role="status"
      className={clsx(
        "flex flex-col items-center justify-center gap-3",
        inline ? "py-10" : "min-h-[60vh]",
        className,
      )}
    >
      <MascotLoader shadow className="h-14 w-14" />
      <div className="text-mist-400 text-sm">{label}</div>
    </div>
  );
}
