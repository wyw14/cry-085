# Bug reproduction

An approved exception remains active after its expiry timestamp during a short grace window. Query the exception at a time after `ExpiresAt` and observe that policy checks still treat it as active.
