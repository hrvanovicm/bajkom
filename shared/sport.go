package shared

import "fmt"

type SportType string

const (
	SportMTB         SportType = "mtb"
	SportRoadCycling SportType = "road_cycling"
	SportGravel      SportType = "gravel"
	SportHiking      SportType = "hiking"
	SportRunning     SportType = "running"
	SportOther       SportType = "other"
)

var AllSportTypes = []SportType{
	SportMTB,
	SportRoadCycling,
	SportGravel,
	SportHiking,
	SportRunning,
	SportOther,
}

func (s SportType) Valid() bool {
	for _, known := range AllSportTypes {
		if s == known {
			return true
		}
	}
	return false
}

func ParseSportType(v string) (SportType, error) {
	s := SportType(v)
	if !s.Valid() {
		return "", fmt.Errorf("unsupported sport type %q", v)
	}
	return s, nil
}

func (s SportType) String() string {
	return string(s)
}
