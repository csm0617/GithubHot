import { useSearchParams } from "react-router-dom";
import { useTrending } from "@/hooks/useTrending";
import { RepoGrid } from "@/components/RepoGrid";
import { PeriodSelector } from "@/components/PeriodSelector";
import { LanguageFilter } from "@/components/LanguageFilter";
import { SortToggle } from "@/components/SortToggle";
import type { TrendingPeriod, SortBy } from "@/types/api";

export function HomePage() {
  const [searchParams, setSearchParams] = useSearchParams();

  const period = (searchParams.get("period") || "daily") as TrendingPeriod;
  const language = searchParams.get("language") || "";
  const sort = (searchParams.get("sort") || "velocity") as SortBy;

  const { data, isLoading, error, refetch } = useTrending(period, language || undefined, sort);

  const updateParam = (key: string, value: string) => {
    setSearchParams((prev) => {
      if (value) {
        prev.set(key, value);
      } else {
        prev.delete(key);
      }
      return prev;
    }, { replace: true });
  };

  const repos = data?.data ?? [];
  const languages = [...new Set(repos.map((r) => r.language).filter(Boolean))].sort();

  return (
    <div className="space-y-6">
      <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
        <div>
          <h2 className="text-2xl font-bold">Trending Repositories</h2>
          <p className="text-muted-foreground">
            Discover developer tools trending on GitHub
          </p>
        </div>
        <PeriodSelector value={period} onChange={(p) => updateParam("period", p)} />
      </div>

      <div className="flex flex-col sm:flex-row sm:items-center gap-3">
        <LanguageFilter
          languages={languages}
          value={language}
          onChange={(l) => updateParam("language", l)}
        />
        <SortToggle value={sort} onChange={(s) => updateParam("sort", s)} />
      </div>

      <RepoGrid
        repos={repos}
        isLoading={isLoading}
        error={error}
        onRetry={() => refetch()}
        period={period}
      />

      {data?.meta && (
        <p className="text-sm text-muted-foreground text-center">
          {data.meta.count} repositories • Updated {new Date(data.meta.cachedAt).toLocaleTimeString()}
        </p>
      )}
    </div>
  );
}
