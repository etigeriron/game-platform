import { RpcTransport, RpcError } from "@protobuf-ts/runtime-rpc";
import { GameServiceClient } from "./generated/game/v1/game.client";
import { Banner, Event, EventParticipation, Product, Payment, TrackEvent, MailMessage } from "./generated/game/v1/game";
import { GamePlatformClient } from "./client";
import { GamePlatformError } from "./errors";
import { withRetry } from "./retry";

export class GameServiceWrapper {
  private readonly _grpc: GameServiceClient;
  private readonly _client: GamePlatformClient;

  constructor(client: GamePlatformClient, transport: RpcTransport) {
    this._client = client;
    this._grpc = new GameServiceClient(transport);
  }

  private async call<T>(fn: () => Promise<{ response: T }>): Promise<T> {
    try {
      const { response } = await withRetry(fn, this._client.retryOptions);
      return response;
    } catch (err) {
      throw err instanceof RpcError ? GamePlatformError.fromRpcError(err) : err;
    }
  }

  async gameInit(gameId: string, platform: string) {
    this._client.log(`gameInit gameId=${gameId}`);
    return this.call(() => this._grpc.gameInit({ gameId, platform }));
  }

  async listActiveBanners(gameId: string, platform = ""): Promise<Banner[]> {
    this._client.log(`listActiveBanners gameId=${gameId}`);
    const resp = await this.call(() => this._grpc.listActiveBanners({ gameId, platform }));
    return resp.banners;
  }

  async recordBannerClick(gameId: string, bannerId: string): Promise<void> {
    await this.call(() => this._grpc.recordBannerClick({ gameId, bannerId }));
  }

  async listActiveEvents(gameId: string): Promise<Event[]> {
    const resp = await this.call(() => this._grpc.listActiveEvents({ gameId }));
    return resp.events;
  }

  async participateEvent(gameId: string, eventId: string): Promise<EventParticipation> {
    const resp = await this.call(() => this._grpc.participateEvent({ gameId, eventId }));
    return resp.participation!;
  }

  async claimEventReward(gameId: string, eventId: string): Promise<EventParticipation> {
    const resp = await this.call(() => this._grpc.claimEventReward({ gameId, eventId }));
    return resp.participation!;
  }

  async listProducts(gameId: string): Promise<Product[]> {
    const resp = await this.call(() => this._grpc.listProducts({ gameId }));
    return resp.products;
  }

  async verifyReceipt(gameId: string, store: string, productId: string, transactionId: string, receipt: string): Promise<Payment> {
    return this.call(() => this._grpc.verifyReceipt({ gameId, store, productId, transactionId, receipt }));
  }

  async trackEvents(gameId: string, events: TrackEvent[]): Promise<void> {
    await this.call(() => this._grpc.trackEvents({ gameId, events }));
  }

  async redeemCoupon(gameId: string, code: string) {
    return this.call(() => this._grpc.redeemCoupon({ gameId, code }));
  }

  async submitScore(gameId: string, leaderboardId: string, score: number) {
    return this.call(() => this._grpc.submitScore({ gameId, leaderboardId, score }));
  }

  async getRankings(gameId: string, leaderboardId: string, limit = 100, offset = 0) {
    return this.call(() => this._grpc.getRankings({ gameId, leaderboardId, limit, offset }));
  }

  async getMyRank(gameId: string, leaderboardId: string) {
    return this.call(() => this._grpc.getMyRank({ gameId, leaderboardId }));
  }

  async getClientConfigs(gameId: string) {
    return this.call(() => this._grpc.getClientConfigs({ gameId }));
  }

  async registerPushToken(gameId: string, platform: string, token: string) {
    return this.call(() => this._grpc.registerPushToken({ gameId, platform, token }));
  }

  async unregisterPushToken(gameId: string): Promise<void> {
    await this.call(() => this._grpc.unregisterPushToken({ gameId }));
  }

  async paymentHistory(gameId: string): Promise<Payment[]> {
    const resp = await this.call(() => this._grpc.paymentHistory({ gameId }));
    return resp.payments;
  }

  async listMailbox(gameId: string): Promise<MailMessage[]> {
    const resp = await this.call(() => this._grpc.listMailbox({ gameId }));
    return resp.mails;
  }

  async readMail(gameId: string, mailId: string): Promise<void> {
    await this.call(() => this._grpc.readMail({ gameId, mailId }));
  }

  async claimMail(gameId: string, mailId: string): Promise<MailMessage> {
    return this.call(() => this._grpc.claimMail({ gameId, mailId }));
  }
}
