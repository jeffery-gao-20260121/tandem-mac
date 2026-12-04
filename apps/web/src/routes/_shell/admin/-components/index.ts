import { defineAsyncComponent } from 'vue'

export const AssignDialog = defineAsyncComponent(() => import('./AssignDialog.vue'))
export const BindingDialog = defineAsyncComponent(() => import('./BindingDialog.vue'))
export { default as Bindings } from './Bindings.vue'
export const GroupDialog = defineAsyncComponent(() => import('./GroupDialog.vue'))
export const ImportDialog = defineAsyncComponent(() => import('./ImportDialog.vue'))
export { default as Matrix } from './Matrix.vue'
export const MemberDialog = defineAsyncComponent(() => import('./MemberDialog.vue'))
export const ProjectDialog = defineAsyncComponent(() => import('./ProjectDialog.vue'))
export const ResolveDialog = defineAsyncComponent(() => import('./ResolveDialog.vue'))
export const RoleDialog = defineAsyncComponent(() => import('./RoleDialog.vue'))
export { default as Settings } from './Settings.vue'
export const Thinking = defineAsyncComponent(() => import('./Thinking.vue'))
