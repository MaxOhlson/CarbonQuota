import type { RawResource, Resource } from "@/types";

const names: Record<number, string> = {
  0: "Oil",
  1: "Citizens",
  2: "Money",
  3: "Tree",
  4: "Steel",
  5: "Electricity",
  6: "Water",
  7: "Pollution",
  8: "Carbonfootprint",
  9: "Environment",
  10: "Coal",
};

export function normalise(arr: RawResource[]): Resource[] {
  return arr.map((r) => ({
    type: names[r.Type] ?? `#${r.Type}`,
    amount: r.Amount,
  }));
}
