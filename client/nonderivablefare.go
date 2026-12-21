package client

import "strings"

type NonDerivableFare struct {
	OriginCode           string
	DestinationCode      string
	RouteCode            string
	RailcardCode         string
	TicketCode           string
	NDRecordType         string
	EndDate              string
	StartDate            string
	QuoteDate            string
	SuppressMarker       string
	AdultFare            string
	ChildFare            string
	RestrictionCode      string
	CompositeIndicator   string
	CrossLondonIndicator string
	PSIndicator          string
}

func newNonDerivableFare(line string) NonDerivableFare {
	return NonDerivableFare{
		OriginCode:           line[1:5],
		DestinationCode:      line[5:9],
		RouteCode:            line[9:14],
		RailcardCode:         line[14:17],
		TicketCode:           line[17:20],
		NDRecordType:         line[20:21],
		EndDate:              line[21:29],
		StartDate:            line[29:37],
		QuoteDate:            line[37:45],
		SuppressMarker:       line[45:46],
		AdultFare:            line[46:54],
		ChildFare:            line[54:62],
		RestrictionCode:      line[62:64],
		CompositeIndicator:   line[64:65],
		CrossLondonIndicator: line[65:66],
		PSIndicator:          line[66:67],
	}
}

func determineNonDerivableFareRecordType(line string) RecordType {
	if strings.HasPrefix(line, "/!!") {
		return CommentRecord
	}
	return NonDerivableFareRecord
}

func parseNonDerivableFareLines(lines []string) []NonDerivableFare {
	fares := make([]NonDerivableFare, 0)
	for _, line := range lines {
		if determineNonDerivableFareRecordType(line) == NonDerivableFareRecord {
			fare := newNonDerivableFare(line)
			if fare.CompositeIndicator == "Y" && fare.AdultFare != "99999999" && fare.RailcardCode == "   " {
				fares = append(fares, fare)
			}
		}
	}
	return fares
}

func ReadNonDerivableFares(filename string) []NonDerivableFare {
	lines, _ := readFileLines(filename + "/" + filename + ".NFO")
	return parseNonDerivableFareLines(lines)
}

func MapNonDerivableFares(fares []NonDerivableFare) (map[string][]NonDerivableFare, map[string][]NonDerivableFare) {
	originFares := make(map[string][]NonDerivableFare)
	destinationFares := make(map[string][]NonDerivableFare)

	for _, fare := range fares {
		originFares[fare.OriginCode] = append(originFares[fare.OriginCode], fare)
		destinationFares[fare.DestinationCode] = append(destinationFares[fare.DestinationCode], fare)
	}

	return originFares, destinationFares
}
