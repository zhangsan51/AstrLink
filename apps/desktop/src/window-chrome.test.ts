// @vitest-environment happy-dom

import { afterEach, describe, expect, it } from "vitest";

import { getDesktopPlatform } from "./window-chrome";

afterEach(() => {
  delete window.nsgo;
  delete window.__ASTRLINK_NATIVE__;
  Reflect.deleteProperty(window, "__ASTRLINK_DESKTOP_PLATFORM__");
});

describe("desktop platform detection", () => {
  it("keeps browser previews free of desktop chrome", () => {
    window.__ASTRLINK_DESKTOP_PLATFORM__ = "windows";
    expect(getDesktopPlatform()).toBe("browser");
  });

  it.each(["macos", "windows"] as const)(
    "accepts the injected %s desktop platform",
    (platform) => {
      window.__ASTRLINK_NATIVE__ = true;
      window.nsgo = { postMessage: () => {} };
      window.__ASTRLINK_DESKTOP_PLATFORM__ = platform;

      expect(getDesktopPlatform()).toBe(platform);
    },
  );

  it("fails closed when an unknown platform is injected", () => {
    window.__ASTRLINK_NATIVE__ = true;
    window.nsgo = { postMessage: () => {} };
    window.__ASTRLINK_DESKTOP_PLATFORM__ = "unknown";

    expect(getDesktopPlatform()).toBe("browser");
  });
});
