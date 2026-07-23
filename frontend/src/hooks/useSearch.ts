import { useState, useCallback } from 'react'
import { searchFlights } from '../services/api'
import type { SearchRequest, SearchResult } from '../types/domain'

interface UseSearchReturn {
  results: SearchResult | null
  loading: boolean
  error: string | null
  search: (params: SearchRequest) => Promise<void>
}

export const useSearch = (): UseSearchReturn => {
  const [results, setResults] = useState<SearchResult | null>(null)
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)

  const search = useCallback(async (params: SearchRequest) => {
    setLoading(true)
    setError(null)

    try {
      const data = await searchFlights(params)
      setResults(data)
    } catch (err) {
      const message = err instanceof Error ? err.message : 'Search failed'
      setError(message)
    } finally {
      setLoading(false)
    }
  }, [])

  return { results, loading, error, search }
}
