export type BranchState = 'draft' | 'ready' | 'active' | 'closed'
export type MergeState = 'draft' | 'open' | 'review' | 'approved' | 'merged' | 'closed'
export type PolicyResult = { allowed: boolean; reasons: string[] }
