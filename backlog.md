# URL Shortener — Backlog

## Current Status

- [x] MongoDB connection.
- [x] Create short URLs via `POST /api/v1/shorten`.
- [x] Generate random Base62 codes (7 characters).
- [x] Store URLs in the `urls` collection.
- [x] Redirect users via `GET /:code`.
- [x] Verify redirects in the browser.
- [x] Verify stored documents in MongoDB Compass.

## High Priority

### 1. Handle Duplicate URL Submissions
- [ ] Decide how repeated submissions of the same `original_url` should behave.
- [ ] Decide whether to return an existing short URL or generate a new one.
- [ ] If URL reuse is required, implement a lookup by `original_url`.

**Current behavior:** Every POST request creates a new document with a different `_id`, even when the original URL is identical.

### 2. Fix URL Retrieval via API
- [ ] Test `GET /:code` using curl.
- [ ] Investigate the difference between GET and HEAD requests.
- [ ] Add support for `HEAD /:code` if necessary.
- [ ] Decide whether a separate API endpoint should return short URL information as JSON.

**Discovered issue:** `curl -I http://localhost:8080/:code` returned 404, although opening the same URL in a browser successfully redirected to the original destination.

**Likely cause:** `curl -I` sends a HEAD request, while Gin currently registers only a GET route.

### 3. Add Logging
- [ ] Log incoming HTTP requests.
- [ ] Log short URL creation.
- [ ] Log successful redirects.
- [ ] Log MongoDB errors.
- [ ] Log code generation errors.
- [ ] Include HTTP status codes and request execution time.

**Current state:** Business-level logging has not been implemented yet. The application currently uses Gin's default middleware via `gin.Default()`.

### 4. Improve MongoDB Error Handling
- [ ] Retry code generation only on Duplicate Key Errors.
- [ ] Do not hide database connection or insertion errors behind retries.
- [ ] Distinguish `mongo.ErrNoDocuments` from other database errors.
- [ ] Return 404 only when a short code genuinely does not exist.
- [ ] Return 500 for internal database errors.

### 5. Add Context Support
- [ ] Pass `context.Context` from Gin handlers to the service layer.
- [ ] Remove `context.Background()` from business logic.
- [ ] Pass the context through to the repository layer.

## Medium Priority

### 6. Implement Click Tracking
- [ ] Increment `clicks` on every successful redirect.
- [ ] Add a repository method for atomic counter increments.
- [ ] Verify correctness under concurrent updates.

### 7. Implement URL Expiration
- [ ] Allow users to specify `expires_at`.
- [ ] Check expiration before redirecting.
- [ ] Return an appropriate HTTP response for expired links.
- [ ] Decide whether expired documents should be automatically deleted.

### 8. Improve Validation
- [ ] Validate submitted URLs.
- [ ] Handle empty and malformed values.
- [ ] Add URL length limits.
- [ ] Validate the `SHORT_CODE_LEN` configuration.

### 9. Improve Application Configuration
- [ ] Verify `.env` loading.
- [ ] Properly disconnect the MongoDB client on shutdown.
- [ ] Configure Gin Release Mode for production.
- [ ] Configure trusted proxies when deploying behind a reverse proxy.

## Low Priority

### 10. Testing
- [ ] Unit tests for short code generation.
- [ ] Unit tests for the service layer.
- [ ] Repository tests with MongoDB.
- [ ] HTTP handler tests.
- [ ] Test requests with non-existent codes.
- [ ] Test repeated URL submissions.
- [ ] Test URL expiration.

### 11. Documentation
- [ ] Write a README.
- [ ] Document installation and startup instructions.
- [ ] Document environment variables.
- [ ] Add API request and response examples.
- [ ] Document the project structure.

### 12. Deployment
- [ ] Create a Dockerfile.
- [ ] Add Docker Compose with the application and MongoDB.
- [ ] Configure production environment variables.
- [ ] Deploy the application to a server.

---

## API Endpoints

| Method | Endpoint | Status |
|---|---|---|
| GET | `/api/v1/health` | Implemented |
| POST | `/api/v1/shorten` | Implemented |
| GET | `/:code` | Implemented |

## Tech Stack

- Go
- Gin
- MongoDB
- MongoDB Go Driver v2

## MVP Completion Criteria

- [ ] Create short URLs.
- [ ] Handle repeated URL submissions correctly.
- [ ] Redirect users through short URLs.
- [ ] Handle errors and non-existent links.
- [ ] Log essential operations.
- [ ] Track link clicks.
- [ ] Support URL expiration.
- [ ] Cover core functionality with tests.
- [ ] Support Docker deployment.