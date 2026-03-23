import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import type { SortBy } from "@/types/api";

interface SortToggleProps {
  value: SortBy;
  onChange: (sort: SortBy) => void;
}

export function SortToggle({ value, onChange }: SortToggleProps) {
  return (
    <Select value={value} onValueChange={(v) => onChange(v as SortBy)}>
      <SelectTrigger className="w-[160px]">
        <SelectValue />
      </SelectTrigger>
      <SelectContent>
        <SelectItem value="velocity">Trending</SelectItem>
        <SelectItem value="stars">Most Stars</SelectItem>
      </SelectContent>
    </Select>
  );
}
