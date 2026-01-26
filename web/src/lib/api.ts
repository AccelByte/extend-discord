import { getApiBase } from './basePath';

const getApiBaseUrl = () => getApiBase();

export interface FeatureFlags {
  usernameRequired: boolean;
}

export async function getConfig(): Promise<FeatureFlags> {
  const response = await fetch(`${getApiBaseUrl()}/config`);
  return response.json();
}

export interface LinkResponse {
  success: boolean;
  userId?: string;
  displayName?: string;
  message?: string;
  error?: string;
  needsVerification?: boolean;
  email?: string;
  verificationToken?: string;
}

export interface RegisterRequest {
  email: string;
  password: string;
  username?: string;
  uniqueDisplayName?: string;
  country: string;
  dateOfBirth: string;
  linkingToken: string;
  discordId: string;
}

export async function registerAndLink(data: RegisterRequest): Promise<LinkResponse> {
  const response = await fetch(`${getApiBaseUrl()}/register`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(data),
  });
  return response.json();
}

export async function loginAndLink(
  username: string,
  password: string,
  linkingToken: string,
  discordId: string
): Promise<LinkResponse> {
  const response = await fetch(`${getApiBaseUrl()}/login`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ username, password, linkingToken, discordId }),
  });
  return response.json();
}

export async function sendVerificationCode(userId: string, email: string, verificationToken: string): Promise<LinkResponse> {
  const response = await fetch(`${getApiBaseUrl()}/send-verification-code`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ userId, email, verificationToken }),
  });
  return response.json();
}

export async function verifyEmail(userId: string, code: string, discordId: string, verificationToken: string): Promise<LinkResponse> {
  const response = await fetch(`${getApiBaseUrl()}/verify-email`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ userId, code, discordId, verificationToken }),
  });
  return response.json();
}
