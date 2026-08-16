<script setup lang="ts">
import { ref } from 'vue'
import { NButton, NCard, NInput, NSpace } from 'naive-ui'
import { useRouter } from 'vue-router'
import { useSessionStore } from '../stores/session'
const email = ref('alice@cry025.local')
const password = ref('Gameforge-Demo-2026!')
const session = useSessionStore()
const router = useRouter()
async function submit() { await session.login(email.value, password.value); await router.push('/enterprises/10000000-0000-4000-8000-000000000001') }
</script>

<template><main class="login"><n-card title="园区企业入驻与访客预约平台"><n-space vertical size="large"><n-input v-model:value="email" placeholder="邮箱"/><n-input v-model:value="password" type="password" show-password-on="click" placeholder="密码"/><n-button type="primary" block :loading="session.loading" @click="submit">登录</n-button></n-space></n-card></main></template>
<style scoped>.login { max-width: 420px; margin: 15vh auto }</style>
