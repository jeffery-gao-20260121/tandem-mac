import type { MaybeRefOrGetter, Ref } from 'vue'
import { code } from '@tandem/queries'
import { computed, toValue } from 'vue'
import { useI18n } from 'vue-i18n'

export function usePlaceholder(query: { isPending: Ref<boolean>; error: Ref<unknown> }, empty: MaybeRefOrGetter<string>) {
  const { t } = useI18n()
  return computed(() => {
    if (query.error.value) return t(`error.${code(query.error.value)}`)
    if (query.isPending.value) return t('ui.loading')
    return toValue(empty)
  })
}
