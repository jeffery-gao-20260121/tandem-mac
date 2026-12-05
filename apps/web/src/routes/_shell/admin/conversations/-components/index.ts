import { defineAsyncComponent } from 'vue'

export { default as Exchange } from './Exchange.vue'
export * from './transcript'
export const Transcript = defineAsyncComponent(() => import('./Transcript.vue'))
