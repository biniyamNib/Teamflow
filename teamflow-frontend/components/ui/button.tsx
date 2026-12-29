import cn from "@/lib/utils";

type ButtonProps = React.ComponentProps<"button"> & {
  variant?: "default" | "outline" | "ghost" | "destructive";
  size?: "default" | "sm" | "lg" | "icon";
  className?: string;
};

const buttonVariants = {
  default: "bg-primary text-primary-foreground hover:bg-primary/90",
  outline:
    "border border-input bg-background hover:bg-accent hover:text-accent-foreground",
  ghost: "hover:bg-accent hover:text-accent-foreground",
  destructive: "bg-destructive text-white hover:bg-destructive/90",
};

const buttonSizes = {
  default: "h-10 px-4 py-2",
  sm: "h-9 rounded-md px-3",
  lg: "h-11 rounded-md px-8",
  icon: "size-10",
};

function Button({
  variant = "default",
  size = "default",
  className,
  ...props
}: ButtonProps) {
  const buttonClasses = cn(
    "inline-flex items-center justify-center whitespace-norap rounded-md text-sm font-medium transition-colors disabled:pointer-eventes-none disabled:opacity-50",
    buttonVariants[variant],
    buttonSizes[size],
    className,
  );

  return <button data-slot="button" className={buttonClasses} {...props} />;
}

export { Button };
