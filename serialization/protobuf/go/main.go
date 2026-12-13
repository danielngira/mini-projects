package main

import (
	"encoding/json/v2"
	"flag"
	"fmt"
	"log"
	"os"

	cities "github.com/danielngira/mini-projects/serialization/protobuf/go/cities"
	"github.com/segmentio/encoding/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func serialize() {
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

	// Serialize the Registry
	b, err := proto.Marshal(&NairobiRegistry)
	if err != nil {
		log.Fatal(err)
	}

	j, err := json.Marshal(NairobiRegistry)
	if err != nil {
		log.Fatal(err)
	}

	// Write Serialized data to a file
	err = os.WriteFile("../data/cities.bin", b, 0644)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Serialized %d bytes using proto\n", len(b))
	fmt.Printf("Serialized %d bytes using json\n", len(j))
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

func main() {
	serializePtr := flag.Bool("serialize", false, "Serialize go protobuf structs into binary")

	flag.Parse()
	switch *serializePtr {
	case true:
		log.Println("serializing data\n")
		serialize()
	case false:
		log.Println("deserializing data\n")
		deserialize()
	default:
		log.Fatal("Flag serialize must be one of true or false")
	}
}
