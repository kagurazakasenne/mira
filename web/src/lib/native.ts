// Bridge to the Mira Android shell (see android/). The app injects a
// `window.MiraApp` object into the WebView; in a normal browser it is absent
// and every helper here is a no-op.

export interface MiraAppBridge {
  /** Tell the native shell which theme is showing so status-bar icons match. */
  setTheme: (theme: 'light' | 'dark') => void;
  /** Ask the shell to open its server picker (change LAN server). */
  openServerPicker: () => void;
  /** Shell version name, e.g. "1.1.0". */
  getVersion: () => string;
  /** Server origin the shell is currently showing. */
  getServerUrl: () => string;
}

declare global {
  interface Window {
    MiraApp?: MiraAppBridge;
  }
}

export function nativeBridge(): MiraAppBridge | undefined {
  if (typeof window === 'undefined') return undefined;
  return window.MiraApp;
}

export function isNativeApp(): boolean {
  return Boolean(nativeBridge());
}

export function notifyNativeTheme(theme: 'light' | 'dark'): void {
  try {
    nativeBridge()?.setTheme(theme);
  } catch {
    /* the bridge is best-effort; never break the page over it */
  }
}
