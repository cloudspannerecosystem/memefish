SELECT
  (SELECT AS `VALUE` 1 AS n) AS named,
  (SELECT AS value.Box 1 AS n) AS qualified,
  (SELECT AS `value`.Box 1 AS n) AS quoted_prefix,
  (SELECT AS VALUE 1 AS n) AS scalar,
  (SELECT 1 AS n |> SELECT AS `Value` n) AS pipe_named,
  (SELECT 1 AS n |> SELECT AS value.Box n) AS pipe_qualified,
  (SELECT 1 AS n |> SELECT AS VALUE n) AS pipe_scalar,
  (SELECT AS `value.Box` 1 AS n) AS quoted_type
