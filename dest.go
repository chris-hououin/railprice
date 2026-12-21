package main

import (
	"encoding/json"
	"railprice/client"
	"slices"
	"sort"
)

type OriginPrices struct {
	Orig   sta
	Prices []FarePrice
}

type Origins struct {
	Dest  sta
	Origs map[string]*OriginPrices
}

func (originPrices *OriginPrices) AddItem(item FarePrice) []FarePrice {
	originPrices.Prices = append(originPrices.Prices, item)
	return originPrices.Prices
}

func (origins *Origins) AddOriginPrices(nlc string, item FarePrice) {
	if prices, exists := origins.Origs[nlc]; exists {
		prices.AddItem(item)
		return
	}

	origins.Origs[nlc] = &OriginPrices{
		Orig:   newSta(nlc),
		Prices: []FarePrice{item},
	}
}

func (origins *Origins) SortOriginPrices() {
	for _, origin := range origins.Origs {
		sort.Slice(origin.Prices, func(i, j int) bool {
			return origin.Prices[i].Price < origin.Prices[j].Price
		})
	}
}

func mapOriginPrices(dest sta, myFares []ReversibleFare, myNonDerivableFares []client.NonDerivableFare) Origins {
	origins := Origins{Dest: dest, Origs: make(map[string]*OriginPrices)}

	for _, f := range myFares {
		var origs []string
		if f.reversed {
			origs = fetchNlcs(flows[f.fare.Flowid].Dest)
		} else {
			origs = fetchNlcs(flows[f.fare.Flowid].Orig)
		}

		for _, o := range origs {
			origins.AddOriginPrices(o, newFarePrice(f.fare))
		}
	}

	for _, f := range myNonDerivableFares {
		for _, o := range fetchNlcs(f.OriginCode) {
			origins.AddOriginPrices(o, newNonDerivableFarePrice(f))
		}
	}

	origins.SortOriginPrices()
	return origins
}

func fetchFlowIdsForDestinations(myDestinationClusterIds []string) map[string]ReversibleFlow {
	myFlowIds := make(map[string]ReversibleFlow)

	for _, id := range myDestinationClusterIds {
		myDestFlows, exists := destFlows[id]
		if exists {
			for _, flow := range myDestFlows {
				myFlowIds[flow.Flowid] = ReversibleFlow{flow.Flowid, false}
			}
		}

		myOrigFlows, exists := origFlows[id]
		if exists {
			for _, flow := range myOrigFlows {
				if flow.Direction == "R" {
					myFlowIds[flow.Flowid] = ReversibleFlow{flow.Flowid, true}
				}
			}
		}
	}
	return myFlowIds
}

func fetchNonDerivableFaresForDestinations(myDestinationClusterIds []string) []client.NonDerivableFare {
	var myFares []client.NonDerivableFare

	for _, fare := range nonDerivableFares {
		destinationCode := fare.DestinationCode
		if slices.Contains(myDestinationClusterIds, destinationCode) {
			myFares = append(myFares, fare)
		}
	}

	return myFares
}

func processDestinationToFile(station string) {

	myClusterIds := fetchAllNlcsForStation(station)
	//fmt.Println("My clusters", time.Since(start), myClusterIds)

	myFlowIds := fetchFlowIdsForDestinations(myClusterIds)
	//fmt.Println("My flows", time.Since(start), len(myFlowIds))

	myFares := fetchFares(myFlowIds)
	//fmt.Println("My fares", time.Since(start), len(myFares))

	myNonDerivableFares := fetchNonDerivableFaresForDestinations(myClusterIds)
	//fmt.Println("My non-derivable fares", time.Since(start), len(myNonDerivableFares))

	origins := mapOriginPrices(newSta(station), myFares, myNonDerivableFares)
	//fmt.Println("mapped fares", time.Since(start), len(myFares))

	j, _ := json.Marshal(origins)
	//fmt.Println("Marshal", time.Since(start))

	saveCompressed(j, "out/dest/"+station+".json.br")
	//fmt.Println("Save", time.Since(start))
}
