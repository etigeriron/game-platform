package mapper

import (
	"time"

	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/lagneid/game-platform/internal/domain/entity"
	adminv1 "github.com/lagneid/game-platform/gen/go/admin/v1"
	authv1 "github.com/lagneid/game-platform/gen/go/auth/v1"
	gamev1 "github.com/lagneid/game-platform/gen/go/game/v1"
)

// --- Helpers ---

func ToTimestamp(t time.Time) *timestamppb.Timestamp {
	return timestamppb.New(t)
}

func ToOptionalTimestamp(t *time.Time) *timestamppb.Timestamp {
	if t == nil {
		return nil
	}
	return timestamppb.New(*t)
}

func ToStruct(m map[string]interface{}) *structpb.Struct {
	if m == nil {
		return nil
	}
	s, _ := structpb.NewStruct(m)
	return s
}

func FromStruct(s *structpb.Struct) map[string]interface{} {
	if s == nil {
		return nil
	}
	return s.AsMap()
}

func ToValue(v interface{}) *structpb.Value {
	if v == nil {
		return nil
	}
	val, _ := structpb.NewValue(v)
	return val
}

func FromValue(v *structpb.Value) interface{} {
	if v == nil {
		return nil
	}
	return v.AsInterface()
}

func ToUUID(s string) uuid.UUID {
	id, _ := uuid.Parse(s)
	return id
}

func ToStructSlice(items []map[string]interface{}) []*structpb.Struct {
	if items == nil {
		return nil
	}
	result := make([]*structpb.Struct, len(items))
	for i, m := range items {
		result[i] = ToStruct(m)
	}
	return result
}

func FromStructSlice(items []*structpb.Struct) []map[string]interface{} {
	if items == nil {
		return nil
	}
	result := make([]map[string]interface{}, len(items))
	for i, s := range items {
		result[i] = FromStruct(s)
	}
	return result
}

func uuidSliceToStrings(ids []uuid.UUID) []string {
	result := make([]string, len(ids))
	for i, id := range ids {
		result[i] = id.String()
	}
	return result
}

// --- Auth ---

func TokenPairToProto(tp *entity.TokenPair) *authv1.TokenPairResponse {
	return &authv1.TokenPairResponse{
		AccessToken:  tp.AccessToken,
		RefreshToken: tp.RefreshToken,
		ExpiresIn:    tp.ExpiresIn,
	}
}

// --- Banner ---

func BannerToProto(b *entity.Banner) *gamev1.Banner {
	return &gamev1.Banner{
		Id:         b.ID.String(),
		GameId:     b.GameID.String(),
		Title:      b.Title,
		ImageUrl:   b.ImageURL,
		LinkUrl:    b.LinkURL,
		LinkType:   string(b.LinkType),
		Position:   string(b.Position),
		Priority:   int32(b.Priority),
		IsRolling:  b.IsRolling,
		Platform:   string(b.Platform),
		StartAt:    ToTimestamp(b.StartAt),
		EndAt:      ToTimestamp(b.EndAt),
		Status:     string(b.Status),
		ClickCount: b.ClickCount,
		CreatedAt:  ToTimestamp(b.CreatedAt),
		UpdatedAt:  ToTimestamp(b.UpdatedAt),
	}
}

func BannersToProto(banners []*entity.Banner) []*gamev1.Banner {
	result := make([]*gamev1.Banner, len(banners))
	for i, b := range banners {
		result[i] = BannerToProto(b)
	}
	return result
}

// --- Event ---

func EventToProto(e *entity.Event) *gamev1.Event {
	pb := &gamev1.Event{
		Id:          e.ID.String(),
		GameId:      e.GameID.String(),
		Title:       e.Title,
		Description: e.Description,
		EventType:   string(e.EventType),
		ImageUrl:    e.ImageURL,
		Rewards:     ToStruct(e.Rewards),
		Conditions:  ToStruct(e.Conditions),
		StartAt:     ToTimestamp(e.StartAt),
		EndAt:       ToTimestamp(e.EndAt),
		Status:      string(e.Status),
		CreatedAt:   ToTimestamp(e.CreatedAt),
		UpdatedAt:   ToTimestamp(e.UpdatedAt),
	}
	if e.MaxParticipants != nil {
		v := int32(*e.MaxParticipants)
		pb.MaxParticipants = &v
	}
	return pb
}

func EventsToProto(events []*entity.Event) []*gamev1.Event {
	result := make([]*gamev1.Event, len(events))
	for i, e := range events {
		result[i] = EventToProto(e)
	}
	return result
}

