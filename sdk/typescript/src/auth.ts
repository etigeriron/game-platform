import { RpcTransport } from "@protobuf-ts/runtime-rpc";
import { AuthServiceClient } from "./generated/auth/v1/auth.client";
import { GamePlatformClient } from "./client";
import { GamePlatformError } from "./errors";
import { withRetry } from "./retry";
import { RpcError } from "@protobuf-ts/runtime-rpc";

export class AuthServiceWrapper {
  private readonly _grpc: AuthServiceClient;
  private readonly _client: GamePlatformClient;

  constructor(client: GamePlatformClient, transport: RpcTransport) {
    this._client = client;
    this._grpc = new AuthServiceClient(transport);
  }

  async socialLogin(provider: string, token: string): Promise<{ accessToken: string; refreshToken: string; expiresIn: number }> {
    this._client.log(`socialLogin provider=${provider}`);
    try {
      const { response } = await withRetry(
        () => this._grpc.socialLogin({ provider, token }),
        this._client.retryOptions
      );
      this._client._setTokens(response.accessToken, response.refreshToken, Number(response.expiresIn));
      return { accessToken: response.accessToken, refreshToken: response.refreshToken, expiresIn: Number(response.expiresIn) };
    } catch (err) {
      throw err instanceof RpcError ? GamePlatformError.fromRpcError(err) : err;
    }
  }

  async guestLogin(deviceId: string): Promise<{ accessToken: string; refreshToken: string; expiresIn: number }> {
    this._client.log(`guestLogin deviceId=${deviceId}`);
    try {
      const { response } = await withRetry(
        () => this._grpc.guestLogin({ deviceId }),
        this._client.retryOptions
      );
      this._client._setTokens(response.accessToken, response.refreshToken, Number(response.expiresIn));
      return { accessToken: response.accessToken, refreshToken: response.refreshToken, expiresIn: Number(response.expiresIn) };
    } catch (err) {
      throw err instanceof RpcError ? GamePlatformError.fromRpcError(err) : err;
    }
  }

  async refreshToken(): Promise<void> {
    this._client.log("refreshToken");
    const refreshTok = this._client.refreshTokenValue;
    if (!refreshTok) throw new GamePlatformError(16, "NO_REFRESH_TOKEN", "No refresh token available");
    try {
      const { response } = await this._grpc.refreshToken({ refreshToken: refreshTok });
      this._client._setTokens(response.accessToken, response.refreshToken, Number(response.expiresIn));
    } catch (err) {
      throw err instanceof RpcError ? GamePlatformError.fromRpcError(err) : err;
    }
  }

  async logout(): Promise<void> {
    this._client.log("logout");
    try {
      await this._grpc.logout({});
      this._client._clearTokens();
    } catch (err) {
      throw err instanceof RpcError ? GamePlatformError.fromRpcError(err) : err;
    }
  }
}
