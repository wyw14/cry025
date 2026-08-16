<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { NDescriptions, NDescriptionsItem } from 'naive-ui'
import { api } from '../services/api'
const stats = ref<Record<string, unknown>>({})
onMounted(async () => { stats.value = (await api.get('/admin/stats')).data })
</script>
<template><main><h1>园区运营统计</h1><n-descriptions bordered><n-descriptions-item v-for="(value,key) in stats" :key="key" :label="String(key)">{{ value }}</n-descriptions-item></n-descriptions></main></template>
<style scoped>main { padding:24px }</style>
