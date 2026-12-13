CREATE SEARCH INDEX AlbumsIndex ON Albums(TitleTokens)
PARTITION BY SingerId
ORDER BY Seq DESC
, INTERLEAVE IN Singers
OPTIONS (sort_order_sharding = true)
