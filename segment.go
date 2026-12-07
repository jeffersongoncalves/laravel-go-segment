// Package segment is a Segment client for Laravel for Go: Tracking API (track, identify, page,
// batch) and Profile API (user traits and events).
package segment

import (
	"context"
	"encoding/json"
	"fmt"

	laravel "go.laravel.com"
	"go.laravel.com/httpclient"
)

const (
	// TrackingURL is the Tracking API base URL.
	TrackingURL = "https://api.segment.io/v1"
	// ProfileURL is the Profile API base URL.
	ProfileURL = "https://profiles.segment.com/v1"
)

// MissingError is a call whose setting is empty ("write key", "access token", "space ID");
// nothing was sent.
type MissingError struct{ What string }

func (e *MissingError) Error() string {
	return fmt.Sprintf("segment: Segment %s is required for this call", e.What)
}

// APIError is a refused call. Message comes from message or error; Body is the whole JSON body.
type APIError struct {
	Status  int
	Message string
	Body    map[string]any
}

func (e *APIError) Error() string { return "segment: " + e.Message }

// Result is a Segment answer.
type Result = map[string]any

// Config holds the package settings.
type Config struct {
	WriteKey    string // SEGMENT_WRITE_KEY, source write key for tracking
	AccessToken string // SEGMENT_ACCESS_TOKEN, Profile API token
	SpaceID     string // SEGMENT_SPACE_ID, default Unify/Personas space
}

// Segment is the Segment client.
type Segment struct {
	configure []func(cfg *Config)
	config    Config
}

// New returns the package. configure runs after the env vars.
func New(configure ...func(cfg *Config)) *Segment {
	var cfg Config
	for _, c := range configure {
		c(&cfg)
	}
	return &Segment{configure: configure, config: cfg}
}

// WithConfig returns a client for cfg (for use without registering the package).
func WithConfig(cfg Config) *Segment { return &Segment{config: cfg} }

// Register reads SEGMENT_*.
func (s *Segment) Register(app *laravel.Registrar) error {
	env := app.Env()
	cfg := Config{
		WriteKey:    env.String("SEGMENT_WRITE_KEY", ""),
		AccessToken: env.String("SEGMENT_ACCESS_TOKEN", ""),
		SpaceID:     env.String("SEGMENT_SPACE_ID", ""),
	}
	for _, c := range s.configure {
		c(&cfg)
	}
	s.config = cfg
	app.Services(s)
	return nil
}

// From resolves the registered service.
func From(ctx context.Context) *Segment { return laravel.ServicesOf[*Segment](ctx) }

func decode(res *httpclient.Response, err error) (Result, error) {
	if err != nil {
		return nil, err
	}
	var body Result
	_ = json.Unmarshal(res.Body, &body)
	if res.Failed() {
		e := &APIError{Status: res.Status, Message: fmt.Sprintf("Segment API error (HTTP %d).", res.Status), Body: body}
		for _, key := range []string{"message", "error"} {
			if m, ok := body[key].(string); ok {
				e.Message = m
				break
			}
		}
		return nil, e
	}
	return body, nil
}

// Tracking posts a raw Tracking API call (/track, /identify, /group, /alias...).
func (s *Segment) Tracking(ctx context.Context, path string, body any) (Result, error) {
	if s.config.WriteKey == "" {
		return nil, &MissingError{What: "write key"}
	}
	return decode(httpclient.BaseURL(TrackingURL).AcceptJSON().BasicAuth(s.config.WriteKey, "").JSON(body).Post(ctx, path))
}

// withOptional adds key unless value is empty.
func withOptional(body map[string]any, key string, value map[string]any) map[string]any {
	if len(value) > 0 {
		body[key] = value
	}
	return body
}

// Track records an event; empty properties are left out.
func (s *Segment) Track(ctx context.Context, event, userID string, properties map[string]any) (Result, error) {
	return s.Tracking(ctx, "/track", withOptional(map[string]any{"userId": userID, "event": event}, "properties", properties))
}

// Identify sets a user's traits; empty traits are left out.
func (s *Segment) Identify(ctx context.Context, userID string, traits map[string]any) (Result, error) {
	return s.Tracking(ctx, "/identify", withOptional(map[string]any{"userId": userID}, "traits", traits))
}

// Page records a page view; name "" and empty properties are left out.
func (s *Segment) Page(ctx context.Context, userID, name string, properties map[string]any) (Result, error) {
	body := map[string]any{"userId": userID}
	if name != "" {
		body["name"] = name
	}
	return s.Tracking(ctx, "/page", withOptional(body, "properties", properties))
}

// Batch sends up to 500 KB of messages, each with its own type.
func (s *Segment) Batch(ctx context.Context, messages []map[string]any) (Result, error) {
	return s.Tracking(ctx, "/batch", map[string]any{"batch": messages})
}

// ProfileTraits returns a user's computed traits; spaceID "" = SEGMENT_SPACE_ID.
func (s *Segment) ProfileTraits(ctx context.Context, userID, spaceID string) (Result, error) {
	return s.profile(ctx, spaceID, userID, "traits")
}

// ProfileEvents returns a user's recent events; spaceID "" = SEGMENT_SPACE_ID.
func (s *Segment) ProfileEvents(ctx context.Context, userID, spaceID string) (Result, error) {
	return s.profile(ctx, spaceID, userID, "events")
}

func (s *Segment) profile(ctx context.Context, spaceID, userID, collection string) (Result, error) {
	if spaceID == "" {
		spaceID = s.config.SpaceID
	}
	if spaceID == "" {
		return nil, &MissingError{What: "space ID"}
	}
	if s.config.AccessToken == "" {
		return nil, &MissingError{What: "access token"}
	}
	return decode(httpclient.BaseURL(ProfileURL).AcceptJSON().BasicAuth(s.config.AccessToken, "").
		Get(ctx, "/spaces/"+spaceID+"/collections/users/profiles/user_id:"+userID+"/"+collection))
}
