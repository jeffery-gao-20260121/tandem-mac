import { defineAsyncComponent } from 'vue'

export * from './consumption'
export const ExclusionDialog = defineAsyncComponent(() => import('./ExclusionDialog.vue'))
export const OrganizationDialog = defineAsyncComponent(() => import('./OrganizationDialog.vue'))
export const RecomputeDialog = defineAsyncComponent(() => import('./RecomputeDialog.vue'))
