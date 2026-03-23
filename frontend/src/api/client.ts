import type {
  ApiResponse,
  Repository,
  TrendingPeriod,
  SortBy,
} from "@/types/api";

const BASE_URL = "/api/v1";

async function fetchApi<T>(path: string): Promise<T> {
  const res = await fetch(`${BASE_URL}${path}`);
  if (!res.ok) {
    const err = await res.json().catch(() => ({ error: { message: res.statusText } }));
    throw new Error(err.error?.message || "API request failed");
  }
  return res.json();
}

export async function getTrending(
  period: TrendingPeriod = "daily",
  language?: string,
  sort: SortBy = "velocity"
): Promise<ApiResponse<Repository[]>> {
  const params = new URLSearchParams({ period, sort });
  if (language) params.set("language", language);
  return fetchApi(`/trending?${params}`);
}

export async function getRepo(
  owner: string,
  name: string
): Promise<ApiResponse<Repository>> {
  return fetchApi(`/repos/${owner}/${name}`);
}
