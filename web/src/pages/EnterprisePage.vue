<script setup lang="ts">
import { onMounted } from 'vue'
import { NInput } from 'naive-ui'
import { useRoute } from 'vue-router'
import VisitBoard from '../components/VisitBoard.vue'
import { useVisitsStore } from '../stores/visits'
const route = useRoute()
const visits = useVisitsStore()
onMounted(() => visits.search(String(route.params.id)))
</script>

<template><main><header><h1>企业访客预约</h1><n-input class="search" v-model:value="visits.query" placeholder="搜索访客、事由或状态" @keyup.enter="visits.search(String(route.params.id))"/></header><VisitBoard :visits="visits.items"/></main></template>
<style scoped>main { padding: 24px } header { display:flex; gap:24px; align-items:center; margin-bottom:24px } .search { max-width: 520px }</style>
