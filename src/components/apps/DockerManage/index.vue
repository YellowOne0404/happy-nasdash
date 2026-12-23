<script lang="ts" setup>
import { ref } from 'vue'
import { NCard, NTabPane, NTabs } from 'naive-ui'
import { Container, Image } from './components'

const activeTab = ref('container')
</script>

<template>
  <div class="h-full overflow-auto p-2">
    <NCard style="border-radius:10px;height: 100%;" size="small">
      <NTabs v-model:value="activeTab" type="line" animated>
        <NTabPane name="container" :tab="$t('apps.dockerManage.containerTab')">
          <div class="h-[calc(100vh-230px)] min-h-[300px]">
            <Container />
          </div>
        </NTabPane>
        <NTabPane name="image" :tab="$t('apps.dockerManage.imageTab')">
          <div class="h-[calc(100vh-230px)] min-h-[300px]">
            <Image />
          </div>
        </NTabPane>
      </NTabs>
    </NCard>
  </div>
</template>
