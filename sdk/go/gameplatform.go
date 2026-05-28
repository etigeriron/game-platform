// Package gameplatformsdk provides a high-level client for the Game Platform gRPC API.
package gameplatformsdk

import (
	"fmt"
	"log"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// GamePlatformClient is the main entry point for the SDK.
type GamePlatformClient struct {
	conn         *grpc.ClientConn
	accessToken  string
	refreshToken string
	tokenExpiry  time.Time
	debug        bool
	retryOpts    RetryOptions

	Auth *AuthService
	Game *GameService
}

// Option configures the GamePlatformClient.
type Option func(*GamePlatformClient)

// WithDebug enables debug logging.
func WithDebug(debug bool) Option {
	return func(c *GamePlatformClient) { c.debug = debug }
}

// WithRetry sets retry options.
func WithRetry(opts RetryOptions) Option {
	return func(c *GamePlatformClient) { c.retryOpts = opts }
}

// NewClient creates a new GamePlatformClient connected to the given server.
func NewClient(serverAddr string, opts ...Option) (*GamePlatformClient, error) {
	client := &GamePlatformClient{
		retryOpts: DefaultRetryOptions(),
	}

	for _, opt := range opts {
		opt(client)
	}

	conn, err := grpc.NewClient(
		serverAddr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithUnaryInterceptor(authUnaryInterceptor(client)),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to %s: %w", serverAddr, err)
	}

	client.conn = conn
	client.Auth = newAuthService(client, conn)
	client.Game = newGameService(client, conn)

	return client, nil
}

// IsTokenExpired returns true if the access token has expired.
func (c *GamePlatformClient) IsTokenExpired() bool {
	return !c.tokenExpiry.IsZero() && time.Now().After(c.tokenExpiry)
}

func (c *GamePlatformClient) setTokens(access, refresh string, expiresIn int64) {
	c.accessToken = access
	c.refreshToken = refresh
	c.tokenExpiry = time.Now().Add(time.Duration(expiresIn) * time.Second)
}

func (c *GamePlatformClient) clearTokens() {
	c.accessToken = ""
	c.refreshToken = ""
	c.tokenExpiry = time.Time{}
}

func (c *GamePlatformClient) log(msg string) {
	if c.debug {
		log.Printf("[GamePlatformSDK] %s", msg)
	}
}

// Close closes the underlying gRPC connection.
func (c *GamePlatformClient) Close() error {
	return c.conn.Close()
}
