# Logical export format

`example-export.json` illustrates the shape produced by `quorumkvctl export` and
consumed by `quorumkvctl import`. It is for reference only: its
`checksum_sha256` is a placeholder, so `quorumkvctl import` will correctly
refuse to load this exact file. Run `quorumkvctl export` against a real
namespace to produce a file with a valid checksum.

Keys and values are base64-encoded so that binary-safe data round-trips
losslessly through JSON.
