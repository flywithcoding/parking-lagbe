package garage

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"parkinglagbe/internal/platform"
)

// Garage is what its owner sees. Money is text.
type Garage struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	Address      string   `json:"address"`
	Division     *string  `json:"division"`
	District     string   `json:"district"`
	Area         string   `json:"area"`
	Landmark     *string  `json:"landmark"`
	PostalCode   *string  `json:"postal_code"`
	Latitude     float64  `json:"latitude"`
	Longitude    float64  `json:"longitude"`
	PricePerHour string   `json:"price_per_hour"`
	TotalSpaces  int      `json:"total_spaces"`
	SpacesLeft   int      `json:"spaces_left"` // at this moment
	VehicleType  string   `json:"vehicle_type"`
	OpenTime     string   `json:"open_time"` // 06:00
	CloseTime    string   `json:"close_time"`
	Description  *string  `json:"description"`
	IsActive     bool     `json:"is_active"`
	IsSuspended  bool     `json:"is_suspended"`
	AvgRating    string   `json:"avg_rating"`
	ReviewCount  int      `json:"review_count"`
	AmenityIDs   []string `json:"amenity_ids"`
	ImagePath    *string  `json:"image_path"`
	UpdatedAt    string   `json:"updated_at"`
	PayAtGarage  bool     `json:"pay_at_garage"` // the driver may pay the owner on the spot
	PayOnline    bool     `json:"pay_online"`    // the same for every garage. An owner without either gets no bookings
}

type Amenity struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type Store struct {
	DB        *pgxpool.Pool
	OnlineOff bool // SSLCommerz has no keys
}

const selectGarage = `
	select g.id::text, g.name, g.address, g.division, g.district, g.area, g.landmark, g.postal_code,
	       g.latitude, g.longitude, g.price_per_hour::text, g.total_spaces,
	       greatest(g.total_spaces - booking.peak_usage(g.id, now(), now() + interval '1 second'), 0),
	       g.vehicle_type, left(g.open_time::text, 5), left(g.close_time::text, 5), g.description,
	       g.is_active, g.is_suspended or g.owner_suspended, g.avg_rating::text, g.review_count,
	       array(select amenity_id::text from garage.garage_amenities where garage_id = g.id order by 1),
	       (select storage_path from garage.garage_images where garage_id = g.id and is_primary),
	       to_json(g.updated_at) #>> '{}', g.pay_at_garage, $3::boolean
	from garage.garages g `

func (s *Store) Amenities(ctx context.Context) ([]Amenity, error) {
	rows, err := s.DB.Query(ctx, `select id::text, name from garage.amenities where is_active order by name`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Amenity])
}

func (s *Store) Mine(ctx context.Context, ownerID string) ([]Garage, error) {
	rows, err := s.DB.Query(ctx, selectGarage+`where g.owner_id = $1::uuid and $2::text = '' order by g.created_at desc, g.id`, ownerID, "", !s.OnlineOff)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Garage])
}

func (s *Store) One(ctx context.Context, ownerID, id string) (Garage, error) {
	return s.one(ctx, s.DB, ownerID, id)
}

type querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

func (s *Store) one(ctx context.Context, db querier, ownerID, id string) (Garage, error) {
	return platform.Single[Garage](db.Query(ctx, selectGarage+`where g.id = $2::uuid and g.owner_id = $1::uuid`, ownerID, id, !s.OnlineOff))
}

