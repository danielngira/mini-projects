import { timestampDate } from "@bufbuild/protobuf/wkt";
import { CityRegistrySchema, type CityRegistry } from "./cities_pb";
import { readFileSync } from "node:fs";
import { fromBinary } from "@bufbuild/protobuf";

const readFile = () => {
  return readFileSync("../data/cities.bin");
};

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

function main() {
  try {
    const data = readFile();
    const registry = deserialize(data);
    logRegistry(registry);
  } catch (err) {
    console.error(err);
    process.exitCode = 1;
  }
}

main();
