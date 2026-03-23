import { Tabs, TabsList, TabsTrigger } from "@/components/ui/tabs";
import type { TrendingPeriod } from "@/types/api";

interface PeriodSelectorProps {
  value: TrendingPeriod;
  onChange: (period: TrendingPeriod) => void;
}

export function PeriodSelector({ value, onChange }: PeriodSelectorProps) {
  return (
    <Tabs value={value} onValueChange={(v) => onChange(v as TrendingPeriod)}>
      <TabsList>
        <TabsTrigger value="daily">Today</TabsTrigger>
        <TabsTrigger value="weekly">This week</TabsTrigger>
        <TabsTrigger value="monthly">This month</TabsTrigger>
      </TabsList>
    </Tabs>
  );
}
