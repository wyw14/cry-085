# Bug reproduction

The migration state machine allows a canary plan to roll back before it has been applied. Move a plan to canary and request rollback; the operation succeeds when it should report an invalid migration state.
