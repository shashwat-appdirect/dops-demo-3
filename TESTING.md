# Testing Documentation

This document describes the test suite for the dops-demo-3 application.

## Test Structure

### Backend Tests

#### Unit Tests

**Location:** `backend/handlers/*_test.go`, `backend/middleware/*_test.go`

**Coverage:**
- **Admin Handlers** (`admin_test.go`):
  - Admin login with valid/invalid passwords
  - Admin login with missing password configuration
  - Admin login with invalid JSON
  - Admin logout functionality

- **Registration Handlers** (`registration_test.go`):
  - Attendee registration validation (missing name, email, designation)
  - Invalid JSON handling

- **Sessions Handlers** (`sessions_test.go`):
  - Session creation validation (missing title)
  - Invalid JSON handling
  - Update session validation

- **Speakers Handlers** (`speakers_test.go`):
  - Speaker creation validation (missing name)
  - Invalid JSON handling
  - Update speaker validation

- **Auth Middleware** (`auth_test.go`):
  - Unauthenticated request rejection
  - Invalid session handling

#### Integration Tests

**Location:** `backend/integration/integration_test.go`

**Coverage:**
- Admin login/logout flow
- Protected route access without authentication

### Frontend Tests

#### Unit Tests

**Location:** `frontend/src/**/*.test.ts`, `frontend/src/**/*.test.tsx`

**Coverage:**
- **API Service** (`services/api.test.ts`):
  - `getAttendeeCount` - successful fetch and error handling
  - `register` - successful registration and error handling
  - `adminLogin` - login functionality
  - `adminLogout` - logout functionality
  - `getSpeakers` - speaker fetching with LinkedIn URL normalization
  - `createSpeaker` - speaker creation
  - `createSession` - session creation

- **RegistrationForm Component** (`components/RegistrationForm.test.tsx`):
  - Component rendering
  - Attendee count display
  - Form submission with valid data
  - Error message display on failure
  - Success message display
  - Submit button disabled state during loading

## Running Tests

### Backend Tests

```bash
cd backend
go test ./... -v
```

**Test Results:**
- All unit tests pass
- All integration tests pass
- Tests that require DB connection are skipped (marked for integration testing with real/mock DB)

### Frontend Tests

```bash
cd frontend
npm test
```

Or run once:
```bash
npm test -- --run
```

**Test Results:**
- All API service tests pass (9 tests)
- All component tests pass (6 tests)
- Total: 15 tests passing

## Test Dependencies

### Backend
- `github.com/stretchr/testify/assert` - Assertions
- `github.com/gin-gonic/gin` - HTTP framework
- `net/http/httptest` - HTTP testing utilities

### Frontend
- `vitest` - Test runner
- `@testing-library/react` - React component testing
- `@testing-library/jest-dom` - DOM matchers
- `@testing-library/user-event` - User interaction simulation
- `jsdom` - DOM environment for tests

## Test Coverage Summary

### Backend
- ✅ Admin authentication (login/logout)
- ✅ Input validation for all handlers
- ✅ Error handling
- ✅ Middleware authentication checks
- ✅ Integration test setup

### Frontend
- ✅ API service methods
- ✅ Component rendering
- ✅ User interactions
- ✅ Error handling
- ✅ Loading states

## Notes

1. **Database Mocking**: Tests that require database access are currently skipped in unit tests. For full integration testing with database operations, consider:
   - Using Firestore emulator
   - Setting up a test Firestore project
   - Implementing a more sophisticated mock layer

2. **React act() Warnings**: Some React component tests may show warnings about `act()`. These are non-blocking and tests still pass. The warnings occur due to async state updates in useEffect hooks.

3. **Test Environment**: Tests are designed to run independently without requiring external services (except where noted for integration tests).

## Future Improvements

1. Add more integration tests with Firestore emulator
2. Increase test coverage for edge cases
3. Add E2E tests using Playwright or Cypress
4. Add performance/load tests
5. Set up CI/CD pipeline with automated test execution

