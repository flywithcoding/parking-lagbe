package garage

import (
	"cmp"
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/redis/go-redis/v9"

	"parkinglagbe/internal/platform"
)

//go:embed search.sql
var searchSQL string

// Found is one garage in a list or on the map. Money is text.
type Found struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	Address      string   `json:"address"`
	Area         string   `json:"area"`
	District     string   `json:"district"`
	Latitude     float64  `json:"latitude"`
	Longitude    float64  `json:"longitude"`
	PricePerHour string   `json:"price_per_hour"`
	TotalPrice   string   `json:"total_price"` // for the chosen period
	AvgRating    float64  `json:"avg_rating"`
	ReviewCount  int      `json:"review_count"`
	OpenTime     string   `json:"open_time"`
	CloseTime    string   `json:"close_time"`
	DistanceM    float64  `json:"distance_m"`
	SpacesLeft   int      `json:"spaces_left"` // all through the chosen period
	Amenities    []string `json:"amenities"`
	ImagePath    *string  `json:"image_path"`
	PayAtGarage  bool     `json:"pay_at_garage"`
	PayOnline    bool     `json:"pay_online"`
}

// Pick is a recommendation, with every reason that this garage wins.
type Pick struct {
	For    []string `json:"for"` // best_match, nearest, cheapest, best_rated
	Garage Found    `json:"garage"`
}

type Results struct {
	Total   int     `json:"total"`
	Garages []Found `json:"garages"` // at most listed
	Picks   []Pick  `json:"picks"`
}

const (
	listed      = 100
	minRadius   = 200.0
	maxRadius   = 25_000.0
	cacheFor    = 20 * time.Second
	badPosition = "Select a location in Bangladesh"
)

type Search struct {
	platform.Period
	Lat, Lng, Radius float64
	NearLat, NearLng float64 // where distances are measured from
	Vehicle          string
	MaxPrice         *string
	Amenities        []string
	OnlyFree         bool
	Sort             string
}

// readPlace rounds to 4 decimals, about 11 m. Then people in one spot share a cached
// answer, and no exact position of a person is kept, not even for seconds.
func readPlace(q url.Values, latName, lngName string) (lat, lng float64, ok bool) {
	lat, err1 := strconv.ParseFloat(q.Get(latName), 64)
	lng, err2 := strconv.ParseFloat(q.Get(lngName), 64)
	if err1 != nil || err2 != nil || !inBangladesh(lat, lng) {
		return 0, 0, false
	}
	return math.Round(lat*1e4) / 1e4, math.Round(lng*1e4) / 1e4, true
}

// inBangladesh is also false for NaN.
func inBangladesh(lat, lng float64) bool {
	return lat >= south && lat <= north && lng >= west && lng <= east
}

func readSearch(q url.Values, now time.Time) (s Search, bad *platform.Problem) {
	var ok bool
	if s.Lat, s.Lng, ok = readPlace(q, "lat", "lng"); !ok {
		return s, platform.Invalid(badPosition)
	}
	s.NearLat, s.NearLng = s.Lat, s.Lng
	if q.Has("near_lat") || q.Has("near_lng") {
		if s.NearLat, s.NearLng, ok = readPlace(q, "near_lat", "near_lng"); !ok {
			return s, platform.Invalid(badPosition)
		}
	}
	s.Radius = 5000
	if v := q.Get("radius"); v != "" {
		r, err := strconv.ParseFloat(v, 64)
		if err != nil || !(r >= minRadius && r <= maxRadius) {
			return s, platform.Invalid(fmt.Sprintf("Choose a distance between %g m and %g km", minRadius, maxRadius/1000))
		}
		s.Radius = math.Ceil(r/100) * 100
	}
	if s.Period, bad = platform.ReadPeriod(q, now); bad != nil {
		return s, bad
	}
	if s.Vehicle = cmp.Or(q.Get("vehicle"), "car"); !vehicleTypes[s.Vehicle] {
		return s, platform.Invalid("Choose a vehicle type")
	}
	if v := q.Get("max_price"); v != "" {
		if !price.MatchString(v) {
			return s, platform.Invalid("Enter a valid hourly price")
		}
		s.MaxPrice = &v
	}
	if v := q.Get("amenities"); v != "" {
		s.Amenities = strings.Split(strings.ToLower(v), ",")
		slices.Sort(s.Amenities)
		s.Amenities = slices.Compact(s.Amenities)
		if len(s.Amenities) > 20 || slices.ContainsFunc(s.Amenities, func(id string) bool { return !uuid.MatchString(id) }) {
			return s, platform.Invalid(badAmenity)
		}
	}
	switch q.Get("available") {
	case "", "false":
	case "true":
		s.OnlyFree = true
	default:
		return s, platform.Invalid("Check the details and try again")
	}
	if s.Sort = cmp.Or(q.Get("sort"), "distance"); s.Sort != "distance" && s.Sort != "price" && s.Sort != "rating" {
		return s, platform.Invalid("Choose how to sort the garages")
	}
	return s, nil
}

