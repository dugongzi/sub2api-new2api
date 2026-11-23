import type { GroupPlatform } from "@/types/group";

export function supportsGroupOpenAIFast(platform: GroupPlatform): boolean {
  return platform === "openai" || platform === "composite";
}

export function normalizeGroupOpenAIFast(
  platform: GroupPlatform,
  enabled: boolean,
): boolean {
  return supportsGroupOpenAIFast(platform) && enabled;
}
