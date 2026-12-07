import { Pin } from "lucide-react";

// Lucide's pushpin, drawn to match the Heroicons around it. Heroicons has no
// pushpin, only a map pin.
export default function PinIcon({
  className,
  solid,
}: {
  className?: string;
  solid?: boolean;
}) {
  return (
    <Pin
      className={className}
      strokeWidth={solid ? 2 : 1.5}
      fill={solid ? "currentColor" : "none"}
      aria-hidden="true"
    />
  );
}