func (s Search) key() string {
	maxPrice := ""
	if s.MaxPrice != nil {
		maxPrice = *s.MaxPrice
	}
	text := fmt.Sprint(s.Lat, s.Lng, s.Radius, s.NearLat, s.NearLng, s.From.Unix(), s.To.Unix(), s.Vehicle, "|", maxPrice, "|", s.Amenities, s.OnlyFree, s.Sort)
	return fmt.Sprintf("search:%x", sha256.Sum256([]byte(text)))
}

// CachedSearch answers with JSON. PostgreSQL stays the source of truth: a booking checks
// the spaces again, so an answer that is a few seconds old can do no harm.
func (s *Store) CachedSearch(ctx context.Context, rdb *redis.Client, q Search) ([]byte, error) {
	short := func() (context.Context, context.CancelFunc) { return context.WithTimeout(ctx, 250*time.Millisecond) }
	key := q.key()
	get, done := short()
	saved, err := rdb.Get(get, key).Bytes()
	done()
	if err == nil {
		return saved, nil
	}
	works := errors.Is(err, redis.Nil) // nothing saved, but Redis answers
	res, err := s.Search(ctx, q)
	if err != nil {
		return nil, err
	}
	body, err := json.Marshal(res)
	if err == nil && works {
		set, done := short()
		defer done()
		rdb.Set(set, key, body, cacheFor)
	}
	return body, err
}

func (s *Store) Search(ctx context.Context, q Search) (Results, error) {
	amenities := q.Amenities
	if amenities == nil {
		amenities = []string{}
	}
	rows, err := s.DB.Query(ctx, searchSQL, q.Lng, q.Lat, q.Radius, q.From, q.To, q.Vehicle, q.MaxPrice, amenities, q.NearLng, q.NearLat, !s.OnlineOff)
	if err != nil {
		return Results{}, err
	}
	found, err := pgx.CollectRows(rows, pgx.RowToStructByPos[Found])
	if err != nil {
		return Results{}, err
	}
	// What can be booked: it has a space, and there is a way to pay.
	free := slices.DeleteFunc(slices.Clone(found), func(g Found) bool { return g.SpacesLeft < 1 || !g.PayOnline && !g.PayAtGarage })
	if q.OnlyFree {
		found = free
	}
	res := Results{Total: len(found), Garages: found, Picks: picks(free, q.Radius)}
	switch q.Sort {
	case "price":
		res.Garages = sorted(found, byPrice)
	case "rating":
		res.Garages = sorted(found, byRating)
	}
	res.Garages = res.Garages[:min(len(found), listed)]
	return res, nil
}

func amount(s string) float64 { v, _ := strconv.ParseFloat(s, 64); return v } // to compare, never to bill

func byDistance(a, b Found) int {
	return cmp.Or(cmp.Compare(a.DistanceM, b.DistanceM), cmp.Compare(a.ID, b.ID))
}
func byPrice(a, b Found) int {
	return cmp.Or(cmp.Compare(amount(a.TotalPrice), amount(b.TotalPrice)), byDistance(a, b))
}

// byRating puts garages without reviews last.
func byRating(a, b Found) int {
	return cmp.Or(cmp.Compare(min(b.ReviewCount, 1), min(a.ReviewCount, 1)),
		cmp.Compare(fairRating(b.AvgRating, b.ReviewCount), fairRating(a.AvgRating, a.ReviewCount)), byDistance(a, b))
}

