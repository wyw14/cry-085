# Bug reproduction

The commit preflight accepts an unsigned commit when it has an author and hash. Run the preflight with a valid subject but no signature and observe that the result is allowed instead of reporting `signature_required`.
