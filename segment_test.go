package segment_test

import (
	"encoding/json"
	"errors"
	"reflect"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	segment "github.com/jeffersongoncalves/laravel-go-segment"
)

func newApp(t *testing.T) (*laraveltest.Client, *httpclienttest.Fake) {
	t.Helper()
	client := laraveltest.New(t, laravel.Options{Packages: []laravel.Package{segment.New()}}, laraveltest.Env(map[string]string{
		"SEGMENT_WRITE_KEY":    "wk",
		"SEGMENT_ACCESS_TOKEN": "at",
		"SEGMENT_SPACE_ID":     "spa_1",
	}))
	return client, httpclienttest.New(client)
}

func sameJSON(got []byte, want string) bool {
	var a, b any
	return json.Unmarshal(got, &a) == nil && json.Unmarshal([]byte(want), &b) == nil && reflect.DeepEqual(a, b)
}

func TestTracksAndReadsProfiles(t *testing.T) {
	client, fake := newApp(t)
	fake.Respond("*", httpclienttest.JSON(map[string]any{"success": true}))
	ctx := client.Context()
	seg := segment.From(ctx)
	if _, err := seg.Track(ctx, "Signed Up", "u1", map[string]any{"plan": "pro"}); err != nil {
		t.Fatal(err)
	}
	if _, err := seg.Identify(ctx, "u1", map[string]any{}); err != nil {
		t.Fatal(err)
	}
	if _, err := seg.ProfileTraits(ctx, "u1", ""); err != nil {
		t.Fatal(err)
	}

	sent := fake.Sent()
	if sent[0].URL != "https://api.segment.io/v1/track" || sent[0].Header.Get("Authorization") != "Basic d2s6" || // base64("wk:")
		!sameJSON(sent[0].Body, `{"userId":"u1","event":"Signed Up","properties":{"plan":"pro"}}`) {
		t.Errorf("track = %s %s %v", sent[0].URL, sent[0].Body, sent[0].Header)
	}
	if !sameJSON(sent[1].Body, `{"userId":"u1"}`) {
		t.Errorf("identify kept empty traits: %s", sent[1].Body)
	}
	if sent[2].URL != "https://profiles.segment.com/v1/spaces/spa_1/collections/users/profiles/user_id:u1/traits" {
		t.Errorf("profile = %s", sent[2].URL)
	}
}

func TestErrors(t *testing.T) {
	client, fake := newApp(t)
	fake.Respond("*", httpclienttest.JSON(map[string]any{"message": "Unauthorized"}).WithStatus(401))
	ctx := client.Context()
	var api *segment.APIError
	if _, err := segment.From(ctx).Batch(ctx, []map[string]any{{"type": "track"}}); !errors.As(err, &api) ||
		api.Status != 401 || api.Message != "Unauthorized" {
		t.Errorf("batch = %v", err)
	}
	empty := segment.WithConfig(segment.Config{})
	var missing *segment.MissingError
	if _, err := empty.Track(ctx, "e", "u", nil); !errors.As(err, &missing) || missing.What != "write key" {
		t.Errorf("no write key = %v", err)
	}
	if _, err := empty.ProfileEvents(ctx, "u", ""); !errors.As(err, &missing) || missing.What != "space ID" {
		t.Errorf("no space = %v", err)
	}
}
