CREATE SEARCH INDEX AlbumsIndex ON Albums(TitleTokens)
ORDER BY Seq + 1
