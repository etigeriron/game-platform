import { RpcError, GrpcStatusCode } from "@protobuf-ts/runtime-rpc";

/**
 * Game platform error wrapping gRPC status codes.
 */
export class GamePlatformError extends Error {
  readonly grpcCode: GrpcStatusCode;
  readonly errorCode: string;

  constructor(grpcCode: GrpcStatusCode, errorCode: string, message: string) {
    super(message);
    this.name = "GamePlatformError";
    this.grpcCode = grpcCode;
    this.errorCode = errorCode;
  }

  get isRetryable(): boolean {
    return (
      this.grpcCode === GrpcStatusCode.UNAVAILABLE ||
      this.grpcCode === GrpcStatusCode.DEADLINE_EXCEEDED ||
      this.grpcCode === GrpcStatusCode.RESOURCE_EXHAUSTED
    );
  }

  get isAuthError(): boolean {
    return this.grpcCode === GrpcStatusCode.UNAUTHENTICATED;
  }

  static fromRpcError(err: RpcError): GamePlatformError {
    let msg = err.message;
    let code = "";
    // Parse "[CODE] message" format
    if (msg.startsWith("[")) {
      const endBracket = msg.indexOf("]");
      if (endBracket > 0) {
        code = msg.substring(1, endBracket);
        msg = msg.substring(endBracket + 2);
      }
    }
    return new GamePlatformError(
      (err.code as unknown as GrpcStatusCode) ?? GrpcStatusCode.UNKNOWN,
      code,
      msg
    );
  }
}
