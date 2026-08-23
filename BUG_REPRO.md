# Bug reproduction

The branch workflow currently accepts a direct-write action for a protected branch. Create a branch from the seeded GitHub Flow template, request the direct-write transition with protection enabled, and observe that the operation succeeds instead of returning the workflow transition error.
