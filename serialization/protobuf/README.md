# Protobuf with Go and TypeScript

A small experiment in sharing data between Go and TypeScript as I work through the encoding chapter of *Designing Data-Intensive Applications* (DDIA).

## Progress

Both languages use code generated from [the same schema](proto/cities.proto). Go serializes a `CityRegistry` containing Nairobi and two neighborhoods to `data/cities.bin`. Both Go and TypeScript can decode the file and print the city and neighborhood details.

## Next steps

- [ ] Complete bidirectional serialization by encoding in TypeScript and decoding in Go.
- [x] Compare JSON and Protobuf payload sizes for the same registry.
- [ ] Evolve the schema and test compatibility between versions.
- [ ] Send Protobuf messages over HTTP.
- [ ] Implement gRPC communication between Go and TypeScript.
