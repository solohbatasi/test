# API error contract

All API failures use a stable envelope:

```json
{
  "error": {
    "code": "validation_error",
    "message": "The submitted information is invalid.",
    "fields": {
      "email": ["A valid email address is required."]
    }
  },
  "request_id": "14ea0f055dc66fbd8c8e19f0676f9311"
}
```

`fields` appears only when useful. The `request_id` also appears in the `X-Request-ID` header and can be supplied to support staff.

| Code | Typical status | Meaning |
|---|---:|---|
| `validation_error` | 422 | Request data is invalid |
| `unauthorized` | 401 | Valid authentication is required |
| `forbidden` | 403 | The principal lacks permission or a browser security check failed |
| `not_found` | 404 | Resource does not exist or is intentionally concealed |
| `conflict` | 409 | State or optimistic-concurrency conflict |
| `rate_limited` | 429 | Request limit exceeded |
| `internal_error` | 500 | Unexpected server failure |
| `service_unavailable` | 503 | Required dependency is unavailable |

Malformed JSON and binding validation become field-aware `validation_error` responses. Unknown failures are logged internally and rendered as `internal_error`. SQL errors, stack traces, file paths, configuration, secrets, and internal dependency details are never returned.
