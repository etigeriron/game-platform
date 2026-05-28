using System;
using System.Threading;
using System.Threading.Tasks;
using Grpc.Core;

namespace GamePlatform.SDK
{
    public class RetryPolicy
    {
        public int MaxRetries { get; set; } = 3;
        public TimeSpan InitialBackoff { get; set; } = TimeSpan.FromMilliseconds(200);
        public TimeSpan MaxBackoff { get; set; } = TimeSpan.FromSeconds(5);
        public double BackoffMultiplier { get; set; } = 2.0;

        internal async Task<T> ExecuteAsync<T>(
            Func<Task<T>> action,
            CancellationToken ct = default)
        {
            var attempt = 0;
            var backoff = InitialBackoff;

            while (true)
            {
                try
                {
                    return await action();
                }
                catch (RpcException ex) when (IsRetryable(ex.StatusCode) && attempt < MaxRetries)
                {
                    attempt++;
                    var jitter = TimeSpan.FromMilliseconds(new Random().Next(0, 50));
                    await Task.Delay(backoff + jitter, ct);
                    backoff = TimeSpan.FromTicks(
                        Math.Min(
                            (long)(backoff.Ticks * BackoffMultiplier),
                            MaxBackoff.Ticks));
                }
            }
        }

        private static bool IsRetryable(StatusCode code) =>
            code == StatusCode.Unavailable ||
            code == StatusCode.DeadlineExceeded ||
            code == StatusCode.ResourceExhausted;
    }
}
