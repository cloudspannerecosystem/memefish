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
) PRIMARY KEY(id)
