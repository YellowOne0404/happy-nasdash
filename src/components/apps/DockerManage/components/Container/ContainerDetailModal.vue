<script setup lang="ts">
import { ref, watch } from 'vue'
import { NDescriptions, NDescriptionsItem, NSpin, NTag } from 'naive-ui'
import { RoundCardModal } from '@/components/common'
import { getContainerInspect } from '@/api/docker/container'
import { apiRespErrMsg } from '@/utils/cmn/apiMessage'
import { t } from '@/locales'

const props = defineProps<{
  show: boolean
  container: Docker.Container.Info | null
}>()

const emit = defineEmits<{
  (e: 'update:show', value: boolean): void
}>()

const loading = ref(false)
const info = ref<Docker.Container.InspectInfo | null>(null)

async function loadDetail() {
  if (!props.container)
    return
  loading.value = true
  try {
    const { data } = await getContainerInspect(props.container.id)
    info.value = data
  }
  catch (error) {
    apiRespErrMsg(error)
  }
  loading.value = false
}

function formatPorts(ports: Docker.Container.Port[]): string {
  return ports.map(p => `${p.type} ${p.ip || '0.0.0.0'}:${p.publicPort} => ${p.privatePort}`).join(', ') || '-'
}

watch(() => props.show, (v) => {
  if (v) {
    info.value = null
    loadDetail()
  }
})
</script>

<template>
  <RoundCardModal
    :show="show" style="width: min(800px, 94vw);"
    :title="`${t('apps.dockerManage.detail')} - ${container?.name || ''}`"
    @update:show="(v: boolean) => emit('update:show', v)"
  >
    <NSpin :show="loading">
      <div class="max-h-[60vh] overflow-auto">
        <NDescriptions v-if="info" bordered :column="1" size="small" label-placement="left">
          <NDescriptionsItem :label="t('apps.dockerManage.idLabel')">{{ info.id }}</NDescriptionsItem>
          <NDescriptionsItem :label="t('apps.dockerManage.imageName')">{{ info.image }}</NDescriptionsItem>
          <NDescriptionsItem :label="t('apps.dockerManage.state')">
            <NTag size="small" :bordered="false">{{ info.state }}</NTag>
          </NDescriptionsItem>
          <NDescriptionsItem :label="t('apps.dockerManage.createTimeLabel')">{{ info.createTime }}</NDescriptionsItem>
          <NDescriptionsItem :label="t('apps.dockerManage.commandLabel')">{{ info.command || '-' }}</NDescriptionsItem>
          <NDescriptionsItem :label="t('apps.dockerManage.restartPolicy')">{{ info.restartPolicy }}</NDescriptionsItem>
          <NDescriptionsItem :label="t('apps.dockerManage.networkMode')">{{ info.networkMode }}</NDescriptionsItem>
          <NDescriptionsItem :label="t('apps.dockerManage.ports')">{{ formatPorts(info.ports) }}</NDescriptionsItem>
          <NDescriptionsItem :label="t('apps.dockerManage.mounts')">
            {{ info.mounts?.length ? info.mounts.join(', ') : '-' }}
          </NDescriptionsItem>
          <NDescriptionsItem label="Env">
            <div class="text-xs">{{ info.env?.length ? info.env.join('\n') : '-' }}</div>
          </NDescriptionsItem>
        </NDescriptions>
      </div>
    </NSpin>
  </RoundCardModal>
</template>
