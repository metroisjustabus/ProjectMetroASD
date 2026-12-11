# Tasks - End-to-End Testing with Playwright

Branch: `feature/M3-e2e-playwright` · Issue #89 · Owner Rodrigo Rodrigues

## Task Checklist

- [x] **T1 - Setup Playwright & Docker** (E2E-01)
  - Create `e2e/` folder and `package.json`.
  - Configure `playwright.config.ts` to use `BASE_URL`.
  - Create `deploy/docker-compose.e2e.yml` to run the tests in a container.

- [x] **T2 - Seeding & Auth Setup** (E2E-04)
  - Write a `global-setup.ts` that ensures the DB has a valid passenger and staff user.

- [x] **T3 - Passenger Journey Test** (E2E-02)
  - Implement `passenger.spec.ts`: consult, login, buy ticket, check wallet.

- [x] **T4 - Staff Journey Test** (E2E-03)
  - Implement `staff.spec.ts`: login, validate ticket (via API), check occupancy.

- [x] **T5 - Documentation** (E2E-05)
  - Update `docs/testing.md` with commands to run E2E.
  - Document the #88 limitation.

- [x] **T6 - AI Log entry**

## Evidence (2026-12-11)

In a container on the network of the local stack's `https` service, against the local stack: **2 passed**, twice in a row (passenger 0.9–1.2 s, staff 0.8 s). The second run
used a new passenger and did not depend on the first. The staff test checks occupancy before and after:
it must go up by exactly one (E2E-03). The history of earlier failed runs is in `e2e/README.md`.

## Deviations from the approved design (need human approval)

1. **No test container:** the author removed `deploy/docker-compose.e2e.yml` (commit `2b17e8d`), so the
   suite runs on the developer's machine with `npx playwright test`. It uses `https://localhost:8443`
   (`E2E_BASE_URL`), not `http://web:8080`: sign-in only works over the HTTPS origin accepted by the
   Core (spec 017).
2. **Isolation (E2E-04):** each run creates a new passenger (`e2e-<id>@example.test`) in
   `global-setup.ts`, instead of temporary volumes. The suite runs against the normal local stack and
   leaves only that passenger and its validated ticket behind. Staff is the account from `AUTH_STAFF_*`.
3. **Documentation (T5):** the commands are in `e2e/README.md`; `docs/testing.md` does not exist.
4. **Staff validation goes through the WebApp form**, not the API, because #88 is done.
5. The suite does not run in CI; it needs the full stack (limitation).

