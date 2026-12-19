import type { TYPE_SORT_ORDER_OPTIONS } from "@/types/ui-options";

// REST returns download counts, so larger values are more popular.
export const comparePopularity = (
  countA: number | undefined,
  countB: number | undefined,
  order: TYPE_SORT_ORDER_OPTIONS
): number => {
  const a = countA ?? 0;
  const b = countB ?? 0;
  return order === "desc" ? b - a : a - b;
};
