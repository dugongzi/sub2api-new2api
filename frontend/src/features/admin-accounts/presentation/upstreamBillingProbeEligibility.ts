import type { AccountPlatform, AccountType } from "@/types";

const UPSTREAM_BILLING_PROBE_PLATFORMS = new Set<AccountPlatform>([
  "openai",
  "anthropic",
  "gemini",
  "antigravity",
  "grok",
  "typesafe",
]);

export const isUpstreamBillingProbeEligible = (
  platform: AccountPlatform,
  type: AccountType,
): boolean =>
  type === "apikey" && UPSTREAM_BILLING_PROBE_PLATFORMS.has(platform);

export const areUpstreamBillingProbeTargetsEligible = (
  platforms: AccountPlatform[],
  types: AccountType[],
): boolean =>
  platforms.length > 0 &&
  types.length > 0 &&
  platforms.every((platform) => UPSTREAM_BILLING_PROBE_PLATFORMS.has(platform)) &&
  types.every((type) => type === "apikey");

// A stored credential can only preview its original connection.
export function editGroupSource(account: { id: number; platform: string; proxy_id?: number | null } | null,
  baseUrl: string, savedBaseUrl: string, key: string, proxyId: number | null) {
  if (!account) return null
  if (key.trim() && baseUrl.trim()) {
    return { platform: account.platform, base_url: baseUrl.trim(), api_key: key.trim(), proxy_id: proxyId }
  }
  return !key.trim() && baseUrl === savedBaseUrl && proxyId === account.proxy_id ? { account_id: account.id } : null
}
