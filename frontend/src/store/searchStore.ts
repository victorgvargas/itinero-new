import { create } from 'zustand'
import type { SearchRequest, SearchResult } from '../types/domain'

interface SearchStore {
  searchParams: SearchRequest | null
  results: SearchResult | null
  loading: boolean
  error: string | null
  setSearchParams: (params: SearchRequest) => void
  setResults: (results: SearchResult) => void
  setLoading: (loading: boolean) => void
  setError: (error: string | null) => void
  clearSearch: () => void
}

export const useSearchStore = create<SearchStore>((set) => ({
  searchParams: null,
  results: null,
  loading: false,
  error: null,
  setSearchParams: (params) => set({ searchParams: params }),
  setResults: (results) => set({ results }),
  setLoading: (loading) => set({ loading }),
  setError: (error) => set({ error }),
  clearSearch: () => set({
    searchParams: null,
    results: null,
    loading: false,
    error: null,
  }),
}))
