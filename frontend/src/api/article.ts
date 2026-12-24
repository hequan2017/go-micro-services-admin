import { http } from './request'
import type { Article, ArticleCreateReq, ArticleListReq, ArticleUpdateReq, PageResp } from '@/types'

export function listArticles(params: ArticleListReq) {
  return http.get<PageResp<Article>>('/articles', { params })
}

export function getArticle(id: number) {
  return http.get<{ article: Article }>(`/articles/${id}`)
}

export function createArticle(data: ArticleCreateReq) {
  return http.post<{ id: number }>('/articles', data)
}

export function updateArticle({ id, ...data }: ArticleUpdateReq) {
  return http.put<void>(`/articles/${id}`, data)
}

export function deleteArticle(id: number) {
  return http.delete<void>(`/articles/${id}`)
}