// Create also accepts the same garage twice. On a bad connection the owner may never see
// our answer and send the form again. Every form has its own photo, so a photo that is
// already in use means that this garage exists: then it takes the newest entries.
func (s *Store) Create(ctx context.Context, ownerID string, c Change) (g Garage, err error) {
	err = pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `select pg_advisory_xact_lock(hashtextextended('image:' || $1::text, 0))`, *c.ImagePath); err != nil {
			return err
		}
		var id string
		err := tx.QueryRow(ctx, `
			select g.id::text from garage.garages g join garage.garage_images i on i.garage_id = g.id
			where i.storage_path = $2::text and g.owner_id = $1::uuid limit 1`, ownerID, *c.ImagePath).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			err = tx.QueryRow(ctx, `
				insert into garage.garages (owner_id, name, address, district, area, latitude, longitude,
				                            price_per_hour, total_spaces, vehicle_type, open_time, close_time)
				values ($1::uuid, $2::text, $3::text, $4::text, $5::text, $6::float8, $7::float8,
				        $8::text::numeric, $9::int, $10::text, $11::text::time, $12::text::time)
				returning id::text`, ownerID, c.Name, c.Address, c.District, c.Area, c.Latitude, c.Longitude,
				c.PricePerHour, c.TotalSpaces, c.VehicleType, c.OpenTime, c.CloseTime).Scan(&id)
		}
		if err != nil {
			return err
		}
		g, err = s.change(ctx, tx, ownerID, id, c)
		return err
	})
	return g, err
}

func (s *Store) Change(ctx context.Context, ownerID, id string, c Change) (g Garage, err error) {
	err = pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) (err error) {
		g, err = s.change(ctx, tx, ownerID, id, c)
		return err
	})
	return g, err
}

func (s *Store) change(ctx context.Context, tx pgx.Tx, ownerID, id string, c Change) (none Garage, err error) {
	tag, err := tx.Exec(ctx, `
		update garage.garages set
			name           = coalesce($3::text, name),
			address        = coalesce($4::text, address),
			division       = case when $5::text is null then division else nullif($5::text, '') end,
			district       = coalesce($6::text, district),
			area           = coalesce($7::text, area),
			landmark       = case when $8::text is null then landmark else nullif($8::text, '') end,
			postal_code    = case when $9::text is null then postal_code else nullif($9::text, '') end,
			latitude       = coalesce($10::float8, latitude),
			longitude      = coalesce($11::float8, longitude),
			price_per_hour = coalesce($12::text::numeric, price_per_hour),
			total_spaces   = coalesce($13::int, total_spaces),
			vehicle_type   = coalesce($14::text, vehicle_type),
			open_time      = coalesce($15::text::time, open_time),
			close_time     = coalesce($16::text::time, close_time),
			description    = case when $17::text is null then description else nullif($17::text, '') end,
			is_active      = coalesce($18::boolean, is_active),
			pay_at_garage  = coalesce($19::boolean, pay_at_garage)
		where id = $2::uuid and owner_id = $1::uuid`,
		ownerID, id, c.Name, c.Address, c.Division, c.District, c.Area, c.Landmark, c.PostalCode, c.Latitude, c.Longitude,
		c.PricePerHour, c.TotalSpaces, c.VehicleType, c.OpenTime, c.CloseTime, c.Description, c.IsActive, c.PayAtGarage)
	if err != nil {
		return none, err
	}
	if tag.RowsAffected() == 0 {
		return none, platform.ErrNotFound
	}
	// From here on the garage is the caller's, and its row is locked.
	if c.AmenityIDs != nil {
		if _, err := tx.Exec(ctx, `delete from garage.garage_amenities where garage_id = $1::uuid`, id); err != nil {
			return none, err
		}
		if _, err := tx.Exec(ctx, `
			insert into garage.garage_amenities (garage_id, amenity_id)
			select distinct $1::uuid, a::uuid from unnest($2::text[]) a`, id, *c.AmenityIDs); err != nil {
			return none, err
		}
	}
	if c.ImagePath != nil {
		// One photo for now. The table has room for more.
		if _, err := tx.Exec(ctx, `delete from garage.garage_images where garage_id = $1::uuid and storage_path <> $2::text`, id, *c.ImagePath); err != nil {
			return none, err
		}
		if _, err := tx.Exec(ctx, `
			insert into garage.garage_images (garage_id, storage_path, is_primary)
			select $1::uuid, $2::text, true
			where not exists (select 1 from garage.garage_images where garage_id = $1::uuid)`, id, *c.ImagePath); err != nil {
			return none, err
		}
	}
	return s.one(ctx, tx, ownerID, id)
}
