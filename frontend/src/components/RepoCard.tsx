import { Card, CardContent, CardHeader } from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import { Skeleton } from "@/components/ui/skeleton";
import { VelocityBadge } from "./VelocityBadge";
import { BookmarkButton } from "./BookmarkButton";
import { getLanguageColor } from "@/lib/languages";
import type { Repository } from "@/types/api";

interface RepoCardProps {
  repo: Repository;
  period?: string;
}

const TRENDING_THRESHOLD = 50;

export function RepoCard({ repo, period = "daily" }: RepoCardProps) {
  const isTrending = repo.star_velocity >= TRENDING_THRESHOLD;

  return (
    <a
      href={repo.url}
      target="_blank"
      rel="noopener noreferrer"
      className="block h-full"
    >
      <Card
        className={`h-full hover:border-primary/50 transition-colors cursor-pointer ${
          isTrending ? "ring-1 ring-orange-200 dark:ring-orange-800 bg-orange-50/30 dark:bg-orange-950/10" : ""
        }`}
      >
        <CardHeader className="pb-2">
          <div className="flex items-start justify-between gap-2">
            <div className="min-w-0">
              <p className="text-xs text-muted-foreground">{repo.owner}</p>
              <h3 className="font-semibold truncate">{repo.name}</h3>
            </div>
            <div className="flex items-center gap-1 shrink-0">
              <BookmarkButton repoId={repo.id} />
              {isTrending && (
                <Badge className="bg-orange-500 hover:bg-orange-600 text-white">
                  Trending
                </Badge>
              )}
            </div>
          </div>
        </CardHeader>
        <CardContent className="space-y-3">
          <p className="text-sm text-muted-foreground line-clamp-2">
            {repo.description || "No description"}
          </p>

          {repo.star_velocity > 0 && (
            <VelocityBadge velocity={repo.star_velocity} period={period} />
          )}

          <div className="flex items-center gap-3 text-sm">
            <span className="flex items-center gap-1">
              ⭐ {repo.stars.toLocaleString()}
            </span>
            <span className="flex items-center gap-1">
              🍴 {repo.forks.toLocaleString()}
            </span>
            {repo.language && (
              <span className="flex items-center gap-1.5">
                <span
                  className="w-3 h-3 rounded-full"
                  style={{ backgroundColor: getLanguageColor(repo.language) }}
                />
                <span className="text-muted-foreground">{repo.language}</span>
              </span>
            )}
          </div>
        </CardContent>
      </Card>
    </a>
  );
}

export function RepoCardSkeleton() {
  return (
    <Card className="h-full">
      <CardHeader className="pb-2">
        <Skeleton className="h-3 w-16 mb-1" />
        <Skeleton className="h-5 w-32" />
      </CardHeader>
      <CardContent>
        <Skeleton className="h-4 w-full mb-1" />
        <Skeleton className="h-4 w-3/4 mb-3" />
        <div className="flex gap-3">
          <Skeleton className="h-4 w-12" />
          <Skeleton className="h-4 w-12" />
          <Skeleton className="h-4 w-16" />
        </div>
      </CardContent>
    </Card>
  );
}
