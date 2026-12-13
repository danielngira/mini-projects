import { timestampDate } from "@bufbuild/protobuf/wkt";
import { CityRegistrySchema, type CityRegistry } from "./cities_pb";
import { readFileSync } from "node:fs";
import { fromBinary } from "@bufbuild/protobuf";

const readFile = () => {
  return readFileSync("../data/cities.bin");
};

const getCities = async (): Promise<Uint8Array> => {
  const response = await fetch("http://localhost:8000/cities");

  if (!response.ok) {
    throw new Error(`HTTP Error: ${response.status}`)
  }

  const data = await response.arrayBuffer();
  return new Uint8Array(data);
}

const deserialize = (data: Uint8Array): CityRegistry => {
  return fromBinary(CityRegistrySchema, data)
}

const logRegistry = (registry: CityRegistry) => {
  for (const city of registry.cities) {
    console.log(`name: ${city.name}`);
    console.log(`population: ${city.population}`);

    if (city.lastUpdated) {
      console.log(
        `last_updated_at: ${timestampDate(city.lastUpdated).toISOString()}`
      );
    }

    for (const neighborhood of city.neighborhoods) {
      console.log(`${neighborhood.name}: ${neighborhood.zipCode}`);
    }
  }
}

async function main() {
  try {
    const data = await getCities(); //can replace with readFile
    const registry = deserialize(data);
    logRegistry(registry);
  } catch (err) {
    console.error(err);
    process.exitCode = 1;
  }
}

main();
