package main

import (
	"encoding/json/v2"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"

	cities "github.com/danielngira/mini-projects/serialization/protobuf/go/cities"
	"github.com/segmentio/encoding/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type Encoding int

const (
	JSON Encoding = iota
	Proto
)

func serialize(encoding Encoding) ([]byte, error) {
	NairobiWest := cities.City_Neighborhood{
		Id:         1,
		Name:       "Nairobi West",
		ZipCode:    "00100",
		Population: 500_000,
	}

	Westlands := cities.City_Neighborhood{
		Id:         2,
		Name:       "Westlands",
		ZipCode:    "00200",
		Population: 800_000,
	}

	nairobiNeighborhoods := []*cities.City_Neighborhood{&NairobiWest, &Westlands}

	Nairobi := cities.City{
		Name:          "Nairobi",
		Id:            47,
		Type:          cities.CityType_CITY,
		Population:    3_000_000,
		Country:       "Kenya",
		Neighborhoods: nairobiNeighborhoods,
		LastUpdated:   timestamppb.Now(),
	}

	NairobiRegistry := cities.CityRegistry{
		Cities: []*cities.City{&Nairobi},
	}

	switch encoding {
	case Proto:
		// Serialize
		b, err := proto.Marshal(&NairobiRegistry)
		if err != nil {
			return nil, fmt.Errorf("unable to seralize to proto: %v", err)
		}

		// Write Serialized data to a file
		err = os.WriteFile("../data/cities.bin", b, 0644)
		if err != nil {
			return nil, fmt.Errorf("unable to write to file: %v", err)
		}

		fmt.Printf("Serialized %d bytes using proto\n", len(b))
		return b, nil
	case JSON:
		j, err := json.Marshal(NairobiRegistry)
		if err != nil {
			return nil, fmt.Errorf("unable to serialize to json: %v", err)
		}

		fmt.Printf("Serialized %d bytes using json\n", len(j))
		return j, nil
	default:
		return nil, fmt.Errorf("invalid encoding, select JSON or Protobuf")
	}
}

func deserialize() {
	b, err := os.ReadFile("../data/cities.bin")
	if err != nil {
		log.Fatal(err)
	}

	var registry cities.CityRegistry

	err = proto.Unmarshal(b, &registry)
	if err != nil {
		log.Fatal(err)
	}

	for _, city := range registry.Cities {
		fmt.Printf("name: %v\n", city.Name)
		fmt.Printf("population: %v\n", city.Population)
		fmt.Printf("last_updated_at: %v\n", city.LastUpdated.AsTime())

		for _, neighborhood := range city.Neighborhoods {
			fmt.Printf("%v: %v\n", neighborhood.Name, neighborhood.ZipCode)
		}
	}
}

func ListCities(w http.ResponseWriter, r *http.Request) {
	cities, err := serialize(Proto)
	if err != nil {
		http.Error(w, "unable to serialize proto data", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/protobuf")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Write(cities)
}

func raw(w http.ResponseWriter, r *http.Request) {
	cities, err := serialize(JSON)
	if err != nil {
		http.Error(w, "unable to serialize json data", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(cities)
}

func health(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte(fmt.Sprintln("ok")))
}

func main() {
	serializePtr := flag.Bool("serialize", false, "Serialize go protobuf structs into binary")
	httpServerPtr := flag.Bool("server", false, "Start a http server")

	flag.Parse()

	switch *httpServerPtr {
	case true:
		http.HandleFunc("/cities", ListCities)
		http.HandleFunc("/raw", raw)
		http.HandleFunc("/", health)

		log.Printf("starting server")
		log.Fatal(http.ListenAndServe(":8000", nil))
	case false:
		switch *serializePtr {
		case true:
			log.Println("serializing data\n")
			_, err := serialize(Proto)
			if err != nil {
				fmt.Errorf("unable to serialize data")
				log.Fatal()
			}
		case false:
			log.Println("deserializing data\n")
			deserialize()
		default:
			log.Fatal("Flag serialize must be one of true or false")
		}
	}
}
