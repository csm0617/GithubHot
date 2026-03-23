import { useQuery } from "@tanstack/react-query";
import { getTrending, getRepo } from "@/api/client";
import type { TrendingPeriod, SortBy } from "@/types/api";

export function useTrending(
  period: TrendingPeriod = "daily",
  language?: string,
  sort: SortBy = "velocity"
) {
  return useQuery({
    queryKey: ["trending", { period, language, sort }],
    queryFn: () => getTrending(period, language, sort),
    staleTime: 5 * 60 * 1000,
    gcTime: 30 * 60 * 1000,
    refetchOnWindowFocus: true,
  });
}

export function useRepo(owner: string, name: string) {
  return useQuery({
    queryKey: ["repo", owner, name],
    queryFn: () => getRepo(owner, name),
    staleTime: 10 * 60 * 1000,
    enabled: !!owner && !!name,
  });
}
