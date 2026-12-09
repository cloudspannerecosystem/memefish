CREATE SEARCH INDEX AlbumsByTrackAndGenre ON Albums(Tokens)
UNNEST(Tracks) AS Track, UNNEST(Genres) AS Genre
