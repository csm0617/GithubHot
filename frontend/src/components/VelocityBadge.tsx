import { TrendingUp, TrendingDown, Minus } from "lucide-react";

interface VelocityBadgeProps {
  velocity: number;
  period?: string;
}

export function VelocityBadge({ velocity, period = "daily" }: VelocityBadgeProps) {
  if (velocity === 0) {
    return (
      <span className="flex items-center gap-1 text-sm text-muted-foreground">
        <Minus className="w-3.5 h-3.5" />
        <span>0 stars/{period}</span>
      </span>
    );
  }

  const isPositive = velocity > 0;

  return (
    <span
      className={`flex items-center gap-1 text-sm font-medium ${
        isPositive ? "text-green-600 dark:text-green-400" : "text-red-600 dark:text-red-400"
      }`}
    >
      {isPositive ? (
        <TrendingUp className="w-3.5 h-3.5" />
      ) : (
        <TrendingDown className="w-3.5 h-3.5" />
      )}
      <span>
        {isPositive ? "+" : ""}
        {velocity.toLocaleString()} stars/{period}
      </span>
    </span>
  );
}
