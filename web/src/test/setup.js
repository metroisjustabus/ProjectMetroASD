import "@testing-library/jest-dom/vitest";
import { cleanup } from "@testing-library/react";
import { afterEach } from "vitest";
import { expireSession } from "../auth.js";

function createMemoryStorage() {
  const store = new Map();
  return {
    get length() {
      return store.size;
    },
    clear() {
      store.clear();
    },
    getItem(key) {
      return store.has(String(key)) ? store.get(String(key)) : null;
    },
    key(index) {
      return Array.from(store.keys())[index] ?? null;
    },
    removeItem(key) {
      store.delete(String(key));
    },
    setItem(key, value) {
      store.set(String(key), String(value));
    },
  };
}

// Node 25+ defines globalThis.localStorage/sessionStorage getters returning undefined without
// --localstorage-file, which shadows jsdom's Storage in Vitest 2. Provide an in-memory fallback
// only when Storage is missing so tests work identically on Node 20 and Node 25+.
for (const name of ["localStorage", "sessionStorage"]) {
  if (typeof window[name]?.clear !== "function") {
    Object.defineProperty(window, name, {
      configurable: true,
      writable: true,
      value: createMemoryStorage(),
    });
  }
}

afterEach(() => {
  cleanup();
  expireSession();
  window.localStorage.clear();
  window.sessionStorage.clear();
});
