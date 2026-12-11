SELECT
  CAST(B'' AS date /* package */ . Date) AS d,
  SAFE_CAST(B'' AS date.Date) AS safe_d,
  ARRAY<STRUCT<d date.Date>>[] AS nested,
  CAST(NULL AS `interval`.Box) AS quoted_keyword,
  CAST('2026-12-11' AS DATE) AS builtin
