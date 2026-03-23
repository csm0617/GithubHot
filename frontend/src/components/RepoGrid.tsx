import { RepoCard, RepoCardSkeleton } from "./RepoCard";
import type { Repository } from "@/types/api";

interface RepoGridProps {
  repos?: Repository[];
  isLoading: boolean;
  error?: Error | null;
  onRetry?: () => void;
  period?: string;
}

export function RepoGrid({ repos, isLoading, error, onRetry, period = "daily" }: RepoGridProps) {
  if (isLoading) {
    return (
      <div className="grid gap-4 grid-cols-1 sm:grid-cols-2 lg:grid-cols-3">
        {Array.from({ length: 9 }).map((_, i) => (
          <RepoCardSkeleton key={i} />
        ))}
      </div>
    );
  }

  if (error) {
    return (
      <div className="flex flex-col items-center justify-center py-12 gap-4">
        <p className="text-destructive">Failed to load trending repos</p>
        <p className="text-sm text-muted-foreground">{error.message}</p>
        {onRetry && (
          <button
            onClick={onRetry}
            className="px-4 py-2 bg-primary text-primary-foreground rounded-md hover:bg-primary/90"
          >
            Retry
          </button>
        )}
      </div>
    );
  }

  if (!repos || repos.length === 0) {
    return (
      <div className="flex flex-col items-center justify-center py-12">
        <p className="text-muted-foreground">No trending repos found</p>
      </div>
    );
  }

  return (
    <div className="grid gap-4 grid-cols-1 sm:grid-cols-2 lg:grid-cols-3">
      {repos.map((repo) => (
        <RepoCard key={repo.id} repo={repo} period={period} />
      ))}
    </div>
  );
}
