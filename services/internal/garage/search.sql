-- $1 lng, $2 lat, $3 radius in metres: the area to search
-- $4 from, $5 to, $6 vehicle type
-- $7 highest price per hour, or null. $8 amenities that a garage must all have
-- $9 lng, $10 lat: where distances are measured from
-- $11 whether anyone can pay online now
select g.id::text, g.name, g.address, g.area, g.district, g.latitude, g.longitude, g.price_per_hour::text,
       (g.price_per_hour * ceil(extract(epoch from ($5::timestamptz - $4::timestamptz)) / 3600))::text,
       g.avg_rating::float8, g.review_count, left(g.open_time::text, 5), left(g.close_time::text, 5),
       extensions.st_distance(g.geog, extensions.st_setsrid(extensions.st_makepoint($9::float8, $10::float8), 4326)::extensions.geography) as distance_m,
       greatest(g.total_spaces - booking.peak_usage(g.id, $4::timestamptz, $5::timestamptz), 0) as spaces_left,
       array(select a.name from garage.garage_amenities x join garage.amenities a on a.id = x.amenity_id
             where x.garage_id = g.id and a.is_active order by a.name),
       (select storage_path from garage.garage_images where garage_id = g.id and is_primary),
       g.pay_at_garage, $11::boolean
from garage.garages g,
     (select extensions.st_setsrid(extensions.st_makepoint($1::float8, $2::float8), 4326)::extensions.geography as geog) p
where g.takes_bookings
  and g.vehicle_type = $6::text
  and extensions.st_dwithin(g.geog, p.geog, $3::float8)
  and $4::timestamptz at time zone 'Asia/Dhaka' >= ($4::timestamptz at time zone 'Asia/Dhaka')::date + g.open_time
  and $5::timestamptz at time zone 'Asia/Dhaka' <= ($4::timestamptz at time zone 'Asia/Dhaka')::date + g.close_time
  and ($7::text is null or g.price_per_hour <= $7::text::numeric)
  and (cardinality($8::text[]) = 0 or (select count(*) from garage.garage_amenities x
       where x.garage_id = g.id and x.amenity_id = any($8::text[]::uuid[])) = cardinality($8::text[]))
order by distance_m, g.id
limit 2000