func EventParticipationToProto(p *entity.EventParticipation) *gamev1.EventParticipation {
	pb := &gamev1.EventParticipation{
		Id:         p.ID.String(),
		EventId:    p.EventID.String(),
		UserId:     p.UserID.String(),
		GameId:     p.GameID.String(),
		Progress:   ToStruct(p.Progress),
		Rewarded:   p.Rewarded,
		RewardedAt: ToOptionalTimestamp(p.RewardedAt),
		CreatedAt:  ToTimestamp(p.CreatedAt),
		UpdatedAt:  ToTimestamp(p.UpdatedAt),
	}
	return pb
}

// --- Push ---

func PushTokenToProto(t *entity.PushToken) *gamev1.PushToken {
	return &gamev1.PushToken{
		Id:        t.ID.String(),
		UserId:    t.UserID.String(),
		GameId:    t.GameID.String(),
		Platform:  t.Platform,
		Token:     t.Token,
		IsActive:  t.IsActive,
		CreatedAt: ToTimestamp(t.CreatedAt),
		UpdatedAt: ToTimestamp(t.UpdatedAt),
	}
}

func PushScheduleToProto(s *entity.PushSchedule) *gamev1.PushSchedule {
	pb := &gamev1.PushSchedule{
		Id:           s.ID.String(),
		GameId:       s.GameID.String(),
		Title:        s.Title,
		Body:         s.Body,
		TargetType:   string(s.TargetType),
		TargetValue:  ToStruct(s.TargetValue),
		ScheduledAt:  ToTimestamp(s.ScheduledAt),
		SentAt:       ToOptionalTimestamp(s.SentAt),
		Status:       string(s.Status),
		TotalCount:   s.TotalCount,
		SuccessCount: s.SuccessCount,
		FailCount:    s.FailCount,
		CreatedAt:    ToTimestamp(s.CreatedAt),
		UpdatedAt:    ToTimestamp(s.UpdatedAt),
	}
	if s.TemplateID != nil {
		v := s.TemplateID.String()
		pb.TemplateId = &v
	}
	return pb
}

func PushSchedulesToProto(schedules []*entity.PushSchedule) []*gamev1.PushSchedule {
	result := make([]*gamev1.PushSchedule, len(schedules))
	for i, s := range schedules {
		result[i] = PushScheduleToProto(s)
	}
	return result
}

func PushTemplateToProto(t *entity.PushTemplate) *gamev1.PushTemplate {
	return &gamev1.PushTemplate{
		Id:        t.ID.String(),
		GameId:    t.GameID.String(),
		Name:      t.Name,
		Title:     t.Title,
		Body:      t.Body,
		Data:      ToStruct(t.Data),
		CreatedAt: ToTimestamp(t.CreatedAt),
		UpdatedAt: ToTimestamp(t.UpdatedAt),
	}
}

func PushTemplatesToProto(templates []*entity.PushTemplate) []*gamev1.PushTemplate {
	result := make([]*gamev1.PushTemplate, len(templates))
	for i, t := range templates {
		result[i] = PushTemplateToProto(t)
	}
	return result
}

// --- Product ---

func ProductToProto(p *entity.Product) *gamev1.Product {
	return &gamev1.Product{
		Id:             p.ID.String(),
		GameId:         p.GameID.String(),
		Name:           p.Name,
		Description:    p.Description,
		ProductType:    string(p.ProductType),
		StoreProductId: p.StoreProductID,
		Price:          p.Price,
		Currency:       p.Currency,
		Rewards:        ToStruct(p.Rewards),
		IsActive:       p.IsActive,
		SortOrder:      int32(p.SortOrder),
		CreatedAt:      ToTimestamp(p.CreatedAt),
		UpdatedAt:      ToTimestamp(p.UpdatedAt),
	}
}

func ProductsToProto(products []*entity.Product) []*gamev1.Product {
	result := make([]*gamev1.Product, len(products))
	for i, p := range products {
		result[i] = ProductToProto(p)
	}
	return result
}

// --- Payment ---

