/**
 * Extracts the base path from the current URL.
 * For /discord/link/connect -> /discord/link
 * For /myapp/admin/dashboard -> /myapp/admin
 */
export function getBasePath(): string {
  const path = window.location.pathname;
  const match = path.match(/^(.*\/(link|admin))/);
  return match ? match[1] : '/';
}

/**
 * Gets the API base URL for the current app.
 * For link app: /discord/link/api
 * For admin app: /discord/admin/api
 */
export function getApiBase(): string {
  return `${getBasePath()}/api`;
}
