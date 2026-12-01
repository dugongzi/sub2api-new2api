import type { VideoModelPrices } from "@/types/group";

export const grokVideoPriceResolutions = [
  { key: "480p", label: "480p" },
  { key: "720p", label: "720p" },
  { key: "1080p", label: "1080p" },
] as const;

export const grokVideoPriceFamilies = [
  { key: "grok-imagine-video", label: "grok-imagine-video" },
  { key: "grok-imagine-video-1.5", label: "grok-imagine-video-1.5" },
] as const;

export type VideoModelPricesForm = Record<
  string,
  Record<string, number | string | null>
>;

const normalizeFamily = (value: string) => value.trim().toLowerCase();

const normalizePrice = (value: unknown): number | null => {
  if (value === null || value === undefined || value === "") return null;
  const price = Number(value);
  return Number.isFinite(price) && price >= 0 ? price : null;
};

const emptyTiers = () =>
  Object.fromEntries(grokVideoPriceResolutions.map(({ key }) => [key, null]));

// Keep unknown server families and resolutions editable so future backend additions survive a UI round-trip.
export const createVideoModelPricesForm = (
  prices?: VideoModelPrices | null,
): VideoModelPricesForm => {
  const form: VideoModelPricesForm = {};

  for (const [rawFamily, rawTiers] of Object.entries(prices ?? {})) {
    const family = normalizeFamily(rawFamily);
    if (!family || !rawTiers || typeof rawTiers !== "object") continue;
    form[family] = emptyTiers();
    for (const [rawResolution, rawPrice] of Object.entries(rawTiers)) {
      const price = normalizePrice(rawPrice);
      if (price !== null) form[family][rawResolution.trim().toLowerCase()] = price;
    }
  }

  for (const { key } of grokVideoPriceFamilies) {
    form[key] ??= emptyTiers();
  }
  return form;
};

export const serializeVideoModelPrices = (
  form: VideoModelPricesForm,
): VideoModelPrices => {
  const result: VideoModelPrices = {};
  for (const [rawFamily, tiers] of Object.entries(form)) {
    const family = normalizeFamily(rawFamily);
    if (!family || !tiers || typeof tiers !== "object") continue;

    const normalizedTiers: Record<string, number> = {};
    for (const [rawResolution, rawPrice] of Object.entries(tiers)) {
      const resolution = rawResolution.trim().toLowerCase();
      const price = normalizePrice(rawPrice);
      if (resolution && price !== null) normalizedTiers[resolution] = price;
    }
    if (Object.keys(normalizedTiers).length > 0) result[family] = normalizedTiers;
  }
  return result;
};

export const videoModelPriceFamilyRows = (form: VideoModelPricesForm) => {
  const known = new Set<string>(
    grokVideoPriceFamilies.map(({ key }) => key),
  );
  const extra = Object.keys(form)
    .map(normalizeFamily)
    .filter((family) => family && !known.has(family))
    .sort()
    .map((key) => ({ key, label: key }));
  return [...grokVideoPriceFamilies, ...extra];
};
