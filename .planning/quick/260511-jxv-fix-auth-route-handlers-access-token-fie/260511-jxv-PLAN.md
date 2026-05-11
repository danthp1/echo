---
type: quick
task_count: 1
files_modified:
  - services/frontend/app/api/auth/login/route.ts
  - services/frontend/app/api/auth/register/route.ts
autonomous: true
---

<objective>
Fix auth Route Handlers response field name mismatch.

The grpc-gateway JSON marshaler converts protobuf snake_case fields to camelCase
(access_token -> accessToken, user_id -> userId). Both login and register Route
Handlers destructure the wrong field names (access_token, user) causing the
session cookie to be set to `undefined` and the response body to contain
`{ user: undefined }`.

Purpose: Auth flow is completely broken — users cannot log in or register because
the session cookie receives no token value.

Output: Both Route Handlers correctly extract `accessToken` and `userId` from
the backend JSON response, set the cookie with the actual token, and return
a sanitized response without leaking the token.
</objective>

<context>
@services/frontend/app/api/auth/login/route.ts
@services/frontend/app/api/auth/register/route.ts
</context>

<tasks>

<task type="auto">
  <name>Task 1: Fix camelCase field destructuring in login and register Route Handlers</name>
  <files>services/frontend/app/api/auth/login/route.ts, services/frontend/app/api/auth/register/route.ts</files>
  <action>
In services/frontend/app/api/auth/login/route.ts (line 36):
- Change: `const { access_token, user } = data`
- To: `const { accessToken, userId } = data`
- Change line 39: `cookieStore.set('session', access_token, {`
- To: `cookieStore.set('session', accessToken, {`
- Change line 48: `return NextResponse.json({ user })`
- To: `return NextResponse.json({ user: { id: userId } })`

In services/frontend/app/api/auth/register/route.ts (line 46):
- Change: `const { access_token, user } = data`
- To: `const { accessToken, userId } = data`
- Change line 49: `cookieStore.set('session', access_token, {`
- To: `cookieStore.set('session', accessToken, {`
- Change line 58: `return NextResponse.json({ user }, { status: 201 })`
- To: `return NextResponse.json({ user: { id: userId } }, { status: 201 })`

PRESERVE all existing security constraints:
- CR-02 field extraction allowlist (email/password for login, email/password/username for register) — do NOT touch request parsing
- T-09-02 comment about never returning access_token to the browser — update comment to reference `accessToken` variable name
- T-09-01 sameSite: 'lax' cookie setting — do NOT touch cookie options
- The httpOnly/secure/sameSite/maxAge/path cookie options remain unchanged
  </action>
  <verify>
    <automated>cd /Users/I570118/Downloads/Reddit\ Clone && grep -n "accessToken" services/frontend/app/api/auth/login/route.ts services/frontend/app/api/auth/register/route.ts && grep -n "access_token" services/frontend/app/api/auth/login/route.ts services/frontend/app/api/auth/register/route.ts | grep -v "^.*:.*//.*access_token" | grep -c "access_token" | xargs test 0 -eq</automated>
  </verify>
  <done>
  - Both files destructure `accessToken` and `userId` (camelCase, matching grpc-gateway JSON output)
  - Cookie is set with `accessToken` value (not undefined)
  - Response returns `{ user: { id: userId } }` (not `{ user: undefined }`)
  - No occurrence of `access_token` in code (only in comments referencing the protobuf field name)
  - CR-02 request field allowlist unchanged
  - Cookie security settings (httpOnly, secure, sameSite, maxAge, path) unchanged
  </done>
</task>

</tasks>

<verification>
- `grep "accessToken" services/frontend/app/api/auth/login/route.ts` shows the variable in use
- `grep "userId" services/frontend/app/api/auth/register/route.ts` shows userId extraction
- `grep "access_token" services/frontend/app/api/auth/login/route.ts` only appears in comments
- TypeScript compiles without errors: `cd services/frontend && npx tsc --noEmit --strict app/api/auth/login/route.ts app/api/auth/register/route.ts 2>&1 | head -20`
</verification>

<success_criteria>
Auth Route Handlers correctly parse grpc-gateway camelCase JSON response fields,
set a valid session cookie with the actual JWT, and return a sanitized user object
to the browser without leaking the token.
</success_criteria>
