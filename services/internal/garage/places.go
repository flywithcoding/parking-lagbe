package garage

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"parkinglagbe/internal/platform"
)

type NamedGarage struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Area     string `json:"area"`
	District string `json:"district"`
}

// Area is a part of a town that has garages. Its position is the middle of them.
type Area struct {
	Name      string  `json:"name"`
	District  string  `json:"district"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Garages   int     `json:"garages"`
}

// Place comes from Google. Its terms allow keeping the ID, but not the rest.
type Place struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Detail string `json:"detail"`
}

type Matches struct {
	Garages []NamedGarage `json:"garages"`
	Areas   []Area        `json:"areas"`
	Places  []Place       `json:"places"`
	// Google was needed and did not answer, so "nothing found" would be wrong.
	Incomplete bool `json:"incomplete"`
}

var likeSigns = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

// Match looks in our own names and areas. Without a text it gives the areas with most garages.
func (s *Store) Match(ctx context.Context, text string) (m Matches, err error) {
	m = Matches{Garages: []NamedGarage{}, Areas: []Area{}, Places: []Place{}}
	starts := likeSigns.Replace(text) + "%"
	rows, err := s.DB.Query(ctx, `
		select min(area), min(district), avg(latitude), avg(longitude), count(*)::int
		from garage.garages
		where takes_bookings and (area ilike '%' || $1::text or district ilike $1::text)
		group by lower(area), lower(district)
		order by bool_or(area ilike $1::text) desc, count(*) desc, 1 limit 8`, starts)
	if err != nil {
		return m, err
	}
	if m.Areas, err = pgx.CollectRows(rows, pgx.RowToStructByPos[Area]); err != nil || text == "" {
		return m, err
	}
	if rows, err = s.DB.Query(ctx, `
		select id::text, name, area, district from garage.garages
		where takes_bookings and name ilike '%' || $1::text
		order by name ilike $1::text desc, name, id limit 8`, starts); err != nil {
		return m, err
	}
	m.Garages, err = pgx.CollectRows(rows, pgx.RowToStructByPos[NamedGarage])
	return m, err
}

// Google finds addresses that we do not know. Every request can cost money, so it is only
// asked when our own names have nothing. Its daily quota is the real limit on spending.
type Google struct {
	Key  string
	Base string // for tests
}

const googleBase = "https://places.googleapis.com"

// Asking is refused after this many requests a minute from one address.
const googlePerMinute = 60

var (
	placeID = regexp.MustCompile(`^[A-Za-z0-9_-]{5,300}$`)
	client  = &http.Client{Timeout: 4 * time.Second}
)

func (g Google) call(ctx context.Context, method, path string, body any, fields string, out any) error {
	base := g.Base
	if base == "" {
		base = googleBase
	}
	var in io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		in = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, base+path, in)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Goog-Api-Key", g.Key)
	req.Header.Set("X-Goog-FieldMask", fields)
	res, err := client.Do(req)
	if err != nil {
		// Without the address, which says what somebody looked for.
		if u, ok := err.(*url.Error); ok {
			err = u.Err
		}
		return fmt.Errorf("google places: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("google places: status %d", res.StatusCode)
	}
	return json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(out)
}

// Suggest uses the session of the person who types, because Google bills a whole session
// for less than its separate requests.
func (g Google) Suggest(ctx context.Context, text, session string) ([]Place, error) {
	type words struct{ Text string }
	var res struct {
		Suggestions []struct {
			PlacePrediction struct {
				PlaceID          string
				StructuredFormat struct{ MainText, SecondaryText words }
			}
		}
	}
	err := g.call(ctx, "POST", "/v1/places:autocomplete", map[string]any{
		"input": text, "sessionToken": session, "includedRegionCodes": []string{"bd"}, "languageCode": "en",
	}, "suggestions.placePrediction.placeId,suggestions.placePrediction.structuredFormat", &res)
	places := []Place{}
	for _, s := range res.Suggestions {
		if p := s.PlacePrediction; p.PlaceID != "" && p.StructuredFormat.MainText.Text != "" {
			places = append(places, Place{p.PlaceID, p.StructuredFormat.MainText.Text, p.StructuredFormat.SecondaryText.Text})
		}
	}
	return places, err
}

type Spot struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

// Position asks for nothing but the position: a name would make it the more expensive kind.
func (g Google) Position(ctx context.Context, id, session string) (Spot, error) {
	var res struct{ Location Spot }
	err := g.call(ctx, "GET", "/v1/places/"+id+"?sessionToken="+url.QueryEscape(session), nil, "location", &res)
	return res.Location, err
}

var (
	badSession = platform.Invalid("Check the details and try again")
	noGoogle   = platform.Problem{Status: 503, Code: "places_unavailable", Message: "Address search is not available now. Choose an area instead"}
)

// find answers a text search: our own names first, then Google.
func (s *Store) find(ctx context.Context, g Google, mayAsk func() bool, text, session string) (Matches, error) {
	m, err := s.Match(ctx, text)
	if err != nil || len(m.Areas)+len(m.Garages) > 0 || utf8.RuneCountInString(text) < 3 {
		return m, err
	}
	if g.Key == "" || !mayAsk() {
		m.Incomplete = true
		return m, nil
	}
	places, err := g.Suggest(ctx, text, session)
	if err != nil {
		if ctx.Err() == nil {
			slog.Error("address search failed", "request_id", platform.RequestID(ctx), "err", err)
		}
		m.Incomplete = true
		return m, nil
	}
	m.Places = places
	return m, nil
}
