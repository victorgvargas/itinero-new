export const formatPrice = (price: number, currency: string = 'USD'): string => {
  return new Intl.NumberFormat('en-US', {
    style: 'currency',
    currency: currency,
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  }).format(price)
}

export const formatPriceCompact = (price: number): string => {
  return `$${price.toFixed(2)}`
}

export const calculateSavings = (originalPrice: number, salePrice: number): number => {
  return ((originalPrice - salePrice) / originalPrice) * 100
}
