import type { SettingType } from '@tandem/models/api'

const version = /^\d+\.\d+\.\d+$/

export function check(type: SettingType, value: unknown) {
  switch (type.type) {
    case 'bool':
      return typeof value === 'boolean'
    case 'integer':
    case 'number':
      return (
        typeof value === 'number' &&
        Number.isFinite(value) &&
        (type.type === 'number' || Number.isInteger(value)) &&
        (type.minimum === null || value > type.minimum || (!type.exclusive_minimum && value === type.minimum)) &&
        (type.maximum === null || value <= type.maximum)
      )
    case 'enum':
      return typeof value === 'string' && type.options.includes(value)
    case 'timezone':
      return typeof value === 'string' && Intl.supportedValuesOf('timeZone').concat('UTC').includes(value)
    case 'version':
      return typeof value === 'string' && version.test(value)
    default:
      return typeof value === 'string'
  }
}
