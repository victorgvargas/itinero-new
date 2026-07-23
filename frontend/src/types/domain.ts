export interface Airport {
  id: number;
  code: string;
  name: string;
  city: string;
  country: string;
  latitude?: number;
  longitude?: number;
}

export interface Airline {
  id: number;
  code: string;
  name: string;
}

export interface Flight {
  id: string;
  airline: Airline;
  origin: Airport;
  destination: Airport;
  departureTime: string;
  arrivalTime: string;
  flightNumber: string;
  duration_minutes: number;
  stops: number;
  aircraft_type?: string;
}

export interface FlightPrice {
  id: string;
  flight_id: string;
  cabin_class: string;
  base_price: number;
  taxes_fees: number;
  total_price: number;
  currency: string;
  available_seats: number;
}

export interface Route {
  id: string;
  origin_airport_id: number;
  destination_airport_id: number;
  departure_date: string;
  return_date?: string;
  total_price: number;
  total_duration_minutes: number;
  stops_count: number;
  is_multi_day: boolean;
  route_data: Record<string, any>;
}

export interface RouteWithPrice extends Route {
  segments: RouteSegment[];
  flights: Flight[];
  prices: FlightPrice[];
}

export interface RouteSegment {
  id: string;
  route_id: string;
  flight_id: string;
  segment_order: number;
  layover_duration_minutes: number;
}

export interface SearchRequest {
  origin: string;
  destinations: string[];
  depart_date: string;
  return_date?: string;
  max_stops: number;
  max_layover_mins?: number;
  preference_type: 'cheapest' | 'fastest' | 'balanced';
  cabin_class: 'economy' | 'business' | 'first';
}

export interface SearchResult {
  routes: RouteWithPrice[];
  total_results: number;
  execution_time_ms: number;
}
