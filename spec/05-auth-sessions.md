# 05 — Authentication & Sessions

## Mechanism

Cookie-based session authentication using `github.com/gin-contrib/sessions` with a cookie store (encrypted, signed).

**No JWT.** **No OAuth for users.** **No token refresh.** Session is valid until the cookie expires or the user logs out.

---

## Session Configuration

Defined in `cmd/api/main.go`:

| Property | Value |
|----------|-------|
| Store type | `sessions.NewCookieStore([]byte(cfg.Secret))` |
| Session name | `"mysession"` |
| Secret | `SESSION_SECRET` env var (default: `"super-secret-key"`) |
| Cookie path | `/` |
| MaxAge | `86400 * 7` seconds (7 days) |
| HttpOnly | `true` |
| Secure | `true` only when `GIN_MODE=release` |
| SameSite | `http.SameSiteLaxMode` |

---

## Session Keys

| Key | Type | Set on | Contains |
|-----|------|--------|----------|
| `user_id` | `uint` | Successful login | User's DB ID |
| `username` | `string` | Successful login | User's username |
| `role` | `string` | Successful login | `"user"` or `"admin"` |

---

## Login Flow

```
POST /login
  │
  ├── Parse form: username, password
  │
  ├── db.Where("username = ?", username).First(&user)
  │   └── Not found → 401 HTML: "User not found"
  │
  ├── bcrypt.CompareHashAndPassword(user.Password, []byte(password))
  │   └── Mismatch → 401 HTML: "Incorrect password"
  │
  ├── session.Set("user_id", user.ID)
  ├── session.Set("username", user.Username)
  ├── session.Set("role", user.Role)
  ├── session.Save()
  │   └── Error → 500 HTML: "Session error"
  │
  └── 302 → /dashboard
```

**Note:** GORM soft-delete filter applies automatically — deleted users (deleted_at IS NOT NULL) cannot log in.

---

## Logout Flow

```
GET /logout
  │
  ├── session.Clear()
  ├── session.Save()
  └── 302 → /login
```

---

## AuthRequired Middleware

Defined in `internal/middleware/auth.go`. Applied to all non-public routes.

```
Request arrives
  │
  ├── session.Get("user_id")
  │   └── nil → log deny + 302 /login + c.Abort()
  │
  └── non-nil → c.Next()
```

The middleware only checks **presence** of `user_id`. It does not verify the ID still exists in the database on each request.

---

## Route Authorization Matrix

| Route | Auth | Role |
|-------|------|------|
| GET `/healthz` | None | — |
| GET `/readyz` | None | — |
| GET `/metrics` | None | — |
| GET `/login` | None | — |
| POST `/login` | None | — |
| GET `/logout` | None | — |
| GET `/` | None (redirect target requires auth) | — |
| **All `/dashboard` and below** | `AuthRequired` | — |
| GET `/config` | `AuthRequired` + `role == "admin"` | admin only |
| All other `/config/*` POST routes | `AuthRequired` | any (no role check) |
| POST `/sync/status` | `AuthRequired` + explicit `user_id` nil check | any |
| POST `/kpi/send-report` | `AuthRequired` + explicit `user_id` nil check | any |

---

## Role-Based Access Control

### Role: `"user"`

- Can view and interact with all pages except `/config`
- Can create VMs, update statuses, log incidents, manage KB
- Cannot access the admin configuration panel

### Role: `"admin"`

- All `"user"` permissions
- Can access `GET /config` (admin panel)
- Can create/delete users, configure integrations, manage GDrive backup

### Role Check Location

Only `GET /config` has an in-handler role check:

```go
if role, _ := c.Get("role"); role != "admin" {
    c.Redirect(302, "/dashboard")
    return
}
```

All other "admin" operations (`POST /config/*`) rely only on `AuthRequired` (session present). A non-admin user with a valid session can call these endpoints directly.

---

## Password Security

| Property | Value |
|----------|-------|
| Algorithm | bcrypt |
| Cost | 10 (CLI: `cmd/admin/users.go`) |
| Storage column | `password_hash` VARCHAR(255) |
| Comparison | `bcrypt.CompareHashAndPassword` |

---

## Security Gaps

| Gap | Description | Risk |
|-----|-------------|------|
| No admin role gate on config POSTs | Any authenticated user can call `POST /config/users/create`, `POST /config/integrations`, `POST /backup/trigger`, etc. | Medium |
| No DB re-validation on each request | `AuthRequired` checks session but not whether user still exists or is un-deleted. A soft-deleted user with an active cookie retains access until cookie expires. | Low (7-day window) |
| Secure cookie off in non-release mode | In development (`GIN_MODE != release`) the session cookie is sent over HTTP without `Secure` flag. | Low (dev only) |
| Self-delete protection only by ID comparison | Blocking self-delete by comparing `session["user_id"]` with `:id` param. No admin count check — the last admin can be deleted by another admin. | Medium |
| Default SESSION_SECRET | `"super-secret-key"` as fallback. If `SESSION_SECRET` is not set in production, session cookies are signed with a known-public value. | High if not overridden |
