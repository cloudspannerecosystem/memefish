CREATE SEARCH INDEX AlbumsIndex ON Albums(TitleTokens)
ORDER BY Seq, Title COLLATE 'und:ci'
