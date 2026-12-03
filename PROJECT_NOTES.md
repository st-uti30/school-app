# Project coverage

This implementation follows the requested tutorial topics:

## Section 12
- Relational tables: `majors`, `students.major_id`, `users`
- FOREIGN KEY with `ON DELETE RESTRICT`
- JOIN for the dashboard and API responses
- Prepared statements / placeholders for SQL values
- bcrypt password hashing and verification
- Random server-side sessions and logout
- Login middleware and admin-only middleware
- Admin user creation, role validation, duplicate username handling

## Section 13
- JSON API with method/path routes and status codes
- Strict JSON decoding and validation
- API login, current-user endpoint and logout
- CSRF token in session, HTML forms and API header
- POST-only web delete
- Per-IP failed-login rate limiting
- 30-minute idle session timeout and cleanup
- Security headers
- 1 MB request-body cap
- Secure-cookie environment switch
- HTTP read/write/idle timeouts

The deliberately unsafe SQL-injection route and the simulated evil website are not included in
the finished application because the tutorial explicitly says to remove these demonstration
artifacts after the lesson.
