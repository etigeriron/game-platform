import { RpcError } from "@protobuf-ts/runtime-rpc";

export interface RetryOptions {
  maxRetries: number;
  initialBackoffMs: number;
  maxBackoffMs: number;
  backoffMultiplier: number;
}

export const defaultRetryOptions: RetryOptions = {
  maxRetries: 3,
  initialBackoffMs: 200,
  maxBackoffMs: 5000,
  backoffMultiplier: 2.0,
};

function isRetryable(code: string): boolean {
  return (
    code === "UNAVAILABLE" ||
    code === "DEADLINE_EXCEEDED" ||
    code === "RESOURCE_EXHAUSTED"
  );
}

export async function withRetry<T>(
  fn: () => Promise<T>,
  opts: RetryOptions = defaultRetryOptions
): Promise<T> {
  let attempt = 0;
  let backoff = opts.initialBackoffMs;

  while (true) {
    try {
      return await fn();
    } catch (err) {
      if (err instanceof RpcError && isRetryable(err.code) && attempt < opts.maxRetries) {
        attempt++;
        const jitter = Math.random() * 50;
        await new Promise((r) => setTimeout(r, backoff + jitter));
        backoff = Math.min(backoff * opts.backoffMultiplier, opts.maxBackoffMs);
      } else {
        throw err;
      }
    }
  }
}
