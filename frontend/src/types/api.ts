export interface Repository {
  id: string;
  name: string;
  owner: string;
  description: string;
  stars: number;
  forks: number;
  language: string;
  url: string;
  period: TrendingPeriod;
  star_velocity: number;
  scraped_at: string;
}

export interface ApiResponse<T> {
  data: T;
  meta?: {
    count: number;
    cached: boolean;
    cachedAt: string;
  };
}

export interface ErrorResponse {
  error: {
    code: string;
    message: string;
  };
}

export type TrendingPeriod = "daily" | "weekly" | "monthly";
export type SortBy = "velocity" | "stars";
