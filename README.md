![Laravel Go Segment](banners/laravel-go-segment.png)

# Laravel Go Segment

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-segment?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-segment/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-segment/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-segment/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-segment?style=flat-square)](LICENSE.md)

Segment client for [Laravel for Go](https://go.laravel.com): Tracking API (track, identify, page, batch) and Profile API (user traits and events).

Go port of [jeffersongoncalves/laravel-segment](https://github.com/jeffersongoncalves/laravel-segment). A refused call is a `*segment.APIError`; a call whose setting is empty is a `*segment.MissingError` and sends nothing.

> Laravel for Go is in beta (0.x). This module follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-segment
```

```go
import segment "github.com/jeffersongoncalves/laravel-go-segment"

laravel.Options{
	Packages: []laravel.Package{segment.New()},
}
```

## Configuration

| Env | Meaning |
|---|---|
| `SEGMENT_WRITE_KEY` | Source write key, for tracking |
| `SEGMENT_ACCESS_TOKEN` | Profile API access token |
| `SEGMENT_SPACE_ID` | Default Unify/Personas space |

## Usage

```go
seg := segment.From(r)

seg.Track(r, "Signed Up", userID, map[string]any{"plan": "pro"}) // empty properties are left out
seg.Identify(r, userID, map[string]any{"email": email})
seg.Page(r, userID, "Pricing", nil)
seg.Batch(r, []map[string]any{{"type": "track", "event": "Viewed", "userId": userID}})
seg.Tracking(r, "/alias", map[string]any{"previousId": anon, "userId": userID}) // any other call

traits, err := seg.ProfileTraits(r, userID, "") // "" = SEGMENT_SPACE_ID
events, err := seg.ProfileEvents(r, userID, "")
```

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
