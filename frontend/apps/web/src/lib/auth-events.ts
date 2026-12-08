/**
 * Fired on the window whenever the stored account changes (sign up, sign in,
 * sign out). The current account context listens for it so it can re-read
 * storage without a full page reload: client-side navigation after signing in
 * does not remount the provider.
 */
export const ACCOUNT_CHANGED = 'axernel-account-changed'

/**
 * Fired on the window when the backend refuses to renew the login session:
 * the person is signed out, whatever the app still holds in memory. The
 * client raises it so that it needs to know nothing about accounts.
 */
export const SESSION_EXPIRED = 'axernel-session-expired'
