<script setup lang="ts">
import { h, onMounted, ref } from 'vue'
import { NButton, NCheckbox, NDataTable, NEllipsis, NInput, NTag, useDialog, useMessage } from 'naive-ui'
import type { DataTableColumns } from 'naive-ui'
import { getList as getImageListApi, pull as pullImageApi, remove as removeImageApi } from '@/api/docker/image'
import { apiRespErrMsg } from '@/utils/cmn/apiMessage'
import { t } from '@/locales'

const ms = useMessage()
const dialog = useDialog()
const loading = ref(false)
const imageList = ref<Docker.Image.Info[]>([])
const pullImageName = ref('')
const pullLoading = ref(false)
const removeForce = ref(false)

function formatSize(size: number): string {
  if (size >= 1024 * 1024 * 1024)
    return `${(size / 1024 / 1024 / 1024).toFixed(2)} GB`
  if (size >= 1024 * 1024)
    return `${(size / 1024 / 1024).toFixed(2)} MB`
  if (size >= 1024)
    return `${(size / 1024).toFixed(2)} KB`
  return `${size} B`
}

function createColumns(): DataTableColumns<Docker.Image.Info> {
  return [
    {
      title: t('apps.dockerManage.imageTags'),
      key: 'tags',
      minWidth: 300,
      render(row) {
        if (!row.tags.length)
          return h(NTag, { size: 'small', bordered: false }, { default: () => '<none>' })
        return h('div', row.tags.map(tag => h(NTag, { size: 'small', type: 'info', bordered: false, style: { margin: '0 2px' } }, { default: () => tag })))
      },
    },
    {
      title: 'ID',
      key: 'id',
      width: 180,
      render(row) {
        return h(NEllipsis, { style: 'max-width:170px' }, { default: () => row.id.replace('sha256:', '') })
      },
    },
    {
      title: t('apps.dockerManage.imageSize'),
      key: 'size',
      width: 120,
      render(row) {
        return formatSize(row.size)
      },
    },
    {
      title: t('apps.dockerManage.createTimeLabel'),
      key: 'createTime',
      width: 170,
    },
    {
      title: t('apps.dockerManage.action'),
      key: 'action',
      width: 90,
      align: 'center',
      render(row) {
        return h(NButton, {
          size: 'tiny',
          type: 'error',
          quaternary: true,
          onClick: () => handleRemove(row),
        }, { default: () => t('common.delete') })
      },
    },
  ]
}

const columns = createColumns()

async function refreshImageList() {
  loading.value = true
  try {
    const { data } = await getImageListApi<Common.ListResponse<Docker.Image.Info[]>>()
    imageList.value = data.list || []
  }
  catch (error) {
    apiRespErrMsg(error)
  }
  loading.value = false
}

async function handlePull() {
  if (!pullImageName.value.trim()) {
    ms.warning(t('form.required'))
    return
  }
  pullLoading.value = true
  try {
    const { code, msg } = await pullImageApi<Common.Response>(pullImageName.value.trim())
    if (code !== 0) {
      ms.error(msg || t('common.failed'))
      return
    }
    ms.success(t('common.saveSuccess'))
    pullImageName.value = ''
    refreshImageList()
  }
  catch (error) {
    apiRespErrMsg(error)
  }
  finally {
    pullLoading.value = false
  }
}

function handleRemove(row: Docker.Image.Info) {
  removeForce.value = false
  dialog.warning({
    title: t('common.warning'),
    content: () => h('div', [
      h('div', { style: 'margin-bottom:8px' }, t('apps.dockerManage.imageRemoveConfirm', { name: row.tags.join(', ') || row.id })),
      h(NCheckbox, {
        checked: removeForce.value,
        'onUpdate:checked': (v: boolean) => { removeForce.value = v },
      }, { default: () => t('apps.dockerManage.imageRemoveForce') }),
    ]),
    positiveText: t('common.delete'),
    negativeText: t('common.cancel'),
    onPositiveClick: async () => {
      try {
        const { code, msg } = await removeImageApi<Common.Response>(row.id, removeForce.value)
        if (code !== 0) {
          ms.error(msg || t('common.failed'))
          return
        }
        ms.success(t('common.deleteSuccess'))
        refreshImageList()
      }
      catch (error) {
        apiRespErrMsg(error)
      }
    },
  })
}

onMounted(() => {
  refreshImageList()
})
</script>

<template>
  <div class="h-full overflow-auto">
    <div class="flex flex-col h-full gap-2">
      <div class="flex items-center gap-2">
        <NInput
          v-model:value="pullImageName" size="small" style="max-width: 320px;"
          :placeholder="t('apps.dockerManage.imageLabel')" @keyup.enter="handlePull"
        />
        <NButton size="small" type="success" :loading="pullLoading" @click="handlePull">
          {{ t('apps.dockerManage.pullImage') }}
        </NButton>
        <NButton size="small" @click="refreshImageList">
          {{ $t('common.refresh') }}
        </NButton>
      </div>
      <div class="h-full flex">
        <NDataTable
          flex-height
          :bordered="false"
          size="small"
          :data="imageList"
          :columns="columns"
          :loading="loading"
          :scroll-x="900"
        />
      </div>
    </div>
  </div>
</template>
