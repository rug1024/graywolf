// First-evaluated module in the SPA. Its only job is to install the
// Android bearer-token wrappers around globalThis.fetch and
// globalThis.WebSocket BEFORE any other module begins evaluating.
// main.js imports this file as its very first import so the wrappers
// are in place by the time any store, component, or library issues
// its first request.
//
// This file is intentionally tiny and import-light. Adding heavy
// imports here defeats the purpose: if you import a store from here,
// that store's top-level fetches fire before the wrappers install.

import { installSecureFetch, installSecureWebSocket } from './lib/secureFetch.js';
import { Platform } from './lib/platform.js';

installSecureFetch();
installSecureWebSocket();

// The native shell fits the WebView inside the system bars. Mark it before
// mounting so CSS can avoid reserving the same status-bar space a second time.
// An Android browser without the app bridge keeps the ordinary web layout.
if (typeof document !== 'undefined') {
  document.documentElement.dataset.platform = Platform.kind;
}
