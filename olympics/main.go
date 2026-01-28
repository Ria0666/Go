//go:build !solution

package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"sort"
	"strconv"
)

type row struct {
	Athlete string `json:"athlete"`
	Age     int    `json:"age"`
	Country string `json:"country"`
	Year    int    `json:"year"`
	Date    string `json:"date"`
	Sport   string `json:"sport"`
	Gold    int    `json:"gold"`
	Silver  int    `json:"silver"`
	Bronze  int    `json:"bronze"`
	Total   int    `json:"total"`
}

type medalPack struct {
	Gold   int `json:"gold"`
	Silver int `json:"silver"`
	Bronze int `json:"bronze"`
	Total  int `json:"total"`
}

type athleteDTO struct {
	Name    string             `json:"athlete"`
	Country string             `json:"country"`
	Medals  medalPack          `json:"medals"`
	ByYear  map[int]*medalPack `json:"medals_by_year"`
}

type countryDTO struct {
	Country string `json:"country"`
	Gold    int    `json:"gold"`
	Silver  int    `json:"silver"`
	Bronze  int    `json:"bronze"`
	Total   int    `json:"total"`
}

var dataset []row
var firstCountryByAthlete map[string]string

func addMedals(m *medalPack, r row) {
	m.Gold += r.Gold
	m.Silver += r.Silver
	m.Bronze += r.Bronze
	m.Total += r.Gold + r.Silver + r.Bronze
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(v)
}

func buildAthleteInfo(name string) (athleteDTO, bool) {
	res := athleteDTO{
		Name:    name,
		Country: firstCountryByAthlete[name],
		ByYear:  make(map[int]*medalPack),
	}
	seen := false
	for _, r := range dataset {
		if r.Athlete != name {
			continue
		}
		seen = true
		if res.ByYear[r.Year] == nil {
			res.ByYear[r.Year] = &medalPack{}
		}
		addMedals(res.ByYear[r.Year], r)
		addMedals(&res.Medals, r)
	}
	return res, seen
}

func buildTopAthletesInSport(sport string) []*athleteDTO {
	acc := make(map[string]*athleteDTO)
	for _, r := range dataset {
		if r.Sport != sport {
			continue
		}
		a := acc[r.Athlete]
		if a == nil {
			a = &athleteDTO{
				Name:    r.Athlete,
				Country: firstCountryByAthlete[r.Athlete],
				ByYear:  make(map[int]*medalPack),
			}
			acc[r.Athlete] = a
		}
		if a.ByYear[r.Year] == nil {
			a.ByYear[r.Year] = &medalPack{}
		}
		addMedals(a.ByYear[r.Year], r)
		addMedals(&a.Medals, r)
	}
	out := make([]*athleteDTO, 0, len(acc))
	for _, v := range acc {
		out = append(out, v)
	}
	return out
}

func buildTopCountriesInYear(year int) []countryDTO {
	acc := make(map[string]countryDTO)
	for _, r := range dataset {
		if r.Year != year {
			continue
		}
		c := acc[r.Country]
		c.Country = r.Country
		c.Gold += r.Gold
		c.Silver += r.Silver
		c.Bronze += r.Bronze
		c.Total += r.Gold + r.Silver + r.Bronze
		acc[r.Country] = c
	}
	out := make([]countryDTO, 0, len(acc))
	for _, v := range acc {
		out = append(out, v)
	}
	return out
}

type byAthleteMedals []*athleteDTO

func (s byAthleteMedals) Len() int      { return len(s) }
func (s byAthleteMedals) Swap(i, j int) { s[i], s[j] = s[j], s[i] }
func (s byAthleteMedals) Less(i, j int) bool {
	ai, aj := s[i], s[j]
	if ai.Medals.Gold != aj.Medals.Gold {
		return ai.Medals.Gold > aj.Medals.Gold
	}
	if ai.Medals.Silver != aj.Medals.Silver {
		return ai.Medals.Silver > aj.Medals.Silver
	}
	if ai.Medals.Bronze != aj.Medals.Bronze {
		return ai.Medals.Bronze > aj.Medals.Bronze
	}
	return ai.Name < aj.Name
}

