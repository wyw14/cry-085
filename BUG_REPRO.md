# Bug reproduction

The merge review endpoint accepts an approval carrying an older aggregate version. Submit one approval with a stale expected version and observe that it is stored rather than returning the optimistic concurrency conflict.
