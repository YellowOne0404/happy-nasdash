<script setup lang="ts">
import { ref, watch } from 'vue'
import { NButton, NForm, NFormItem, NInput, NSelect, useMessage } from 'naive-ui'
import { RoundCardModal } from '@/components/common'
import { createContainer } from '@/api/docker/container'
import { apiRespErrMsg } from '@/utils/cmn/apiMessage'
import { t } from '@/locales'

const props = defineProps<{
  show: boolean
}>()

const emit = defineEmits<{
  (e: 'update:show', value: boolean): void
  (e: 'done'): void
}>()

const ms = useMessage()
const loading = ref(false)

const form = ref<Docker.Container.CreateReq>({
  name: '',
  image: '',
  ports: [],
  envs: [],
  volumes: [],
  restartPolicy: 'unless-stopped',
  networkMode: 'bridge',
})

const portsText = ref('')
const envsText = ref('')
const volumesText = ref('')

const restartPolicyOptions = ['no', 'always', 'on-failure', 'unless-stopped'].map(v => ({ label: v, value: v }))
const networkModeOptions = ['bridge', 'host', 'none'].map(v => ({ label: v, value: v }))

function textToLines(text: string): string[] {
  return text.split('\n').map(s => s.trim()).filter(s => s !== '')
}

async function handleSubmit() {
  if (!form.value.image.trim()) {
    ms.warning(t('form.required'))
    return
  }
  loading.value = true
  form.value.ports = textToLines(portsText.value)
  form.value.envs = textToLines(envsText.value)
  form.value.volumes = textToLines(volumesText.value)
  try {
    const { code, msg } = await createContainer(form.value)
    if (code !== 0) {
      ms.error(msg || t('common.failed'))
      return
    }
    ms.success(t('common.saveSuccess'))
    emit('update:show', false)
    emit('done')
  }
  catch (error) {
    apiRespErrMsg(error)
  }
  finally {
    loading.value = false
  }
}

watch(() => props.show, (v) => {
  if (v) {
    form.value = { name: '', image: '', ports: [], envs: [], volumes: [], restartPolicy: 'unless-stopped', networkMode: 'bridge' }
    portsText.value = ''
    envsText.value = ''
    volumesText.value = ''
  }
})
</script>

<template>
  <RoundCardModal
    :show="show" style="width: min(640px, 94vw);"
    :title="t('apps.dockerManage.createContainer')"
    @update:show="(v: boolean) => emit('update:show', v)"
  >
    <NForm label-placement="left" label-width="auto" size="small">
      <NFormItem :label="t('apps.dockerManage.name')" path="name">
        <NInput v-model:value="form.name" :placeholder="t('common.inputPlaceholder')" />
      </NFormItem>
      <NFormItem :label="t('apps.dockerManage.imageLabel')" path="image" :rule="{ required: true, message: t('form.required') }">
        <NInput v-model:value="form.image" placeholder="nginx:latest" />
      </NFormItem>
      <NFormItem :label="t('apps.dockerManage.ports')">
        <NInput v-model:value="portsText" type="textarea" :rows="2" :placeholder="t('apps.dockerManage.portsHelp')" />
      </NFormItem>
      <NFormItem :label="t('apps.dockerManage.mounts')">
        <NInput v-model:value="volumesText" type="textarea" :rows="2" :placeholder="t('apps.dockerManage.volumesHelp')" />
      </NFormItem>
      <NFormItem label="Env">
        <NInput v-model:value="envsText" type="textarea" :rows="2" :placeholder="t('apps.dockerManage.envsHelp')" />
      </NFormItem>
      <NFormItem :label="t('apps.dockerManage.restartPolicy')">
        <NSelect v-model:value="form.restartPolicy" :options="restartPolicyOptions" />
      </NFormItem>
      <NFormItem :label="t('apps.dockerManage.networkMode')">
        <NSelect v-model:value="form.networkMode" :options="networkModeOptions" />
      </NFormItem>
    </NForm>
    <div class="flex justify-end mt-3">
      <NButton type="success" size="small" :loading="loading" @click="handleSubmit">
        {{ $t('common.save') }}
      </NButton>
    </div>
  </RoundCardModal>
</template>
