SELECT
  STRUCT<n INT64>{n: 1}.n AS braced,
  (STRUCT<n INT64>(1)).n AS parenthesized
