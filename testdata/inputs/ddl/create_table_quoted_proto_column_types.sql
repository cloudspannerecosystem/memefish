CREATE TABLE type_audit.proto_columns (
  id INT64 NOT NULL,
  component_quoted `date`.Date,
  whole_quoted `date.Date`,
  unqualified `JSON`,
  root_date `Date`,
  scalar DATE,
  sized STRING(32),
  uuid UUID,
  qualified_uuid `UUID`.Message,
  root_pg `PG`,
  qualified_pg `PG`.NUMERIC,
  pg_array ARRAY<`PG`.Message>,
) PRIMARY KEY(id)
