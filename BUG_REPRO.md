# Bug reproduction

Freshly issued access tokens are rejected immediately. Create a session, send the returned access token to the validation method within its lifetime, and observe an invalid result before any revocation.
