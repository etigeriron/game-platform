import {
  RpcInterceptor,
  UnaryCall,
  NextUnaryFn,
  MethodInfo,
  RpcOptions,
} from "@protobuf-ts/runtime-rpc";

/**
 * Interceptor that attaches Bearer token to every outgoing request.
 */
export function authInterceptor(getToken: () => string | null): RpcInterceptor {
  return {
    interceptUnary(
      next: NextUnaryFn,
      method: MethodInfo,
      input: object,
      options: RpcOptions
    ): UnaryCall {
      const token = getToken();
      if (token) {
        if (!options.meta) {
          options.meta = {};
        }
        options.meta["authorization"] = `Bearer ${token}`;
      }
      return next(method, input, options);
    },
  };
}
