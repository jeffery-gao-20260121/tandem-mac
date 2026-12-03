import { useMatches } from '@tanstack/vue-router'
import { computed } from 'vue'

export function usePage() {
  const matches = useMatches()
  return computed(() => matches.value.map((match) => match.staticData.title).filter(Boolean).at(-1))
}
