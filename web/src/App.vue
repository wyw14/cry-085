<script setup lang="ts">
import { onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import RepositoryTable from './components/RepositoryTable.vue'
import { useRepositories } from './stores/repositories'

const repositories = useRepositories()
onMounted(async () => {
  try { await repositories.load('org-demo') } catch { ElMessage.error('无法加载仓库列表') }
})
</script>

<template>
  <main class="shell">
    <header><h1>工作流治理</h1><span class="sub">cry-085 · Platform Engineering</span></header>
    <el-alert title="分支、评审和合并均受模板策略保护" type="info" :closable="false" />
    <RepositoryTable :items="repositories.items" :loading="repositories.loading" />
  </main>
</template>

<style scoped>
.shell { max-width: 1080px; margin: 0 auto; padding: 32px; color: #1f2937; }
header { display: flex; align-items: baseline; gap: 18px; margin-bottom: 24px; }
h1 { margin: 0; font-size: 28px; }
.sub { color: #64748b; }
</style>
