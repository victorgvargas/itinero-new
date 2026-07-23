import React, { useEffect } from 'react'
import { useLocation, useNavigate } from 'react-router-dom'
import { useSearch } from '../hooks/useSearch'
import type { SearchRequest } from '../types/domain'
import './ResultsPage.css'

const ResultsPage: React.FC = () => {
  const location = useLocation()
  const navigate = useNavigate()
  const { results, loading, error, search } = useSearch()

  const searchParams = location.state?.searchParams as SearchRequest | undefined

  useEffect(() => {
    if (!searchParams) {
      navigate('/')
      return
    }

    search(searchParams)
  }, [searchParams])

  if (!searchParams) {
    return null
  }

  if (loading) {
    return (
      <div className="results-container">
        <div className="spinner">Searching flights...</div>
      </div>
    )
  }

  if (error) {
    return (
      <div className="results-container">
        <div className="error-box">
          <h2>Error</h2>
          <p>{error}</p>
          <button onClick={() => navigate('/')}>Back to Search</button>
        </div>
      </div>
    )
  }

  if (!results || results.total_results === 0) {
    return (
      <div className="results-container">
        <div className="empty-box">
          <h2>No flights found</h2>
          <p>Try adjusting your search criteria</p>
          <button onClick={() => navigate('/')}>New Search</button>
        </div>
      </div>
    )
  }

  return (
    <div className="results-container">
      <header className="results-header">
        <button onClick={() => navigate('/')} className="btn-back">← Back</button>
        <div>
          <h1>Flight Results</h1>
          <p>{results.total_results} flights found ({results.execution_time_ms}ms)</p>
        </div>
      </header>

      <div className="routes-grid">
        {results.routes.map((route) => (
          <div key={route.id} className="route-card">
            <div className="route-header">
              <div className="price-badge">${route.total_price.toFixed(2)}</div>
              <div className="meta">
                <span className="stops">{route.stops_count} stops</span>
                <span className="duration">{Math.floor(route.total_duration_minutes / 60)}h {route.total_duration_minutes % 60}m</span>
              </div>
            </div>

            <div className="route-flights">
              {route.flights.map((flight, idx) => (
                <div key={flight.id} className="flight-item">
                  <div className="flight-route">
                    <div className="airport">
                      <div className="code">{flight.origin.code}</div>
                      <div className="time">
                        {new Date(flight.departureTime).toLocaleTimeString([], {
                          hour: '2-digit',
                          minute: '2-digit',
                        })}
                      </div>
                    </div>

                    <div className="connection">
                      <div className="line"></div>
                      <div className="airline">{flight.airline.code}</div>
                    </div>

                    <div className="airport">
                      <div className="code">{flight.destination.code}</div>
                      <div className="time">
                        {new Date(flight.arrivalTime).toLocaleTimeString([], {
                          hour: '2-digit',
                          minute: '2-digit',
                        })}
                      </div>
                    </div>
                  </div>

                  {idx < route.flights.length - 1 && (
                    <div className="layover">
                      Layover in {flight.destination.city}
                    </div>
                  )}
                </div>
              ))}
            </div>

            <div className="route-footer">
              <button className="btn-details">View Details →</button>
            </div>
          </div>
        ))}
      </div>
    </div>
  )
}

export default ResultsPage
