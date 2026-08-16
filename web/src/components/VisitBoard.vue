<script setup lang="ts">
import { NCard, NGi, NGrid, NSpace, NTag } from 'naive-ui'
import type { Visit } from '../types'
defineProps<{ visits: Visit[] }>()
</script>

<template>
  <n-grid cols="1 s:2 l:3" responsive="screen" :x-gap="16" :y-gap="16">
    <n-gi v-for="visit in visits" :key="visit.id">
      <n-card class="visit-card">
        <template #header><strong>{{ visit.title }}</strong></template>
        <p>{{ visit.body }}</p>
        <n-space>
          <n-tag>{{ visit.visibility }}</n-tag>
          <n-tag type="success">{{ visit.status }}</n-tag>
        </n-space>
      </n-card>
    </n-gi>
  </n-grid>
</template>

<style scoped>.visit-card { min-height: 180px }</style>