func PaymentToProto(p *entity.Payment) *gamev1.Payment {
	pb := &gamev1.Payment{
		Id:            p.ID.String(),
		UserId:        p.UserID.String(),
		GameId:        p.GameID.String(),
		ProductId:     p.ProductID.String(),
		Store:         string(p.Store),
		TransactionId: p.TransactionID,
		Receipt:       p.Receipt,
		Amount:        p.Amount,
		Currency:      p.Currency,
		Status:        string(p.Status),
		RefundReason:  p.RefundReason,
		VerifiedAt:    ToOptionalTimestamp(p.VerifiedAt),
		CreatedAt:     ToTimestamp(p.CreatedAt),
		UpdatedAt:     ToTimestamp(p.UpdatedAt),
	}
	return pb
}

func PaymentsToProto(payments []*entity.Payment) []*gamev1.Payment {
	result := make([]*gamev1.Payment, len(payments))
	for i, p := range payments {
		result[i] = PaymentToProto(p)
	}
	return result
}

// --- Mail ---

func MailToProto(m *entity.Mail) *gamev1.MailMessage {
	return &gamev1.MailMessage{
		Id:          m.ID.String(),
		GameId:      m.GameID.String(),
		SenderType:  string(m.SenderType),
		TargetType:  string(m.TargetType),
		TargetValue: ToStruct(m.TargetValue),
		Title:       m.Title,
		Body:        m.Body,
		Attachments: ToStructSlice(m.Attachments),
		ExpiresAt:   ToOptionalTimestamp(m.ExpiresAt),
		CreatedAt:   ToTimestamp(m.CreatedAt),
	}
}

func MailWithReceiptToProto(m *entity.MailWithReceipt) *gamev1.MailMessage {
	return &gamev1.MailMessage{
		Id:          m.ID.String(),
		GameId:      m.GameID.String(),
		SenderType:  string(m.SenderType),
		TargetType:  string(m.TargetType),
		TargetValue: ToStruct(m.TargetValue),
		Title:       m.Title,
		Body:        m.Body,
		Attachments: ToStructSlice(m.Attachments),
		ExpiresAt:   ToOptionalTimestamp(m.ExpiresAt),
		CreatedAt:   ToTimestamp(m.CreatedAt),
		ReadAt:      ToOptionalTimestamp(m.ReadAt),
		ClaimedAt:   ToOptionalTimestamp(m.ClaimedAt),
	}
}

func MailsToProto(mails []*entity.MailWithReceipt) []*gamev1.MailMessage {
	result := make([]*gamev1.MailMessage, len(mails))
	for i, m := range mails {
		result[i] = MailWithReceiptToProto(m)
	}
	return result
}

// --- Coupon ---

func CouponToProto(c *entity.Coupon) *gamev1.Coupon {
	return &gamev1.Coupon{
		Id:          c.ID.String(),
		GameId:      c.GameID.String(),
		Code:        c.Code,
		CouponType:  string(c.CouponType),
		Rewards:     ToStructSlice(c.Rewards),
		MaxUses:     int32(c.MaxUses),
		CurrentUses: int32(c.CurrentUses),
		Conditions:  ToStruct(c.Conditions),
		StartAt:     ToTimestamp(c.StartAt),
		EndAt:       ToTimestamp(c.EndAt),
		Status:      string(c.Status),
		CreatedAt:   ToTimestamp(c.CreatedAt),
		UpdatedAt:   ToTimestamp(c.UpdatedAt),
	}
}

func CouponsToProto(coupons []*entity.Coupon) []*gamev1.Coupon {
	result := make([]*gamev1.Coupon, len(coupons))
	for i, c := range coupons {
		result[i] = CouponToProto(c)
	}
	return result
}

// --- Leaderboard ---

func LeaderboardToProto(l *entity.Leaderboard) *gamev1.Leaderboard {
	return &gamev1.Leaderboard{
		Id:            l.ID.String(),
		GameId:        l.GameID.String(),
		Name:          l.Name,
		DisplayName:   l.DisplayName,
		SortOrder:     string(l.SortOrder),
		ResetSchedule: string(l.ResetSchedule),
		SeasonStart:   ToOptionalTimestamp(l.SeasonStart),
		SeasonEnd:     ToOptionalTimestamp(l.SeasonEnd),
		MaxEntries:    int32(l.MaxEntries),
		Metadata:      ToStruct(l.Metadata),
		Status:        string(l.Status),
		CreatedAt:     ToTimestamp(l.CreatedAt),
		UpdatedAt:     ToTimestamp(l.UpdatedAt),
	}
}

func LeaderboardsToProto(leaderboards []*entity.Leaderboard) []*gamev1.Leaderboard {
	result := make([]*gamev1.Leaderboard, len(leaderboards))
	for i, l := range leaderboards {
		result[i] = LeaderboardToProto(l)
	}
	return result
}

