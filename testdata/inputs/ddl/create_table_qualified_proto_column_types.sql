CREATE TABLE type_audit.column_quoted_all (
  id INT64 NOT NULL,
  v date.Date,
  other date.Date,
  other_array ARRAY<date.Date>,
) PRIMARY KEY(id)
