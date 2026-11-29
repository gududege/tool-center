import type { PluginSummaryDto } from '../types'

export function createMockPlugin(
  overrides: Partial<PluginSummaryDto> = {},
): PluginSummaryDto {
  return {
    id: 'tia-export',
    name: 'TIA Portal Export',
    name_cn: 'TIA Portal 导出',
    navigation: {
      group: ['Industrial Automation', 'TIA Portal'],
      group_cn: ['工业自动化', 'TIA Portal'],
    },
    ...overrides,
  }
}

export function createMockPlugins(count: number = 3): PluginSummaryDto[] {
  return Array.from({ length: count }, (_, i) =>
    createMockPlugin({
      id: `plugin-${i}`,
      name: `Plugin ${i}`,
      navigation: {
        group: i % 2 === 0 ? ['Group A'] : ['Group B', 'Subgroup'],
        group_cn: i % 2 === 0 ? ['分组 A'] : ['分组 B', '子分组'],
      },
    }),
  )
}

/** Represents the exact JSON shape that Wails Go backend sends */
export const RAW_WAILS_PLUGIN_RESPONSE = [
  {
    id: 'tia-export',
    name: 'TIA Portal Export',
    name_cn: 'TIA Portal 导出',
    navigation: {
      group: ['Industrial Automation', 'TIA Portal'],
      group_cn: ['工业自动化', 'TIA Portal'],
    },
  },
]
