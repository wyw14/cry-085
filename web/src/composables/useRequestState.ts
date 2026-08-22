import { ref } from 'vue'

export function useRequestState() {
  const pending = ref(false)
  const error = ref<string | null>(null)
  async function run<T>(operation: () => Promise<T>): Promise<T> {
    pending.value = true; error.value = null
    try { return await operation() } catch (cause) { error.value = cause instanceof Error ? cause.message : '请求失败'; throw cause } finally { pending.value = false }
  }
  return { pending, error, run }
}
