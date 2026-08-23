<script setup lang="ts">
defineProps<{items: Array<{id: string; name: string; default_branch: string; connected: boolean}>; loading: boolean}>()
</script>

<template>
  <el-table :data="items" v-loading="loading" stripe>
    <el-table-column prop="name" label="代码库" />
    <el-table-column prop="default_branch" label="默认分支" width="180" />
    <el-table-column label="连接状态" width="160"><template #default="scope"><el-tag :type="scope.row.connected ? 'success' : 'danger'">{{ scope.row.connected ? '已连接' : '断开' }}</el-tag></template></el-table-column>
  </el-table>
</template>
