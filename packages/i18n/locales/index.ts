import { enUS } from './en-US'
import { zhCN } from './zh-CN'

export type { Messages } from './zh-CN'

export const messages = { 'zh-CN': zhCN, 'en-US': enUS }

export type Language = keyof typeof messages

export const languages: Array<{ value: Language; label: string }> = (Object.keys(messages) as Language[]).map((value) => ({ value, label: messages[value].name }))
