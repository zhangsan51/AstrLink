import { hasNativeHost } from "./native-host/presence";

export type DesktopPlatform = "browser" | "macos" | "windows";
export type WindowControl = "close" | "maximize" | "minimize";

export interface WindowControlLayout {
  start: WindowControl[];
  end: WindowControl[];
}

export function getDesktopPlatform(): DesktopPlatform {
  if (!hasNativeHost()) {
    return "browser";
  }

  switch (window.__ASTRLINK_DESKTOP_PLATFORM__) {
    case "macos":
    case "windows":
      return window.__ASTRLINK_DESKTOP_PLATFORM__;
    default:
      return "browser";
  }
}
