// src/types.ts
export interface MarketItemInfo {
  resource: string;
  quantity: number;
  cost: number;
  id: number;
  seller: string;
  honorLevel: number;
}

export interface RawResource {
  Type: number;
  Amount: number;
}
export interface Resource {
  type: string;
  amount: number;
}

export interface BootStrapBuilding {
  citizens: number;
  name: string;
  description: string;
  price: RawResource[];
  resources: RawResource[];
  footprint: number;
}

export interface WorldStatus {
  ownedBuildings: { name: string; citizens: number }[];
  notOwnedBuildings: string[];
  privateResources: Record<string, number>;
  globalResources: Record<string, number>;
  globalLimitedResources: Record<string, number>;
  leaderboard: LeaderboardUser[];
  honor: honor;
}

export interface honor {
  honorLevel: number;
  honorValue: number;
  title: string;
}

export interface LeaderboardUser {
  username: string;
  score: number;
  online: boolean;
}

export interface BootStrap {
  strapBuildings: BootStrapBuilding[];
  worldStatus: WorldStatus;
  myMarketItems: MarketItemInfo[];
  globalMarketItems: MarketItemInfo[];
  resourceValues: Record<string, number>;
}

export interface OverlayBuilding {
  name: string;
  image: string;
  description: string;
  price: Resource[];
  tick: Resource[];
  citizens: number;
  footprint: number;
}

export interface ChatMessage {
  sender: string;
  receiver: string;
  content: string;
}
