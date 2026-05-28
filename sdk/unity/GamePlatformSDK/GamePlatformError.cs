using System;
using Grpc.Core;

namespace GamePlatform.SDK
{
    /// <summary>
    /// Game platform error wrapping gRPC status codes.
    /// </summary>
    public class GamePlatformException : Exception
    {
        public StatusCode GrpcCode { get; }
        public string ErrorCode { get; }

        public GamePlatformException(StatusCode grpcCode, string errorCode, string message)
            : base(message)
        {
            GrpcCode = grpcCode;
            ErrorCode = errorCode;
        }

        public bool IsRetryable =>
            GrpcCode == StatusCode.Unavailable ||
            GrpcCode == StatusCode.DeadlineExceeded ||
            GrpcCode == StatusCode.ResourceExhausted;

        public bool IsAuthError =>
            GrpcCode == StatusCode.Unauthenticated;

        internal static GamePlatformException FromRpcException(RpcException ex)
        {
            var msg = ex.Status.Detail;
            var code = "";
            // Parse "[CODE] message" format from server
            if (msg.StartsWith("["))
            {
                var endBracket = msg.IndexOf(']');
                if (endBracket > 0)
                {
                    code = msg.Substring(1, endBracket - 1);
                    msg = msg.Substring(endBracket + 2);
                }
            }
            return new GamePlatformException(ex.StatusCode, code, msg);
        }
    }
}
