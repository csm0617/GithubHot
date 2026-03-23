import { useSearchParams } from "react-router-dom";
import { useBookmarkStore } from "@/store/bookmarks";
import { useTrending } from "@/hooks/useTrending";
import { RepoGrid } from "@/components/RepoGrid";
import { PeriodSelector } from "@/components/PeriodSelector";
import type { TrendingPeriod } from "@/types/api";

export function BookmarksPage() {
  const [searchParams, setSearchParams] = useSearchParams();
  const period = (searchParams.get("period") || "daily") as TrendingPeriod;
  const bookmarkIds = useBookmarkStore((s) => s.getAll());

  const { data, isLoading, error, refetch } = useTrending(period);

  const allRepos = data?.data ?? [];
  const bookmarkedRepos = allRepos.filter((r) => bookmarkIds.includes(r.id));

  return (
    <div className="space-y-6">
      <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
        <div>
          <h2 className="text-2xl font-bold">Bookmarked Repositories</h2>
          <p className="text-muted-foreground">
            {bookmarkIds.length} bookmarked {bookmarkIds.length === 1 ? "repo" : "repos"}
          </p>
        </div>
        <PeriodSelector
          value={period}
          onChange={(p) =>
            setSearchParams({ period: p }, { replace: true })
          }
        />
      </div>

      {bookmarkIds.length === 0 ? (
        <div className="flex flex-col items-center justify-center py-12 gap-2">
          <p className="text-muted-foreground">No bookmarks yet</p>
          <p className="text-sm text-muted-foreground">
            Click the heart icon on any repo card to bookmark it
          </p>
        </div>
      ) : (
        <RepoGrid
          repos={bookmarkedRepos}
          isLoading={isLoading}
          error={error}
          onRetry={() => refetch()}
          period={period}
        />
      )}
    </div>
  );
}
