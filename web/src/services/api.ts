export type Repository = { id: string; name: string; default_branch: string; connected: boolean }
export async function listRepositories(organization: string): Promise<Repository[]> {
  const response = await fetch(`/api/v1/repositories?organization=${encodeURIComponent(organization)}&limit=20`)
  if (!response.ok) throw new Error('repository request failed')
  const body = await response.json() as {items: Repository[]}
  return body.items
}
