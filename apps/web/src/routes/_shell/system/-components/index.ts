import { defineAsyncComponent } from 'vue'

export * from './consumption'
export const OrganizationDialog = defineAsyncComponent(() => import('./OrganizationDialog.vue'))
export const RecomputeDialog = defineAsyncComponent(() => import('./RecomputeDialog.vue'))
