# Tasks - End-to-End Testing with Playwright

<<<<<<< HEAD
Branch: `feature/M3-e2e-playwright` · Issue #35 · Owner Rodrigo Rodrigues

## Task Checklist

- [ ] **T1 - Setup Playwright & Docker** (E2E-01)
=======
Branch: `feature/M3-e2e-playwright` · Issue #89 · Owner Rodrigo Rodrigues

## Task Checklist

- [x] **T1 - Setup Playwright & Docker** (E2E-01)
>>>>>>> f352be5d0d982f4f912fde9d5701df78cb236a8f
  - Create `e2e/` folder and `package.json`.
  - Configure `playwright.config.ts` to use `BASE_URL`.
  - Create `deploy/docker-compose.e2e.yml` to run the tests in a container.

<<<<<<< HEAD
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
=======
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

`docker compose --env-file deploy/.env -f deploy/docker-compose.local.yml -f deploy/docker-compose.e2e.yml run --rm e2e`
against the local stack: **2 passed**, twice in a row (passenger 0.9–1.2 s, staff 0.8 s). The second run
used a new passenger and did not depend on the first. The staff test checks occupancy before and after:
it must go up by exactly one (E2E-03). The history of earlier failed runs is in `e2e/README.md`.

## Deviations from the approved design (need human approval)

1. **Network:** the container shares the network of the `https` service (`network_mode: service:https`)
   and uses `https://localhost:8443`, not `http://web:8080`. Sign-in only works over the HTTPS origin
   accepted by the Core (spec 017), so `web:8080` cannot run the passenger or staff journeys.
2. **Isolation (E2E-04):** each run creates a new passenger (`e2e-<id>@example.test`) in
   `global-setup.ts`, instead of temporary volumes. The suite runs against the normal local stack and
   leaves only that passenger and its validated ticket behind. Staff is the account from `AUTH_STAFF_*`.
3. **Documentation (T5):** the commands are in `e2e/README.md`; `docs/testing.md` does not exist.
4. **Staff validation goes through the WebApp form**, not the API, because #88 is done.
5. The suite does not run in CI; it needs the full stack (limitation).

>>>>>>> f352be5d0d982f4f912fde9d5701df78cb236a8f
