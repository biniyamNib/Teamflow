
import cn from "@/lib/utils";

type LoaderProps = {
  size?: number;
  fullScreen?: boolean;
  className?: string;
  label?: string;
};

export default function Loader({
  size = 48,
  fullScreen = false,
  className,
  label = "Loading",
}: LoaderProps) {
  const indicator = (
    <div
      role="status"
      aria-live="polite"
      aria-label={label}
      className={cn("shrink-0", className)}
      style={{ width: size, height: size }}
    >
      <div className="h-full w-full animate-spin rounded-full border-4 border-gray-200 border-t-indigo-600" />

      <span className="sr-only">{label}</span>
    </div>
  );

  if (!fullScreen) {
    return indicator;
  }

  return (
    <div className="fixed inset-0 z-9999 flex items-center justify-center bg-white/30 backdrop-blur-md">
      {indicator}
    </div>
  );
}
