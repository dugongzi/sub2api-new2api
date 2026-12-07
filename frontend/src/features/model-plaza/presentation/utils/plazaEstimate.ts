// A deliberately approximate local character heuristic, not a model tokenizer.
// No network, storage, or prompt serialization is involved.
export function estimateTextTokens(text: string): number {
  let weight = 0
  for (const char of text) weight += char.codePointAt(0)! < 128 ? 0.25 : 1.5
  return Math.ceil(weight)
}
