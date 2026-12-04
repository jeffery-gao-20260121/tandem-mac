import type { MaybeRefOrGetter } from 'vue'
import { code } from '@tandem/queries'
import { computed, toValue } from 'vue'
import { useI18n } from 'vue-i18n'

export function usePanel(data: MaybeRefOrGetter<unknown>, error: MaybeRefOrGetter<unknown>) {
  const { t } = useI18n()
  const loading = computed(() => !toValue(data) && !toValue(error))
  const failure = computed(() => {
    const value = toValue(error)
    return !toValue(data) && value ? t(`error.${code(value)}`) : undefined
  })
  const message = (empty: boolean) => failure.value ?? (empty ? t('report.quiet') : undefined)
  return { loading, failure, message }
}
