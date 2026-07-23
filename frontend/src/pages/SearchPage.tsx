import React, { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import type { SearchRequest } from '../types/domain'
import './SearchPage.css'

const SearchPage: React.FC = () => {
  const navigate = useNavigate()
  const [origin, setOrigin] = useState('')
  const [destinations, setDestinations] = useState('')
  const [departDate, setDepartDate] = useState('')
  const [returnDate, setReturnDate] = useState('')
  const [maxStops, setMaxStops] = useState(2)
  const [preference, setPreference] = useState<'cheapest' | 'fastest' | 'balanced'>('cheapest')
  const [cabinClass, setCabinClass] = useState<'economy' | 'business' | 'first'>('economy')

  const handleSearch = async (e: React.FormEvent) => {
    e.preventDefault()

    if (!origin || !destinations || !departDate) {
      alert('Please fill in all required fields')
      return
    }

    const searchParams: SearchRequest = {
      origin: origin.toUpperCase(),
      destinations: destinations.toUpperCase().split(',').map(d => d.trim()),
      depart_date: departDate,
      return_date: returnDate || undefined,
      max_stops: maxStops,
      preference_type: preference,
      cabin_class: cabinClass,
    }

    navigate('/results', { state: { searchParams } })
  }

  return (
    <div className="search-container">
      <header className="header">
        <h1>✈️ Itinero</h1>
        <p>Find your cheapest flights</p>
      </header>

      <form onSubmit={handleSearch} className="search-form">
        <div className="form-row">
          <div className="form-group">
            <label htmlFor="origin">From</label>
            <input
              id="origin"
              type="text"
              placeholder="e.g., JFK"
              value={origin}
              onChange={(e) => setOrigin(e.target.value)}
              required
            />
          </div>

          <div className="form-group">
            <label htmlFor="destinations">To (comma-separated)</label>
            <input
              id="destinations"
              type="text"
              placeholder="e.g., LAX, MIA, ORD"
              value={destinations}
              onChange={(e) => setDestinations(e.target.value)}
              required
            />
          </div>
        </div>

        <div className="form-row">
          <div className="form-group">
            <label htmlFor="departDate">Departure</label>
            <input
              id="departDate"
              type="date"
              value={departDate}
              onChange={(e) => setDepartDate(e.target.value)}
              required
            />
          </div>

          <div className="form-group">
            <label htmlFor="returnDate">Return (optional)</label>
            <input
              id="returnDate"
              type="date"
              value={returnDate}
              onChange={(e) => setReturnDate(e.target.value)}
            />
          </div>
        </div>

        <div className="form-row">
          <div className="form-group">
            <label htmlFor="maxStops">Max Stops</label>
            <select value={maxStops} onChange={(e) => setMaxStops(parseInt(e.target.value))}>
              <option value={0}>Direct only</option>
              <option value={1}>1 stop</option>
              <option value={2}>2 stops</option>
              <option value={3}>3+ stops</option>
            </select>
          </div>

          <div className="form-group">
            <label htmlFor="preference">Preference</label>
            <select
              value={preference}
              onChange={(e) => setPreference(e.target.value as any)}
            >
              <option value="cheapest">Cheapest</option>
              <option value="fastest">Fastest</option>
              <option value="balanced">Balanced</option>
            </select>
          </div>

          <div className="form-group">
            <label htmlFor="cabinClass">Class</label>
            <select
              value={cabinClass}
              onChange={(e) => setCabinClass(e.target.value as any)}
            >
              <option value="economy">Economy</option>
              <option value="business">Business</option>
              <option value="first">First</option>
            </select>
          </div>
        </div>

        <button type="submit" className="btn-search">Search Flights</button>
      </form>
    </div>
  )
}

export default SearchPage
