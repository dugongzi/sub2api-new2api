import { describe, expect, it } from "vitest";
import {
  createVideoModelPricesForm,
  serializeVideoModelPrices,
} from "./groupsVideoModelPricing";

describe("group video model pricing form codec", () => {
  it("hydrates explicit zero and preserves unknown model families and tiers", () => {
    const form = createVideoModelPricesForm({
      "Grok-Imagine-Video": { "480P": 0, "720P": 0.07 },
      "future-video-family": { custom: 0.125 },
    });

    expect(form["grok-imagine-video"]).toMatchObject({
      "480p": 0,
      "720p": 0.07,
      "1080p": null,
    });
    expect(form["future-video-family"].custom).toBe(0.125);
    expect(serializeVideoModelPrices(form)).toEqual({
      "grok-imagine-video": { "480p": 0, "720p": 0.07 },
      "future-video-family": { custom: 0.125 },
    });
  });

  it("serializes empty cells away and represents clearing every model price as an empty map", () => {
    const form = createVideoModelPricesForm({
      "grok-imagine-video": { "480p": 0, "720p": 0.07 },
    });
    form["grok-imagine-video"]["480p"] = "";
    form["grok-imagine-video"]["720p"] = null;
    form["grok-imagine-video-1.5"]["480p"] = "";

    expect(serializeVideoModelPrices(form)).toEqual({});
    expect(serializeVideoModelPrices(createVideoModelPricesForm())).toEqual({});
  });
});
