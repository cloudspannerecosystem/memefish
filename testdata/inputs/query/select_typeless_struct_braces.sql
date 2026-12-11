SELECT
  (STRUCT {n: 1, s: "ok"}).s AS inferred,
  ARRAY_LENGTH([STRUCT {}]) AS typeless_empty,
  ARRAY_LENGTH([STRUCT<>{}]) AS typed_empty
