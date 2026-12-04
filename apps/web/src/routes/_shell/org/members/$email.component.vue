<script setup lang="ts">
import { ArrowLeft, Ellipsis, VenetianMask } from '@lucide/vue'
import { Page } from '@tandem/components'
import { useGetOrgMemberReport, useListOrgMembers } from '@tandem/queries/api'
import { Badge } from '@tandem/shadcn/components/badge'
import { Button } from '@tandem/shadcn/components/button'
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuTrigger } from '@tandem/shadcn/components/dropdown-menu'
import { getRouteApi, Link } from '@tanstack/vue-router'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useCrumb } from '../../-components'
import { Range, Usage } from '../../../../components'
import { useIdentity, useImpersonation, useNames } from '../../../../composables'

const route = getRouteApi('/_shell/org/members/$email')
const search = route.useSearch()
const params = route.useParams()
const navigate = route.useNavigate()

const { t } = useI18n()
const { trail, scope } = useNames()
const { me } = useIdentity()
const { impersonate } = useImpersonation()

const { data } = useListOrgMembers(() => ({ scope: search.value.scope || undefined, range: search.value.range, q: params.value.email, limit: 10 }))
const { data: report } = useGetOrgMemberReport(() => encodeURIComponent(params.value.email), () => ({ scope: search.value.scope || undefined, range: search.value.range }))

const member = computed(() => data.value?.items.find((item) => item.email === params.value.email))
const title = computed(() => member.value?.name ?? params.value.email)
const current = computed(() => search.value.scope || data.value?.scope)

useCrumb(title)
</script>

<template>
  <Page :title="title" :description="member ? `${trail(member.unit)} · ${member.email}` : params.email">
    <template #actions>
      <Badge variant="gray" v-if="current">
        {{ t('person.within', { scope: scope(current) }) }}
      </Badge>
      <Badge variant="gray">{{ t('person.readonly') }}</Badge>
      <Button variant="ghost" size="sm" class="font-normal" as-child>
        <Link to="/org/members" :search="{ scope: search.scope, range: search.range }">
          <ArrowLeft />
          {{ t('person.back') }}
        </Link>
      </Button>
      <DropdownMenu v-if="me?.admin && me.organization">
        <DropdownMenuTrigger as-child>
          <Button variant="outline" size="icon-sm" :aria-label="t('ui.actions')">
            <Ellipsis />
          </Button>
        </DropdownMenuTrigger>
        <DropdownMenuContent align="end">
          <DropdownMenuItem :disabled="params.email === me.member?.email" @select="impersonate({ organization: me.organization.id, member: params.email })">
            <VenetianMask />
            {{ t('impersonation.view') }}
          </DropdownMenuItem>
        </DropdownMenuContent>
      </DropdownMenu>
    </template>

    <template #filters>
      <Range :model-value="search.range" :span="report?.range" @update:model-value="(range) => navigate({ search: (previous) => ({ ...previous, range }), replace: true })" />
    </template>

    <Usage :key="params.email" :range="search.range" :email="params.email" :scope="search.scope || undefined" />
  </Page>
</template>
