import { create } from "zustand";

const STORAGE_KEY = "githubhot_bookmarks";

interface BookmarkState {
  bookmarkIds: Set<string>;
  toggle: (id: string) => void;
  isBookmarked: (id: string) => boolean;
  getAll: () => string[];
}

function loadFromStorage(): Set<string> {
  try {
    const stored = localStorage.getItem(STORAGE_KEY);
    if (stored) {
      return new Set(JSON.parse(stored));
    }
  } catch {
    // ignore parse errors
  }
  return new Set();
}

function saveToStorage(ids: Set<string>) {
  try {
    localStorage.setItem(STORAGE_KEY, JSON.stringify([...ids]));
  } catch {
    // ignore storage errors
  }
}

export const useBookmarkStore = create<BookmarkState>((set, get) => ({
  bookmarkIds: loadFromStorage(),

  toggle: (id: string) => {
    set((state) => {
      const next = new Set(state.bookmarkIds);
      if (next.has(id)) {
        next.delete(id);
      } else {
        next.add(id);
      }
      saveToStorage(next);
      return { bookmarkIds: next };
    });
  },

  isBookmarked: (id: string) => {
    return get().bookmarkIds.has(id);
  },

  getAll: () => {
    return [...get().bookmarkIds];
  },
}));
