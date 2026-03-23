import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";

interface LanguageFilterProps {
  languages: string[];
  value: string;
  onChange: (language: string) => void;
}

export function LanguageFilter({ languages, value, onChange }: LanguageFilterProps) {
  return (
    <Select value={value || "all"} onValueChange={(v) => onChange(v === "all" || v === null ? "" : v)}>
      <SelectTrigger className="w-[180px]">
        <SelectValue placeholder="All Languages" />
      </SelectTrigger>
      <SelectContent>
        <SelectItem value="all">All Languages</SelectItem>
        {languages.map((lang) => (
          <SelectItem key={lang} value={lang}>
            {lang}
          </SelectItem>
        ))}
      </SelectContent>
    </Select>
  );
}
