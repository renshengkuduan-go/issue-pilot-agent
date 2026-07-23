export type TaskStatus = 'PENDING' | 'CLASSIFYING' | 'ANALYZING' | 'WAITING_APPROVAL' | 'PUBLISHING' | 'COMPLETED' | 'FAILED'

export interface Task {
  id: string
  source_url?: string
  repo_owner?: string
  repo_name?: string
  issue_number?: number
  published_comment_url?: string
  issue_title: string
  issue_body: string
  status: TaskStatus
  category?: string
  priority?: string
  summary?: string
  analysis?: string
  approved: boolean
  error_message?: string
  version: number
  created_at: string
  updated_at: string
  completed_at?: string
}

export interface GitHubStatus { configured: boolean }

export interface TaskReference { id: string; title: string; createdAt: string }