type byCountryMedals []countryDTO

func (s byCountryMedals) Len() int      { return len(s) }
func (s byCountryMedals) Swap(i, j int) { s[i], s[j] = s[j], s[i] }
func (s byCountryMedals) Less(i, j int) bool {
	ci, cj := s[i], s[j]
	if ci.Gold != cj.Gold {
		return ci.Gold > cj.Gold
	}
	if ci.Silver != cj.Silver {
		return ci.Silver > cj.Silver
	}
	if ci.Bronze != cj.Bronze {
		return ci.Bronze > cj.Bronze
	}
	return ci.Country < cj.Country
}

func handleAthleteInfo(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	if name == "" {
		http.Error(w, "missing 'name' parameter", http.StatusBadRequest)
		return
	}
	info, ok := buildAthleteInfo(name)
	if !ok {
		http.Error(w, fmt.Sprintf("athlete %s not found", name), http.StatusNotFound)
		return
	}
	writeJSON(w, info)
}

func handleTopAthletes(w http.ResponseWriter, r *http.Request) {
	sport := r.URL.Query().Get("sport")
	if sport == "" {
		http.Error(w, "missing 'sport' parameter", http.StatusBadRequest)
		return
	}
	limit := 3
	if v := r.URL.Query().Get("limit"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n <= 0 {
			http.Error(w, "invalid 'limit' parameter", http.StatusBadRequest)
			return
		}
		limit = n
	}
	list := buildTopAthletesInSport(sport)
	if len(list) == 0 {
		http.Error(w, fmt.Sprintf("sport '%s' not found", sport), http.StatusNotFound)
		return
	}
	sort.Sort(byAthleteMedals(list))
	if len(list) > limit {
		list = list[:limit]
	}
	writeJSON(w, list)
}

func handleTopCountries(w http.ResponseWriter, r *http.Request) {
	ys := r.URL.Query().Get("year")
	if ys == "" {
		http.Error(w, "missing 'year' parameter", http.StatusBadRequest)
		return
	}
	year, err := strconv.Atoi(ys)
	if err != nil {
		http.Error(w, "invalid 'year' parameter", http.StatusBadRequest)
		return
	}
	limit := 3
	if v := r.URL.Query().Get("limit"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n <= 0 {
			http.Error(w, "invalid 'limit' parameter", http.StatusBadRequest)
			return
		}
		limit = n
	}
	list := buildTopCountriesInYear(year)
	if len(list) == 0 {
		http.Error(w, fmt.Sprintf("year %d not found", year), http.StatusNotFound)
		return
	}
	sort.Sort(byCountryMedals(list))
	if len(list) > limit {
		list = list[:limit]
	}
	writeJSON(w, list)
}

func main() {
	port := flag.String("port", "6029", "server port")
	data := flag.String("data", "./olympics/testdata/olympicWinners.json", "path to JSON data file")
	flag.Parse()

	bytes, err := os.ReadFile(*data)
	if err != nil {
		log.Fatalf("open/read data: %v", err)
	}
	if err := json.Unmarshal(bytes, &dataset); err != nil {
		log.Fatalf("parse data: %v", err)
	}

	firstCountryByAthlete = make(map[string]string, 1024)
	for _, r := range dataset {
		if _, ok := firstCountryByAthlete[r.Athlete]; !ok {
			firstCountryByAthlete[r.Athlete] = r.Country
		}
	}

	http.HandleFunc("/athlete-info", handleAthleteInfo)
	http.HandleFunc("/top-athletes-in-sport", handleTopAthletes)
	http.HandleFunc("/top-countries-in-year", handleTopCountries)

	log.Fatal(http.ListenAndServe(":"+*port, nil))
}
