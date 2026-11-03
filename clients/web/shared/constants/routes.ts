const AUTH: string = "/auth";
const LEGAL: string = "/legal";

const ROUTES = {
  HOME: "/",
  PROFILE: "/profile",
  SEARCH: "/search",
  CART: "/cart",
  NOTIFICATIONS: "/notifications",
  AUTH: {
    FORGOT_PASSWORD: `${AUTH}/forgot-password`,
    RESET_PASSWORD: `${AUTH}/reset-password`,
    SIGN_IN: `${AUTH}/sign-in`,
    SIGN_UP: `${AUTH}/sign-up`,
    VERIFY_EMAIL: `${AUTH}/verify-email`,
  },
  LEGAL: {
    PRIVACY_POLICY: `${LEGAL}/privacy-policy`,
    TOS: `${LEGAL}/terms-of-service`,
  },
} as const;

export default ROUTES;