func LeaderboardEntryToProto(e *entity.LeaderboardEntry) *gamev1.LeaderboardEntry {
	return &gamev1.LeaderboardEntry{
		UserId: e.UserID,
		Score:  e.Score,
		Rank:   e.Rank,
	}
}

// --- RemoteConfig ---

func RemoteConfigToProto(r *entity.RemoteConfig) *gamev1.RemoteConfig {
	return &gamev1.RemoteConfig{
		Id:          r.ID.String(),
		GameId:      r.GameID.String(),
		Key:         r.Key,
		Value:       ToValue(r.Value),
		ValueType:   r.ValueType,
		Description: r.Description,
		Version:     int32(r.Version),
		Conditions:  ToStruct(r.Conditions),
		Status:      string(r.Status),
		CreatedAt:   ToTimestamp(r.CreatedAt),
		UpdatedAt:   ToTimestamp(r.UpdatedAt),
	}
}

func RemoteConfigsToProto(configs []*entity.RemoteConfig) []*gamev1.RemoteConfig {
	result := make([]*gamev1.RemoteConfig, len(configs))
	for i, r := range configs {
		result[i] = RemoteConfigToProto(r)
	}
	return result
}

// --- Maintenance ---

func MaintenanceToProto(m *entity.Maintenance) *gamev1.Maintenance {
	return &gamev1.Maintenance{
		Id:             m.ID.String(),
		GameId:         m.GameID.String(),
		Title:          m.Title,
		Message:        m.Message,
		StartAt:        ToTimestamp(m.StartAt),
		EndAt:          ToTimestamp(m.EndAt),
		IsEmergency:    m.IsEmergency,
		WhitelistIps:   m.WhitelistIPs,
		WhitelistUsers: m.WhitelistUsers,
		Status:         string(m.Status),
		CreatedAt:      ToTimestamp(m.CreatedAt),
		UpdatedAt:      ToTimestamp(m.UpdatedAt),
	}
}

func MaintenancesToProto(maintenances []*entity.Maintenance) []*gamev1.Maintenance {
	result := make([]*gamev1.Maintenance, len(maintenances))
	for i, m := range maintenances {
		result[i] = MaintenanceToProto(m)
	}
	return result
}

// --- AppVersion ---

func AppVersionToProto(v *entity.AppVersion) *gamev1.AppVersion {
	return &gamev1.AppVersion{
		Id:          v.ID.String(),
		GameId:      v.GameID.String(),
		Platform:    v.Platform,
		Version:     v.Version,
		MinVersion:  v.MinVersion,
		StoreUrl:    v.StoreURL,
		ReleaseNote: v.ReleaseNote,
		CreatedAt:   ToTimestamp(v.CreatedAt),
		UpdatedAt:   ToTimestamp(v.UpdatedAt),
	}
}

func AppVersionsToProto(versions []*entity.AppVersion) []*gamev1.AppVersion {
	result := make([]*gamev1.AppVersion, len(versions))
	for i, v := range versions {
		result[i] = AppVersionToProto(v)
	}
	return result
}

// --- GameInit ---

func GameInitResponseToProto(r *entity.GameInitResponse) *gamev1.GameInitResponse {
	pb := &gamev1.GameInitResponse{}
	if r.Maintenance != nil {
		pb.Maintenance = MaintenanceToProto(r.Maintenance)
	}
	if r.Version != nil {
		pb.Version = AppVersionToProto(r.Version)
	}
	if r.Settings != nil {
		if m, ok := r.Settings.(map[string]interface{}); ok {
			pb.Settings = ToStruct(m)
		}
	}
	return pb
}

// --- Admin-specific converters ---

func AdminToProto(a *entity.Admin) *adminv1.Admin {
	return &adminv1.Admin{
		Id:         a.ID.String(),
		Email:      a.Email,
		Name:       a.Name,
		Role:       string(a.Role),
		GameScopes: uuidSliceToStrings(a.GameScopes),
		Status:     string(a.Status),
		CreatedAt:  ToTimestamp(a.CreatedAt),
		UpdatedAt:  ToTimestamp(a.UpdatedAt),
	}
}

func AdminsToProto(admins []*entity.Admin) []*adminv1.Admin {
	result := make([]*adminv1.Admin, len(admins))
	for i, a := range admins {
		result[i] = AdminToProto(a)
	}
	return result
}

