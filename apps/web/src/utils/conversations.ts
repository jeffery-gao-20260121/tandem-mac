import type { MaybeRefOrGetter } from 'vue'
import { getGetConversationQueryOptions, getGetThinkingQueryOptions } from '@tandem/queries/api'
import { toValue } from 'vue'

const audited = { staleTime: Number.POSITIVE_INFINITY }

export const conversation = (session: MaybeRefOrGetter<string>) => getGetConversationQueryOptions(() => encodeURIComponent(toValue(session)), { query: audited })

export const thinking = (session: MaybeRefOrGetter<string>, turn: MaybeRefOrGetter<number>) => getGetThinkingQueryOptions(() => encodeURIComponent(toValue(session)), turn, { query: audited })
