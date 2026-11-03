import {
  CheckEmailAvailabilityAPIResponse,
  CheckPasswordResetTokenValidityAPIResponse,
  ConfirmPasswordResetAPIRequest,
  ResetPasswordAPIRequest,
  ResetPasswordAPIResponse,
  SignInAPIRequest,
  SignInAPIResponse,
  SignUpAPIRequest,
  SignUpAPIResponse,
  VerifyEmailAPIRequest,
  VerifyEmailAPIResponse,
} from "@/features/auth/types";
import { api } from "@/shared/libs/api";

const PREFIX: string = "/auth";

const EMAIL: string = "/email";
const PASSWORD: string = "/password";

const authApi = {
  signIn: async (
    form: SignInAPIRequest,
  ): Promise<APIResponse<SignInAPIResponse>> => {
    return await api<APIResponse<SignInAPIResponse>>(`${PREFIX}/signin`, {
      method: "POST",
      body: form,
    });
  },

  signUp: async (
    form: SignUpAPIRequest,
  ): Promise<APIResponse<SignUpAPIResponse>> => {
    return await api<APIResponse<SignUpAPIResponse>>(`${PREFIX}/signup`, {
      method: "POST",
      body: form,
    });
  },

  email: {
    checkAvailability: async (email: string): Promise<boolean> => {
      const res = await api<APIResponse<CheckEmailAvailabilityAPIResponse>>(
        `${PREFIX}${EMAIL}/available?email=${encodeURIComponent(email)}`,
        { method: "GET" },
      );
      return res.data?.is_available ?? false;
    },

    verify: async (
      token: string,
      form: VerifyEmailAPIRequest,
    ): Promise<APIResponse<VerifyEmailAPIResponse>> => {
      return await api<APIResponse<VerifyEmailAPIResponse>>(
        `${PREFIX}${EMAIL}/verification/confirm?token=${encodeURIComponent(token)}`,
        {
          method: "POST",
          body: form,
          requiresAuth: true,
        },
      );
    },
  },

  password: {
    reset: async (
      form: ResetPasswordAPIRequest,
    ): Promise<APIResponse<ResetPasswordAPIResponse>> => {
      return await api<APIResponse<ResetPasswordAPIResponse>>(
        `${PREFIX}${PASSWORD}/reset`,
        {
          method: "POST",
          body: form,
        },
      );
    },

    confirmReset: async (
      form: ConfirmPasswordResetAPIRequest,
    ): Promise<APIResponse> => {
      return await api<APIResponse>(`${PREFIX}${PASSWORD}/reset/confirm`, {
        method: "POST",
        body: form,
      });
    },

    checkResetTokenValidity: async (token: string): Promise<boolean> => {
      const res = await api<
        APIResponse<CheckPasswordResetTokenValidityAPIResponse>
      >(`${PREFIX}${PASSWORD}/reset/valid?token=${encodeURIComponent(token)}`, {
        method: "GET",
      });
      return res.data?.is_valid ?? false;
    },
  },
};

export default authApi;
