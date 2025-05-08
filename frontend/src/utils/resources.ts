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

export function sortPrivateResources(privateResources: Record<string, number>) {
  const cityResources: Record<string, number> = {};
  const limitedResources: Record<string, number> = {};
  const climateResources: Record<string, number> = {};

  const limitedTypes = ["Tree", "Steel", "Coal", "Water"];
  const climateTypes = ["CarbonFootprint", "Pollution"];

  for (const [key, val] of Object.entries(privateResources)) {
    if (limitedTypes.includes(key)) {
      limitedResources[key] = val;
    } else if (climateTypes.includes(key)) {
      climateResources[key] = val;
    } else {
      cityResources[key] = val;
    }
  }

  return { cityResources, limitedResources, climateResources };
}
