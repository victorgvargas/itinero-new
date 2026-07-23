-- Airports reference
CREATE TABLE IF NOT EXISTS airports (
  id SERIAL PRIMARY KEY,
  code VARCHAR(3) UNIQUE NOT NULL,
  name VARCHAR(255) NOT NULL,
  city VARCHAR(255) NOT NULL,
  country VARCHAR(255) NOT NULL,
  latitude DECIMAL(10, 8),
  longitude DECIMAL(11, 8),
  created_at TIMESTAMP DEFAULT NOW()
);

CREATE UNIQUE INDEX idx_airport_code ON airports(code);

-- Airlines reference
CREATE TABLE IF NOT EXISTS airlines (
  id SERIAL PRIMARY KEY,
  code VARCHAR(2) UNIQUE NOT NULL,
  name VARCHAR(255) NOT NULL,
  created_at TIMESTAMP DEFAULT NOW()
);

CREATE UNIQUE INDEX idx_airline_code ON airlines(code);

-- Individual flight segments
CREATE TABLE IF NOT EXISTS flights (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  airline_id INTEGER NOT NULL REFERENCES airlines(id),
  origin_id INTEGER NOT NULL REFERENCES airports(id),
  destination_id INTEGER NOT NULL REFERENCES airports(id),
  departure_time TIMESTAMP NOT NULL,
  arrival_time TIMESTAMP NOT NULL,
  duration_minutes INTEGER NOT NULL,
  flight_number VARCHAR(10) NOT NULL,
  aircraft_type VARCHAR(50),
  stops INTEGER DEFAULT 0,
  created_at TIMESTAMP DEFAULT NOW(),
  updated_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_flights_origin_dest_date ON flights(origin_id, destination_id, departure_time);
CREATE INDEX idx_flights_departure ON flights(departure_time);

-- Flight prices (denormalized for performance)
CREATE TABLE IF NOT EXISTS flight_prices (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  flight_id UUID NOT NULL REFERENCES flights(id) ON DELETE CASCADE,
  cabin_class VARCHAR(20) NOT NULL,
  base_price DECIMAL(10, 2) NOT NULL,
  taxes_fees DECIMAL(10, 2) DEFAULT 0,
  total_price DECIMAL(10, 2) GENERATED ALWAYS AS (base_price + taxes_fees) STORED,
  currency VARCHAR(3) DEFAULT 'USD',
  available_seats INTEGER,
  last_updated TIMESTAMP DEFAULT NOW(),
  created_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_flight_prices_flight ON flight_prices(flight_id, cabin_class);
CREATE INDEX idx_flight_prices_total ON flight_prices(total_price);

-- Complete itineraries/routes (composed of multiple flight segments)
CREATE TABLE IF NOT EXISTS routes (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id UUID,
  origin_airport_id INTEGER NOT NULL REFERENCES airports(id),
  destination_airport_id INTEGER NOT NULL REFERENCES airports(id),
  departure_date DATE NOT NULL,
  return_date DATE,
  total_price DECIMAL(10, 2) NOT NULL,
  total_duration_minutes INTEGER NOT NULL,
  stops_count INTEGER NOT NULL,
  is_multi_day BOOLEAN DEFAULT FALSE,
  route_data JSONB NOT NULL,
  created_at TIMESTAMP DEFAULT NOW(),
  updated_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_routes_user ON routes(user_id);
CREATE INDEX idx_routes_search ON routes(origin_airport_id, destination_airport_id, departure_date);

-- Route composition - many-to-many between routes and flights
CREATE TABLE IF NOT EXISTS route_segments (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  route_id UUID NOT NULL REFERENCES routes(id) ON DELETE CASCADE,
  flight_id UUID NOT NULL REFERENCES flights(id),
  segment_order INTEGER NOT NULL,
  layover_duration_minutes INTEGER DEFAULT 0,
  created_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_route_segments ON route_segments(route_id, segment_order);

-- Price history for trend analysis
CREATE TABLE IF NOT EXISTS price_history (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  flight_id UUID NOT NULL REFERENCES flights(id) ON DELETE CASCADE,
  cabin_class VARCHAR(20) NOT NULL,
  price DECIMAL(10, 2) NOT NULL,
  recorded_date TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_price_history ON price_history(flight_id, recorded_date);

-- User search history
CREATE TABLE IF NOT EXISTS user_searches (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id UUID NOT NULL,
  origin_airport_id INTEGER NOT NULL REFERENCES airports(id),
  destination_airport_id INTEGER NOT NULL REFERENCES airports(id),
  search_params JSONB NOT NULL,
  results_count INTEGER,
  cheapest_price DECIMAL(10, 2),
  searched_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_user_searches ON user_searches(user_id, searched_at);

-- Price alerts
CREATE TABLE IF NOT EXISTS price_alerts (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id UUID NOT NULL,
  route_id UUID NOT NULL REFERENCES routes(id) ON DELETE CASCADE,
  target_price DECIMAL(10, 2) NOT NULL,
  current_price DECIMAL(10, 2),
  is_active BOOLEAN DEFAULT TRUE,
  last_triggered_at TIMESTAMP,
  created_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_price_alerts ON price_alerts(is_active, user_id);
