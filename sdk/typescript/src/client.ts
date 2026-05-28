import { GrpcTransport } from "@protobuf-ts/grpc-transport";
import { GrpcWebFetchTransport } from "@protobuf-ts/grpcweb-transport";
import { RpcTransport, RpcInterceptor } from "@protobuf-ts/runtime-rpc";
import { ChannelCredentials } from "@grpc/grpc-js";
import { authInterceptor } from "./interceptor";
import { AuthServiceWrapper } from "./auth";
import { GameServiceWrapper } from "./game";
import { RetryOptions, defaultRetryOptions } from "./retry";

export interface GamePlatformClientOptions {
  /** gRPC server URL, e.g. "http://localhost:51316" */
  serverUrl: string;
  /** Use gRPC-Web transport (for browsers). Default: false (Node.js gRPC). */
  useGrpcWeb?: boolean;
  /** Enable debug logging. */
  debug?: boolean;
  /** Retry policy options. */
  retry?: Partial<RetryOptions>;
}

/**
 * Main entry point for the Game Platform TypeScript SDK.
 */
export class GamePlatformClient {
  private _accessToken: string | null = null;
  private _refreshToken: string | null = null;
  private _tokenExpiresAt: Date | null = null;
  private readonly _transport: RpcTransport;
  readonly debug: boolean;
  readonly retryOptions: RetryOptions;

  readonly auth: AuthServiceWrapper;
  readonly game: GameServiceWrapper;

  constructor(options: GamePlatformClientOptions) {
    this.debug = options.debug ?? false;
    this.retryOptions = { ...defaultRetryOptions, ...options.retry };

    const interceptors: RpcInterceptor[] = [
      authInterceptor(() => this._accessToken),
    ];

    if (options.useGrpcWeb) {
      this._transport = new GrpcWebFetchTransport({
        baseUrl: options.serverUrl,
        interceptors,
      });
    } else {
      this._transport = new GrpcTransport({
        host: options.serverUrl,
        channelCredentials: ChannelCredentials.createInsecure(),
        interceptors,
      });
    }

    this.auth = new AuthServiceWrapper(this, this._transport);
    this.game = new GameServiceWrapper(this, this._transport);
  }

  get accessToken(): string | null { return this._accessToken; }
  get refreshTokenValue(): string | null { return this._refreshToken; }
  get isTokenExpired(): boolean {
    return this._tokenExpiresAt !== null && new Date() >= this._tokenExpiresAt;
  }

  /** @internal */
  _setTokens(access: string, refresh: string, expiresIn: number): void {
    this._accessToken = access;
    this._refreshToken = refresh;
    this._tokenExpiresAt = new Date(Date.now() + expiresIn * 1000);
  }

  /** @internal */
  _clearTokens(): void {
    this._accessToken = null;
    this._refreshToken = null;
    this._tokenExpiresAt = null;
  }

  log(message: string): void {
    if (this.debug) {
      console.log(`[GamePlatformSDK] ${message}`);
    }
  }
}
