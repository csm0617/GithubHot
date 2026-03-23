# Period-Aware Trending Storage Design

## Problem

The current schema stores repositories by `id` only. Scraping `daily`, `weekly`, and `monthly`
trending data overwrites the same row, so the API accepts a `period` parameter without truly
returning period-specific data.

## Chosen Approach

Use period-aware storage in the `repos` table so the same repository can exist once per trending
period.

- Add `period` to the repository model and persisted schema.
- Make `(id, period)` the unique identity for a scraped trending record.
- Query `/api/v1/trending` by `period`.
- Keep `/api/v1/repos/:owner/:name` backward compatible by returning the latest snapshot when no
  `period` query parameter is provided.
- Expand scheduled refresh to scrape `daily`, `weekly`, and `monthly`, matching the frontend tabs.

## Consequences

- Existing SQLite data can be discarded and rebuilt from fresh scrapes.
- Star velocity is now compared against the prior snapshot from the same period only.
- Bookmark storage remains repo-id based and joins against the latest known snapshot for that repo.

## Verification Targets

- Repository storage keeps `daily`, `weekly`, and `monthly` rows separate.
- Trending queries only return rows for the requested period.
- Scraper refresh fetches all supported periods.
- Velocity calculation reads the prior snapshot from the same period.