func GameToAdminProto(g *entity.Game) *adminv1.Game {
	return &adminv1.Game{
		Id:          g.ID.String(),
		Name:        g.Name,
		PackageName: g.PackageName,
		ApiKey:      g.APIKey,
		ApiSecret:   g.APISecret,
		Status:      string(g.Status),
		Settings:    ToStruct(g.Settings),
		CreatedAt:   ToTimestamp(g.CreatedAt),
		UpdatedAt:   ToTimestamp(g.UpdatedAt),
	}
}

func GamesToAdminProto(games []*entity.Game) []*adminv1.Game {
	result := make([]*adminv1.Game, len(games))
	for i, g := range games {
		result[i] = GameToAdminProto(g)
	}
	return result
}

func AuditLogToProto(l *entity.AuditLog) *adminv1.AuditLog {
	return &adminv1.AuditLog{
		Id:           l.ID.String(),
		AdminId:      l.AdminID.String(),
		AdminEmail:   l.AdminEmail,
		AdminName:    l.AdminName,
		Action:       l.Action,
		ResourceType: l.ResourceType,
		ResourceId:   l.ResourceID,
		Details:      ToStruct(l.Details),
		IpAddress:    l.IPAddress,
		HttpMethod:   l.HttpMethod,
		RequestPath:  l.RequestPath,
		StatusCode:   int32(l.StatusCode),
		CreatedAt:    ToTimestamp(l.CreatedAt),
	}
}

func AuditLogsToProto(logs []*entity.AuditLog) []*adminv1.AuditLog {
	result := make([]*adminv1.AuditLog, len(logs))
	for i, l := range logs {
		result[i] = AuditLogToProto(l)
	}
	return result
}

// --- Stats converters ---

func StatsOverviewToProto(r *entity.StatsOverviewResponse) *adminv1.StatsOverviewResponse {
	pb := &adminv1.StatsOverviewResponse{
		Summary: &adminv1.StatsOverviewSummary{
			GameId:       r.Summary.GameID,
			Date:         r.Summary.Date,
			Dau:          r.Summary.DAU,
			Mau:          r.Summary.MAU,
			NewUsers:     r.Summary.NewUsers,
			TotalRevenue: r.Summary.TotalRevenue,
			PayingUsers:  r.Summary.PayingUsers,
			Arpu:         r.Summary.ARPU,
			Arppu:        r.Summary.ARPPU,
		},
	}
	for _, d := range r.Daily {
		pb.Daily = append(pb.Daily, &adminv1.DailyStats{
			Date:    d.Date,
			Dau:     d.DAU,
			Revenue: d.Revenue,
		})
	}
	return pb
}

func RetentionToProto(r *entity.RetentionResponse) *adminv1.RetentionResponse {
	pb := &adminv1.RetentionResponse{}
	for _, c := range r.Cohorts {
		pb.Cohorts = append(pb.Cohorts, &adminv1.RetentionCohort{
			CohortDate: c.CohortDate,
			CohortSize: c.CohortSize,
			D1:         c.D1,
			D3:         c.D3,
			D7:         c.D7,
			D14:        c.D14,
			D30:        c.D30,
		})
	}
	return pb
}

func RevenueToProto(r *entity.RevenueResponse) *adminv1.RevenueResponse {
	pb := &adminv1.RevenueResponse{
		TotalRevenue: r.TotalRevenue,
		AvgArpu:      r.AvgARPU,
		AvgArppu:     r.AvgARPPU,
	}
	for _, d := range r.Daily {
		pb.Daily = append(pb.Daily, &adminv1.RevenueDaily{
			Date:         d.Date,
			Revenue:      d.Revenue,
			Transactions: d.Transactions,
			PayingUsers:  d.PayingUsers,
			Arpu:         d.ARPU,
			Arppu:        d.ARPPU,
		})
	}
	return pb
}

func EventStatsToProto(r *entity.EventStatsResponse) *adminv1.EventStatsResponse {
	pb := &adminv1.EventStatsResponse{}
	for _, e := range r.Events {
		pb.Events = append(pb.Events, &adminv1.EventStats{
			EventName:   e.EventName,
			TotalCount:  e.TotalCount,
			UniqueUsers: e.UniqueUsers,
		})
	}
	return pb
}

// AdminAppTokenPairToProto converts admin application token pair to proto.
func AdminAppTokenPairToProto(accessToken, refreshToken string, expiresIn int64) *adminv1.AdminTokenPair {
	return &adminv1.AdminTokenPair{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    expiresIn,
	}
}
