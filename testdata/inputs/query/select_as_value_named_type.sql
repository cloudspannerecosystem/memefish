SELECT
  (SELECT AS `Value` 1 AS n) AS named,
  (SELECT AS value.Box 1 AS n) AS qualified,
  (SELECT AS `value`.Box 1 AS n) AS quoted_prefix,
  (SELECT AS VALUE 1 AS n) AS scalar,
  (SELECT 1 AS n |> SELECT AS `Value` n) AS pipe_named
