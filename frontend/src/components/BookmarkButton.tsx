import { Heart } from "lucide-react";
import { useBookmarkStore } from "@/store/bookmarks";

interface BookmarkButtonProps {
  repoId: string;
}

export function BookmarkButton({ repoId }: BookmarkButtonProps) {
  const isBookmarked = useBookmarkStore((s) => s.isBookmarked(repoId));
  const toggle = useBookmarkStore((s) => s.toggle);

  return (
    <button
      onClick={(e) => {
        e.preventDefault();
        e.stopPropagation();
        toggle(repoId);
      }}
      className="p-1.5 rounded-md hover:bg-accent transition-colors"
      aria-label={isBookmarked ? "Remove bookmark" : "Add bookmark"}
    >
      <Heart
        className={`w-4 h-4 ${
          isBookmarked
            ? "fill-red-500 text-red-500"
            : "text-muted-foreground"
        }`}
      />
    </button>
  );
}
