# Bug reproduction

Error responses lose the request correlation identifier. Send a request with `X-Request-ID` that reaches a business error and inspect the JSON error body; its `request_id` is empty even though the response header is present.
