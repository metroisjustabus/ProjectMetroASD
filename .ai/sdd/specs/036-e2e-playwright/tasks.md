# Tasks - End-to-End Testing with Playwright

Branch: `feature/M3-e2e-playwright` · Issue #35 · Owner Rodrigo Rodrigues

## Task Checklist

- [ ] **T1 - Setup Playwright & Docker** (E2E-01)
  - Create `e2e/` folder and `package.json`.
  - Configure `playwright.config.ts` to use `BASE_URL`.
  - Create `deploy/docker-compose.e2e.yml` to run the tests in a container.

- [ ] **T2 - Seeding & Auth Setup** (E2E-04)
  - Write a `global-setup.ts` that ensures the DB has a valid passenger and staff user.

- [ ] **T3 - Passenger Journey Test** (E2E-02)
  - Implement `passenger.spec.ts`: consult, login, buy ticket, check wallet.

- [ ] **T4 - Staff Journey Test** (E2E-03)
  - Implement `staff.spec.ts`: login, validate ticket (via API), check occupancy.

- [ ] **T5 - Documentation** (E2E-05)
  - Update `docs/testing.md` with commands to run E2E.
  - Document the #88 limitation.

- [ ] **T6 - AI Log entry**