import axios from 'axios'

const API_URL = 'http://localhost:8080'

const client = axios.create({
  baseURL: API_URL,
  headers: {
    'Content-Type': 'application/json',
  },
})

export const searchFlights = async (searchParams: any) => {
  const response = await client.post('/api/v1/search', searchParams)
  return response.data
}

export const getFlights = async (origin: string, destination: string, date: string) => {
  const response = await client.get('/api/v1/flights', {
    params: {
      origin,
      destination,
      date,
    },
  })
  return response.data
}

export const getRoute = async (routeId: string) => {
  const response = await client.get(`/api/v1/routes/${routeId}`)
  return response.data
}

export const getPriceHistory = async (routeId: string) => {
  const response = await client.get(`/api/v1/price-history/${routeId}`)
  return response.data
}

export default client
