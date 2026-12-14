CREATE SEARCH INDEX AlbumsByTrack ON Albums(Tokens)
UNNEST(Tracks) AS Track
PARTITION BY SingerId, Track
, INTERLEAVE IN Singers
OPTIONS (sort_order_sharding = true)
