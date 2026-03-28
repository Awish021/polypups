import "@testing-library/jest-dom/vitest";
import { cleanup } from "@testing-library/react";
import { afterEach } from "vitest";

const storageData = new Map<string, string>();

const storageMock: Storage = {
  clear: () => {
    storageData.clear();
  },
  getItem: (key: string) => {
    const value = storageData.get(key);
    return value ?? null;
  },
  key: (index: number) => Array.from(storageData.keys())[index] ?? null,
  removeItem: (key: string) => {
    storageData.delete(key);
  },
  setItem: (key: string, value: string) => {
    storageData.set(key, value);
  },
  get length() {
    return storageData.size;
  }
};

Object.defineProperty(globalThis, "localStorage", {
  value: storageMock,
  writable: true
});

afterEach(() => {
  cleanup();
  localStorage.clear();
});
