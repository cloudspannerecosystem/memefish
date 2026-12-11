CREATE SEARCH INDEX AlbumsByTrack ON Albums(Tokens)
UNNEST(Tracks) AS Track
PARTITION BY Track
