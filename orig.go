package main

import (
	"encoding/json"
	"railprice/client"
	"slices"
	"sort"
)

type DestinationPrices struct {
	Dest   sta
	Prices []FarePrice
}

type Destinations struct {
	Orig  sta
	Dests map[string]*DestinationPrices
}

func (destinations *Destinations) AddDestinationPrices(nlc string, item FarePrice) {
	if prices, exists := destinations.Dests[nlc]; exists {
		prices.AddItem(item)
		return
	}

	destinations.Dests[nlc] = &DestinationPrices{
		Dest:   newSta(nlc),
		Prices: []FarePrice{item},
	}
}

func (destinationPrices *DestinationPrices) AddItem(item FarePrice) []FarePrice {
	destinationPrices.Prices = append(destinationPrices.Prices, item)
	return destinationPrices.Prices
}

func (destinations *Destinations) SortDestinationPrices() {
	for _, destination := range destinations.Dests {
		sort.Slice(destination.Prices, func(i, j int) bool {
			return destination.Prices[i].Price < destination.Prices[j].Price
		})
	}
}

func mapDestinationPrices(orig sta, myFares []ReversibleFare, myNonDerivableFares []client.NonDerivableFare) Destinations {
	destinations := Destinations{Orig: orig, Dests: make(map[string]*DestinationPrices)}
	for _, f := range myFares {
		//fmt.Println(flows[f.fare.Flowid], f)
		var dests []string
		if f.reversed {
			dests = fetchNlcs(flows[f.fare.Flowid].Orig)
		} else {
			dests = fetchNlcs(flows[f.fare.Flowid].Dest)
		}

		for _, d := range dests {
			destinations.AddDestinationPrices(d, newFarePrice(f.fare))
		}
	}

	for _, f := range myNonDerivableFares {
		dests := fetchNlcs(f.DestinationCode)

		for _, d := range dests {
			destinations.AddDestinationPrices(d, newNonDerivableFarePrice(f))
		}
	}

	destinations.SortDestinationPrices()
	return destinations
}

func fetchFlowIdsForOrigins(myClusterIds []string) map[string]ReversibleFlow {
	myFlowIds := make(map[string]ReversibleFlow)

	for _, id := range myClusterIds {
		myOrigFlows, exists := origFlows[id]
		if exists {
			for _, flow := range myOrigFlows {
				myFlowIds[flow.Flowid] = ReversibleFlow{flow.Flowid, false}
			}
		}

		myDestFlows, exists := destFlows[id]
		if exists {
			for _, flow := range myDestFlows {
				if flow.Direction == "R" {
					myFlowIds[flow.Flowid] = ReversibleFlow{flow.Flowid, true}
				}
			}
		}
	}
	return myFlowIds
}

func fetchNonDerivableFaresForOrigins(myClusterIds []string) []client.NonDerivableFare {
	var myFares []client.NonDerivableFare

	for _, fare := range nonDerivableFares {
		originCode := fare.OriginCode
		if slices.Contains(myClusterIds, originCode) {
			myFares = append(myFares, fare)
		}
	}

	return myFares
}

func processOriginToFile(station string) {

	myClusterIds := fetchAllNlcsForStation(station)
	//fmt.Println("My clusters", time.Since(start), myClusterIds)

	myFlowIds := fetchFlowIdsForOrigins(myClusterIds)
	//fmt.Println("My flows", time.Since(start), len(myFlowIds))

	myFares := fetchFares(myFlowIds)
	//fmt.Println("My fares", time.Since(start), len(myFares))

	myNonDerivableFares := fetchNonDerivableFaresForOrigins(myClusterIds)
	//fmt.Println("My non-derivable fares", time.Since(start), len(myNonDerivableFares))

	destinations := mapDestinationPrices(newSta(station), myFares, myNonDerivableFares)
	//fmt.Println("mapped fares", time.Since(start), len(myFares))

	j, _ := json.Marshal(destinations)
	//fmt.Println("Marshal", time.Since(start))

	saveCompressed(j, "out/orig/"+station+".json.br")
	//fmt.Println("Save", time.Since(start))
}
