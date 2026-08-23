# Bug reproduction

An outbox event that repeatedly fails is removed from the pending queue without entering dead letters. Enqueue an audit event, make the handler fail, and observe that the dead-letter list remains empty after the retry limit.
