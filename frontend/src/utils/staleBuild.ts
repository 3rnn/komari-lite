const RELOAD_KEY = "komari:stale-build-reload-at";
const RELOAD_WINDOW_MS = 10_000;

type ReloadStorage = Pick<Storage, "getItem" | "setItem">;

export function reloadForNewRelease(
  storage: ReloadStorage,
  reload: () => void,
  now: number = Date.now(),
): boolean {
  const last = Number(storage.getItem(RELOAD_KEY) ?? 0);
  if (Number.isFinite(last) && now - last < RELOAD_WINDOW_MS) return false;
  storage.setItem(RELOAD_KEY, String(now));
  reload();
  return true;
}

export function installStaleBuildRecovery(target: Window = window): void {
  target.addEventListener("vite:preloadError", (event) => {
    if (reloadForNewRelease(target.sessionStorage, () => target.location.reload())) {
      event.preventDefault();
    }
  });
}
