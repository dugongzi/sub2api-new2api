import { expect, it } from 'vitest'
import { getModelsByPlatform } from '../presentation/composables/useModelWhitelist'

const defaults = {
  kimi: ['kimi-k3.1-pro', 'kimi-k3.1-pro-highspeed', 'kimi-k3', 'kimi-k2.7-code', 'kimi-k2.7-code-highspeed', 'kimi-k2.6'],
  zhipu: ['glm-5.3', 'glm-5.3-flash', 'glm-5.3-flashx', 'glm-5.2', 'glm-5.1', 'glm-5', 'glm-4.7', 'glm-4.6'],
  deepseek: ['deepseek-flash', 'deepseek-v4-pro', 'deepseek-v4-flash', 'deepseek-v4-flash-vision-exp'],
  minimax: ['MiniMax-M3', 'MiniMax-M3.1-Flash', 'MiniMax-M2.7', 'MiniMax-M2.5'],
}

it.each(Object.entries(defaults))('offers all %s gateway defaults in the whitelist', (platform, models) => {
  expect(getModelsByPlatform(platform)).toEqual(expect.arrayContaining(models))
})

it('offers GLM 5.4 as an optional whitelist model', () => {
  expect(getModelsByPlatform('zhipu')).toContain('glm-5.4')
})
