# Token test data

| File                       | Tests                                                                                     |
| -------------------------- | ----------------------------------------------------------------------------------------- |
| `sample_tokens.json`       | `Encode` from the last count, every token type, both digit sets, standard and extended   |
| `token_encode_tokens.json` | `Encode` with random keys, starting codes, value dividers and formats, counts up to 2000 |
| `token_decode_tokens.json` | `Decode` on simulated devices: new, older, replayed, far-ahead and random tokens          |

In `sample_tokens.json`, `count` is the last count and `new_count` the token's own count.

In `token_decode_tokens.json`, `want_token_type` is 10 for an invalid token and 11 for a
token already used, which `Decode` returns as `ErrInvalid` and `ErrAlreadyUsed`.
`want_value` is `null` for DisablePAYG and CounterSync, and `used_counts` is `null` for
a device with no used counts yet.