func sorted(gs []Found, by func(a, b Found) int) []Found {
	return slices.SortedFunc(slices.Values(gs), by)
}

// picks chooses among garages with a free space. One that wins twice is listed once.
func picks(free []Found, radius float64) []Pick {
	out := []Pick{}
	if len(free) == 0 {
		return out
	}
	byID := map[string]Found{}
	cs := make([]Candidate, len(free))
	for i, g := range free {
		byID[g.ID] = g
		cs[i] = Candidate{ID: g.ID, DistanceM: g.DistanceM, Price: amount(g.TotalPrice), AvgRating: g.AvgRating, Reviews: g.ReviewCount}
		radius = max(radius, g.DistanceM) // distances may start outside the area
	}
	add := func(reason string, g Found) {
		if i := slices.IndexFunc(out, func(p Pick) bool { return p.Garage.ID == g.ID }); i >= 0 {
			out[i].For = append(out[i].For, reason)
			return
		}
		out = append(out, Pick{For: []string{reason}, Garage: g})
	}
	add("best_match", byID[Rank(cs, radius, DefaultWeights)[0].ID])
	add("nearest", slices.MinFunc(free, byDistance))
	add("cheapest", slices.MinFunc(free, byPrice))
	if best := slices.MinFunc(free, byRating); best.ReviewCount > 0 {
		add("best_rated", best)
	}
	return out
}

// Details is what anyone may see of a garage that takes bookings.
type Details struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	Address      string   `json:"address"`
	Area         string   `json:"area"`
	District     string   `json:"district"`
	Landmark     *string  `json:"landmark"`
	PostalCode   *string  `json:"postal_code"`
	Latitude     float64  `json:"latitude"`
	Longitude    float64  `json:"longitude"`
	PricePerHour string   `json:"price_per_hour"`
	TotalPrice   string   `json:"total_price"`
	TotalSpaces  int      `json:"total_spaces"`
	SpacesLeft   int      `json:"spaces_left"`
	IsOpen       bool     `json:"is_open"` // all through the chosen period
	VehicleType  string   `json:"vehicle_type"`
	OpenTime     string   `json:"open_time"`
	CloseTime    string   `json:"close_time"`
	Description  *string  `json:"description"`
	AvgRating    float64  `json:"avg_rating"`
	ReviewCount  int      `json:"review_count"`
	Amenities    []string `json:"amenities"`
	ImagePath    *string  `json:"image_path"`
	PayOnline    bool     `json:"pay_online"`
	PayAtGarage  bool     `json:"pay_at_garage"`
}

func (s *Store) Details(ctx context.Context, id string, p platform.Period) (Details, error) {
	return platform.Single[Details](s.DB.Query(ctx, `
		select g.id::text, g.name, g.address, g.area, g.district, g.landmark, g.postal_code, g.latitude, g.longitude,
		       g.price_per_hour::text, (g.price_per_hour * ceil(extract(epoch from ($3::timestamptz - $2::timestamptz)) / 3600))::text,
		       g.total_spaces, greatest(g.total_spaces - booking.peak_usage(g.id, $2::timestamptz, $3::timestamptz), 0),
		       $2::timestamptz at time zone 'Asia/Dhaka' >= ($2::timestamptz at time zone 'Asia/Dhaka')::date + g.open_time
		         and $3::timestamptz at time zone 'Asia/Dhaka' <= ($2::timestamptz at time zone 'Asia/Dhaka')::date + g.close_time,
		       g.vehicle_type, left(g.open_time::text, 5), left(g.close_time::text, 5), g.description, g.avg_rating::float8, g.review_count,
		       array(select a.name from garage.garage_amenities x join garage.amenities a on a.id = x.amenity_id
		             where x.garage_id = g.id and a.is_active order by a.name),
		       (select storage_path from garage.garage_images where garage_id = g.id and is_primary),
		       $4::boolean, g.pay_at_garage
		from garage.garages g where g.id = $1::uuid and g.takes_bookings`, id, p.From, p.To, !s.OnlineOff))
}
