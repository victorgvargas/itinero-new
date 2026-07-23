package algorithm

import (
	"container/heap"
	"sort"
	"time"

	"github.com/vvargas2013/itinero/internal/model"
)

type Node struct {
	AirportID int
	Time      time.Time
	Index     int
}

type Edge struct {
	Flight    model.Flight
	Price     model.FlightPrice
	AirportID int
}

type RouteNode struct {
	Cost              float64
	Duration          int
	StopsCount        int
	Flights           []model.Flight
	Prices            []model.FlightPrice
	AirportID         int
	Time              time.Time
	PreferenceType    string
	Index             int
}

type PriorityQueue []*RouteNode

func (pq PriorityQueue) Len() int { return len(pq) }

func (pq PriorityQueue) Less(i, j int) bool {
	if pq[i].PreferenceType == "fastest" {
		return pq[i].Duration < pq[j].Duration
	}
	if pq[i].PreferenceType == "balanced" {
		score_i := pq[i].Cost + float64(pq[i].Duration)*0.01
		score_j := pq[j].Cost + float64(pq[j].Duration)*0.01
		return score_i < score_j
	}
	return pq[i].Cost < pq[j].Cost
}

func (pq PriorityQueue) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
	pq[i].Index = i
	pq[j].Index = j
}

func (pq *PriorityQueue) Push(x interface{}) {
	n := len(*pq)
	item := x.(*RouteNode)
	item.Index = n
	*pq = append(*pq, item)
}

func (pq *PriorityQueue) Pop() interface{} {
	old := *pq
	n := len(old)
	item := old[n-1]
	old[n-1] = nil
	item.Index = -1
	*pq = old[0 : n-1]
	return item
}

type Graph struct {
	Flights map[int][]Edge
	Airports map[int]model.Airport
}

type RouteOption struct {
	OriginID      int
	DestinationID int
	DepartDate    time.Time
	ReturnDate    *time.Time
	MaxStops      int
	MaxLayover    time.Duration
	PreferenceType string
	CabinClass    string
}

type RouteResult struct {
	TotalPrice        float64
	TotalDuration     int
	StopsCount        int
	Flights           []model.Flight
	Prices            []model.FlightPrice
	PreferenceType    string
}

func FindCheapestRoutes(graph *Graph, option RouteOption, maxResults int) []RouteResult {
	visited := make(map[int]bool)
	var results []RouteResult

	startTime := option.DepartDate
	startNode := &RouteNode{
		Cost:           0,
		Duration:       0,
		StopsCount:     0,
		AirportID:      option.OriginID,
		Time:           startTime,
		PreferenceType: option.PreferenceType,
		Flights:        []model.Flight{},
		Prices:         []model.FlightPrice{},
	}

	pq := PriorityQueue{startNode}
	heap.Init(&pq)

	for len(pq) > 0 {
		current := heap.Pop(&pq).(*RouteNode)

		stateKey := current.AirportID
		if visited[stateKey] {
			continue
		}
		visited[stateKey] = true

		if current.AirportID == option.DestinationID && len(current.Flights) > 0 {
			results = append(results, RouteResult{
				TotalPrice:     current.Cost,
				TotalDuration:  current.Duration,
				StopsCount:     current.StopsCount,
				Flights:        current.Flights,
				Prices:         current.Prices,
				PreferenceType: option.PreferenceType,
			})

			if len(results) >= maxResults {
				break
			}
		}

		if current.StopsCount >= option.MaxStops {
			continue
		}

		if edges, ok := graph.Flights[current.AirportID]; ok {
			for _, edge := range edges {
				if edge.Flight.DepartureTime.Before(current.Time) {
					continue
				}

				layover := edge.Flight.DepartureTime.Sub(current.Time)
				if current.StopsCount > 0 && layover > option.MaxLayover {
					continue
				}

				newCost := current.Cost + edge.Price.TotalPrice
				newDuration := current.Duration + edge.Flight.DurationMins
				newFlights := append(current.Flights, edge.Flight)
				newPrices := append(current.Prices, edge.Price)

				newNode := &RouteNode{
					Cost:           newCost,
					Duration:       newDuration,
					StopsCount:     current.StopsCount + 1,
					Flights:        newFlights,
					Prices:         newPrices,
					AirportID:      edge.AirportID,
					Time:           edge.Flight.ArrivalTime,
					PreferenceType: option.PreferenceType,
				}

				heap.Push(&pq, newNode)
			}
		}
	}

	sort.Slice(results, func(i, j int) bool {
		if option.PreferenceType == "fastest" {
			return results[i].TotalDuration < results[j].TotalDuration
		}
		if option.PreferenceType == "balanced" {
			score_i := results[i].TotalPrice + float64(results[i].TotalDuration)*0.01
			score_j := results[j].TotalPrice + float64(results[j].TotalDuration)*0.01
			return score_i < score_j
		}
		return results[i].TotalPrice < results[j].TotalPrice
	})

	return results
}

func NewGraph() *Graph {
	return &Graph{
		Flights:   make(map[int][]Edge),
		Airports:  make(map[int]model.Airport),
	}
}

func (g *Graph) AddAirport(airport model.Airport) {
	g.Airports[airport.ID] = airport
}

func (g *Graph) AddFlight(originID int, flight model.Flight, price model.FlightPrice) {
	edge := Edge{
		Flight:    flight,
		Price:     price,
		AirportID: flight.DestinationID,
	}
	g.Flights[originID] = append(g.Flights[originID], edge)
}
