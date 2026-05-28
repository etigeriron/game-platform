package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"google.golang.org/protobuf/types/known/structpb"

	gameplatformsdk "github.com/lagneid/game-platform/sdk/go"
	gamev1 "github.com/lagneid/game-platform/sdk/go/proto/game/v1"
)

const gameID = "your-game-id"

func main() {
	ctx := context.Background()

	// ============================================================
	// 1. Initialize client with options
	// ============================================================
	client, err := gameplatformsdk.NewClient("localhost:51316",
		gameplatformsdk.WithDebug(true),
		gameplatformsdk.WithRetry(gameplatformsdk.RetryOptions{
			MaxRetries:        3,
			InitialBackoff:    200 * time.Millisecond,
			MaxBackoff:        5 * time.Second,
			BackoffMultiplier: 2.0,
		}),
	)
	if err != nil {
		log.Fatalf("Failed to create client: %v", err)
	}
	defer client.Close()

	// ============================================================
	// 2. Authentication
	// ============================================================
	fmt.Println("\n=== Authentication ===")

	// Guest login
	tokens, err := client.Auth.GuestLogin(ctx, "device-example-12345")
	if err != nil {
		log.Fatalf("Login failed: %v", err)
	}
	fmt.Printf("Logged in! Access token expires in %ds\n", tokens.ExpiresIn)
	fmt.Printf("Token expired? %v\n", client.IsTokenExpired())

	// Token refresh
	if err := client.Auth.RefreshToken(ctx); err != nil {
		fmt.Printf("Token refresh: %v\n", err)
	} else {
		fmt.Println("Token refreshed successfully")
	}

	// ============================================================
	// 3. Game Init
	// ============================================================
	fmt.Println("\n=== Game Init ===")
	initResp, err := client.Game.GameInit(ctx, gameID, "ios")
	if err != nil {
		fmt.Printf("GameInit error: %v\n", err)
	} else {
		if initResp.Maintenance != nil {
			fmt.Printf("Maintenance: %s\n", initResp.Maintenance.Status)
		}
		if initResp.Version != nil {
			fmt.Printf("Version: %s (min: %s)\n", initResp.Version.Version, initResp.Version.MinVersion)
		}
	}

	// ============================================================
	// 4. Banners
	// ============================================================
	fmt.Println("\n=== Banners ===")
	banners, err := client.Game.ListActiveBanners(ctx, gameID, "ios")
	if err != nil {
		fmt.Printf("Banners error: %v\n", err)
	} else {
		fmt.Printf("Found %d active banners\n", len(banners))
		for _, b := range banners {
			fmt.Printf("  - [%s] %s -> %s\n", b.Position, b.Title, b.LinkUrl)
		}
		if len(banners) > 0 {
			if err := client.Game.RecordBannerClick(ctx, gameID, banners[0].Id); err != nil {
				fmt.Printf("  Click error: %v\n", err)
			} else {
				fmt.Printf("  Clicked banner: %s\n", banners[0].Title)
			}
		}
	}

	// ============================================================
	// 5. Events
	// ============================================================
	fmt.Println("\n=== Events ===")
	events, err := client.Game.ListActiveEvents(ctx, gameID)
	if err != nil {
		fmt.Printf("Events error: %v\n", err)
	} else {
		fmt.Printf("Found %d active events\n", len(events))
		for _, e := range events {
			fmt.Printf("  - [%s] %s (%s)\n", e.EventType, e.Title, e.Status)
		}
		if len(events) > 0 {
			p, err := client.Game.ParticipateEvent(ctx, gameID, events[0].Id)
			if err != nil {
				fmt.Printf("  Participate error: %v\n", err)
			} else {
				fmt.Printf("  Participated! Rewarded: %v\n", p.Rewarded)
			}
			claim, err := client.Game.ClaimEventReward(ctx, gameID, events[0].Id)
			if err != nil {
				fmt.Printf("  Claim error: %v\n", err)
			} else {
				fmt.Printf("  Claimed! Rewarded: %v\n", claim.Rewarded)
			}
		}
	}

	// ============================================================
	// 6. Push Token
	// ============================================================
	fmt.Println("\n=== Push Token ===")
	pushToken, err := client.Game.RegisterPushToken(ctx, gameID, "ios", "example-fcm-token-abc123")
	if err != nil {
		fmt.Printf("Register push error: %v\n", err)
	} else {
		fmt.Printf("Push token registered: %s (active: %v)\n", pushToken.Id, pushToken.IsActive)
	}

	if err := client.Game.UnregisterPushToken(ctx, gameID); err != nil {
		fmt.Printf("Unregister push error: %v\n", err)
	} else {
		fmt.Println("Push token unregistered")
	}

	// ============================================================
	// 7. Products & Payments
	// ============================================================
	fmt.Println("\n=== Products & Payments ===")
	products, err := client.Game.ListProducts(ctx, gameID)
	if err != nil {
		fmt.Printf("Products error: %v\n", err)
	} else {
		fmt.Printf("Found %d products\n", len(products))
		for _, p := range products {
			fmt.Printf("  - %s: %s %.2f %s\n", p.Name, p.ProductType, p.Price, p.Currency)
		}
	}

	_, err = client.Game.VerifyReceipt(ctx, gameID, "apple", "product-1", "tx-123", "receipt-data")
	if err != nil {
		fmt.Printf("VerifyReceipt (expected error with test data): %v\n", err)
	}

	payments, err := client.Game.PaymentHistory(ctx, gameID)
	if err != nil {
		fmt.Printf("Payment history error: %v\n", err)
	} else {
		fmt.Printf("Found %d payments\n", len(payments))
	}

	// ============================================================
	// 8. Analytics
	// ============================================================
	fmt.Println("\n=== Analytics ===")
	props, _ := structpb.NewStruct(map[string]interface{}{
		"level": 5,
		"score": 1200,
	})
	err = client.Game.TrackEvents(ctx, gameID, []*gamev1.TrackEvent{
		{
			EventName:  "level_complete",
			Properties: props,
			SessionId:  "session-abc",
			Platform:   "ios",
			AppVersion: "1.2.0",
		},
		{
			EventName:  "item_purchase",
			Platform:   "ios",
			AppVersion: "1.2.0",
		},
	})
	if err != nil {
		fmt.Printf("TrackEvents error: %v\n", err)
	} else {
		fmt.Println("Analytics events sent successfully")
	}

	// ============================================================
	// 9. Mail
	// ============================================================
	fmt.Println("\n=== Mail ===")
	mails, err := client.Game.ListMailbox(ctx, gameID)
	if err != nil {
		fmt.Printf("ListMailbox error: %v\n", err)
	} else {
		fmt.Printf("Found %d mails\n", len(mails))
		for _, m := range mails {
			fmt.Printf("  - %s: %s\n", m.Title, m.SenderType)
		}
		if len(mails) > 0 {
			if err := client.Game.ReadMail(ctx, gameID, mails[0].Id); err != nil {
				fmt.Printf("  ReadMail error: %v\n", err)
			}
			if claimed, err := client.Game.ClaimMail(ctx, gameID, mails[0].Id); err != nil {
				fmt.Printf("  ClaimMail error: %v\n", err)
			} else {
				fmt.Printf("  Claimed mail: %s\n", claimed.Title)
			}
		}
	}

	// ============================================================
	// 10. Coupon
	// ============================================================
	fmt.Println("\n=== Coupon ===")
	couponResp, err := client.Game.RedeemCoupon(ctx, gameID, "WELCOME2025")
	if err != nil {
		fmt.Printf("RedeemCoupon error (expected if invalid): %v\n", err)
	} else {
		fmt.Printf("Coupon redeemed! ID: %s, Rewards: %d\n", couponResp.CouponId, len(couponResp.Rewards))
	}

	// ============================================================
	// 11. Leaderboard
	// ============================================================
	fmt.Println("\n=== Leaderboard ===")
	leaderboardID := "weekly-score"

	scoreResp, err := client.Game.SubmitScore(ctx, gameID, leaderboardID, 9500.0)
	if err != nil {
		fmt.Printf("SubmitScore error: %v\n", err)
	} else {
		fmt.Printf("Score submitted! Rank: %d\n", scoreResp.Rank)
	}

	rankings, err := client.Game.GetRankings(ctx, gameID, leaderboardID, 10, 0)
	if err != nil {
		fmt.Printf("GetRankings error: %v\n", err)
	} else {
		fmt.Printf("Top %d rankings (total: %d)\n", len(rankings.Entries), rankings.Total)
		for _, entry := range rankings.Entries {
			fmt.Printf("  #%d - User: %s, Score: %.0f\n", entry.Rank, entry.UserId, entry.Score)
		}
	}

	myRank, err := client.Game.GetMyRank(ctx, gameID, leaderboardID)
	if err != nil {
		fmt.Printf("GetMyRank error: %v\n", err)
	} else {
		fmt.Printf("My rank: #%d (score: %.0f)\n", myRank.Rank, myRank.Score)
	}

	// ============================================================
	// 12. Remote Config
	// ============================================================
	fmt.Println("\n=== Remote Config ===")
	configs, err := client.Game.GetClientConfigs(ctx, gameID)
	if err != nil {
		fmt.Printf("GetClientConfigs error: %v\n", err)
	} else {
		fmt.Printf("Config version: %s, %d entries\n", configs.Version, len(configs.Configs))
		for _, c := range configs.Configs {
			fmt.Printf("  %s = %v (%s)\n", c.Key, c.Value, c.ValueType)
		}
	}

	// ============================================================
	// 13. Error Handling Patterns
	// ============================================================
	fmt.Println("\n=== Error Handling ===")
	_, err = client.Game.ListActiveBanners(ctx, "invalid-game-id", "")
	if err != nil {
		if gpErr, ok := err.(*gameplatformsdk.GamePlatformError); ok {
			fmt.Printf("GamePlatformError:\n")
			fmt.Printf("  ErrorCode:  %s\n", gpErr.ErrorCode)
			fmt.Printf("  Message:    %s\n", gpErr.Message)
			fmt.Printf("  GRPCCode:   %s\n", gpErr.GRPCCode)
			fmt.Printf("  Retryable:  %v\n", gpErr.IsRetryable())
			fmt.Printf("  AuthError:  %v\n", gpErr.IsAuthError())
		}
	}

	// ============================================================
	// 14. Logout
	// ============================================================
	fmt.Println("\n=== Logout ===")
	if err := client.Auth.Logout(ctx); err != nil {
		log.Fatalf("Logout failed: %v", err)
	}
	fmt.Println("Logged out successfully")
}
