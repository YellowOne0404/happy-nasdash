<script setup lang="ts">
import { ref, watch } from 'vue'
import { NButton, NInputNumber, NSpin } from 'naive-ui'
import { RoundCardModal } from '@/components/common'
import { getContainerLogs } from '@/api/docker/container'
import { apiRespErrMsg } from '@/utils/cmn/apiMessage'
import { t } from '@/locales'

const props = defineProps<{
  show: boolean
  container: Docker.Container.Info | null
}>()

const emit = defineEmits<{
  (e: 'update:show', value: boolean): void
}>()

const logs = ref('')
const loading = ref(false)
const tail = ref(300)

async function loadLogs() {
  if (!props.container)
    return
  loading.value = true
  try {
    const { data } = await getContainerLogs(props.container.id, tail.value)
    logs.value = data.logs || ''
  }
  catch (error) {
    apiRespErrMsg(error)
  }
  loading.value = false
}

watch(() => props.show, (v) => {
  if (v) {
    logs.value = ''
    loadLogs()
  }
})
</script>

<template>
  <RoundCardModal
    :show="show" style="width: min(900px, 94vw);"
    :title="`${t('apps.dockerManage.logs')} - ${container?.name || ''}`"
    @update:show="(v: boolean) => emit('update:show', v)"
  >
    <div class="flex items-center gap-2 mb-2">
      <span class="text-sm">{{ t('apps.dockerManage.logsTail') }}</span>
      <NInputNumber v-model:value="tail" size="small" :min="10" :max="10000" :step="100" style="width: 120px" />
      <NButton size="small" :loading="loading" @click="loadLogs">
        {{ $t('common.refresh') }}
      </NButton>
    </div>
    <NSpin :show="loading">
      <pre class="bg-black text-green-400 text-xs rounded p-2 h-[50vh] overflow-auto whitespace-pre-wrap">{{ logs || t('apps.dockerManage.logsEmpty') }}</pre>
    </NSpin>
  </RoundCardModal>
</template>
