import { defineStore } from 'pinia'
import { listRepositories, type Repository } from '../services/api'

export const useRepositories = defineStore('repositories', {
  state: () => ({ items: [] as Repository[], loading: false }),
  actions: {
    async load(organization: string) {
      this.loading = true
      try { this.items = await listRepositories(organization) } finally { this.loading = false }
    },
  },
})
