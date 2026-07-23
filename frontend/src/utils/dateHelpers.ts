import { format, parseISO, differenceInHours, differenceInMinutes } from 'date-fns'

export const formatDate = (date: string | Date): string => {
  const d = typeof date === 'string' ? parseISO(date) : date
  return format(d, 'MMM dd, yyyy')
}

export const formatTime = (date: string | Date): string => {
  const d = typeof date === 'string' ? parseISO(date) : date
  return format(d, 'HH:mm')
}

export const formatDateTime = (date: string | Date): string => {
  const d = typeof date === 'string' ? parseISO(date) : date
  return format(d, 'MMM dd, yyyy HH:mm')
}

export const getDuration = (start: string | Date, end: string | Date): string => {
  const startDate = typeof start === 'string' ? parseISO(start) : start
  const endDate = typeof end === 'string' ? parseISO(end) : end

  const hours = differenceInHours(endDate, startDate)
  const minutes = differenceInMinutes(endDate, startDate) % 60

  if (hours === 0) {
    return `${minutes}m`
  }
  return `${hours}h ${minutes}m`
}

export const getLayoverTime = (arrival: string | Date, departure: string | Date): string => {
  const arr = typeof arrival === 'string' ? parseISO(arrival) : arrival
  const dep = typeof departure === 'string' ? parseISO(departure) : departure

  const minutes = differenceInMinutes(dep, arr)
  const hours = Math.floor(minutes / 60)
  const mins = minutes % 60

  if (hours === 0) {
    return `${mins}m`
  }
  return `${hours}h ${mins}m`
}
