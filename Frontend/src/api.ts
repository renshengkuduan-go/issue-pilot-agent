import type { GitHubStatus, Task } from './types'

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const response = await fetch(path, { ...init, headers: { 'Content-Type': 'application/json', ...init?.headers } })
  const payload = await response.json().catch(() => ({}))
  if (!response.ok) throw new Error(payload.error || `请求失败 (${response.status})`)
  return payload as T
}

export const api = {
  createTask: (title: string, body: string) => request<Task>('/api/v1/tasks', { method: 'POST', body: JSON.stringify({ title, body }) }),
  importGitHubIssue: (url: string) => request<Task>('/api/v1/github/issues/import', { method: 'POST', body: JSON.stringify({ url }) }),
  githubStatus: () => request<GitHubStatus>('/api/v1/github/status'),
  getTask: (id: string) => request<Task>(`/api/v1/tasks/${id}`),
  approveTask: (id: string) => request<Task>(`/api/v1/tasks/${id}/approve`, { method: 'POST' }),
  health: () => request<{ status: string }>('/health'),
}
