# geocodingapi-go

[![PkgGoDev](https://pkg.go.dev/badge/github.com/geocodingapidev/geocodingapi-go)](https://pkg.go.dev/github.com/geocodingapidev/geocodingapi-go)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

Official zero-dependency Go client for [GeocodingAPI.dev](https://www.geocodingapi.dev) — global forward geocoding, reverse geocoding, address autocomplete, and OpenStreetMap/Overture POI search with calibrated per-result `confidence` and `match_quality` (`primary` vs `coarse_fallback`).

## Installation

```bash
go get github.com/geocodingapidev/geocodingapi-go@latest
```

Create a free `gapi_` API key (`100 calls/day` free, no credit card required) at [https://www.geocodingapi.dev/dashboard](https://www.geocodingapi.dev/dashboard).

## Quickstart

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/geocodingapidev/geocodingapi-go"
)

func main() {
	client := geocodingapi.NewClient(os.Getenv("GEOCODING_API_KEY"))

	resp, err := client.Geocode(context.Background(), geocodingapi.GeocodeRequest{
		Query:   "10 Downing Street, London SW1A 2AA",
		Country: "GB",
		Limit:   1,
	})
	if err != nil {
		log.Fatal(err)
	}
	if len(resp.Results) > 0 {
		top := resp.Results[0]
		fmt.Printf("%.6f, %.6f (%s) — %s\n", top.Lat, top.Lon, top.MatchQuality, top.Formatted)
	}
}
```

## Supported Endpoints

| Method | REST Endpoint | Description |
|---|---|---|
| `client.Geocode(ctx, req)` | `GET /v1/geocode` | Forward address, postcode, city, and POI geocoding |
| `client.Reverse(ctx, req)` | `GET /v1/reverse` | Reverse WGS84 coordinates to nearest rooftop or locality |
| `client.Autocomplete(ctx, req)` | `GET /v1/autocomplete` | Low-latency typeahead suggestions |
| `client.SearchPlaces(ctx, req)` | `GET /v1/places/search` | Search named points of interest |
| `client.NearbyPlaces(ctx, req)` | `GET /v1/places/nearby` | Radius & category POI lookup around `(lat, lon)` |
| `client.ListPlaceCategories(ctx)` | `GET /v1/places/categories` | Supported POI categories & OpenStreetMap tag mappings |

## Documentation

- REST API Reference: [https://www.geocodingapi.dev/docs](https://www.geocodingapi.dev/docs)
- OpenAPI 3.0 Spec: [https://www.geocodingapi.dev/openapi.yaml](https://www.geocodingapi.dev/openapi.yaml)
- MCP Server Guide: [https://www.geocodingapi.dev/mcp](https://www.geocodingapi.dev/mcp)
- OpenStreetMap ODbL Notice: [https://www.geocodingapi.dev/odbl.json](https://www.geocodingapi.dev/odbl.json)

## License

MIT — see [LICENSE](LICENSE).
