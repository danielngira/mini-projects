.PHONY: generate generate-go generate-ts

generate: generate-go generate-ts

generate-go:
	mkdir -p go/cities
	protoc -I=proto \
		--go_out=go/cities \
		--go_opt=paths=source_relative \
		proto/cities.proto

generate-ts:
	cd ts && pnpm exec protoc -I=../proto \
		--es_out=. \
		--es_opt=target=ts \
		../proto/cities.proto
