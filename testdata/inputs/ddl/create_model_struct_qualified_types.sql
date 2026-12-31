CREATE MODEL m
INPUT (x STRUCT<a `string`.Message, b STRING(10)>)
OUTPUT (y STRUCT<c ARRAY<`bytes`.Message>, d BYTES(10)>)
REMOTE
