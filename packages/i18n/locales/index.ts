import type { Messages } from './zh-CN'

export type { Messages } from './zh-CN'

export const languages = [
  { value: 'zh-CN', label: '简体中文' },
  { value: 'en-US', label: 'English' },
] as const

export type Language = (typeof languages)[number]['value']

export const load = (language: Language): Promise<Messages> => (language === 'en-US' ? import('./en-US').then((module) => module.enUS) : import('./zh-CN').then((module) => module.zhCN))
