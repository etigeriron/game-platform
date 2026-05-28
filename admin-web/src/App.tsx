import { Admin, Resource } from "react-admin";
import {
  People as PeopleIcon,
  SportsEsports as GameIcon,
  ViewCarousel as BannerIcon,
  Campaign as EventIcon,
  Notifications as PushIcon,
  Schedule as ScheduleIcon,
  ShoppingCart as ProductIcon,
  Payment as PaymentIcon,
  Build as MaintenanceIcon,
  History as AuditLogIcon,
  BarChart as StatsIcon,
  Mail as MailIcon,
  ConfirmationNumber as CouponIcon,
  Leaderboard as LeaderboardIcon,
  Settings as ConfigIcon,
} from "@mui/icons-material";

import authProvider from "./providers/authProvider";
import dataProvider from "./providers/dataProvider";
import { GameProvider } from "./providers/gameContext";
import CustomLayout from "./components/CustomLayout";
import Dashboard from "./pages/Dashboard";
import { lightTheme, darkTheme } from "./theme";

import { AdminList, AdminCreate, AdminEdit, AdminShow } from "./pages/admins";
import { GameList, GameCreate, GameEdit, GameShow } from "./pages/games";
import { BannerList, BannerCreate, BannerEdit, BannerShow } from "./pages/banners";
import { EventList, EventCreate, EventEdit, EventShow } from "./pages/events";
import { PushTemplateList, PushTemplateCreate, PushTemplateEdit, PushTemplateShow } from "./pages/pushTemplates";
import { PushScheduleList, PushScheduleCreate, PushScheduleShow } from "./pages/pushSchedules";
import { ProductList, ProductCreate, ProductEdit, ProductShow } from "./pages/products";
import { PaymentList, PaymentShow } from "./pages/payments";
import { MaintenanceList, MaintenanceCreate, MaintenanceEdit, MaintenanceShow } from "./pages/maintenances";
import { AuditLogList, AuditLogShow } from "./pages/auditLogs";
import Statistics from "./pages/Statistics";
import { MailList, MailCreate, MailShow } from "./pages/mails";
import { CouponList, CouponCreate, CouponEdit, CouponShow } from "./pages/coupons";
import { LeaderboardList, LeaderboardCreate, LeaderboardEdit, LeaderboardShow } from "./pages/leaderboards";
import { RemoteConfigList, RemoteConfigCreate, RemoteConfigEdit, RemoteConfigShow } from "./pages/remoteConfigs";

const App = () => (
  <GameProvider>
    <Admin
      authProvider={authProvider}
      dataProvider={dataProvider}
      layout={CustomLayout}
      dashboard={Dashboard}
      theme={lightTheme}
      darkTheme={darkTheme}
      title="Game Platform Admin"
    >
      {/* 관리자 관리 */}
      <Resource
        name="admins"
        list={AdminList}
        create={AdminCreate}
        edit={AdminEdit}
        show={AdminShow}
        icon={PeopleIcon}
        options={{ label: "관리자" }}
      />

      {/* 게임 관리 */}
      <Resource
        name="games"
        list={GameList}
        create={GameCreate}
        edit={GameEdit}
        show={GameShow}
        icon={GameIcon}
        options={{ label: "게임" }}
      />

      {/* 배너 관리 */}
      <Resource
        name="banners"
        list={BannerList}
        create={BannerCreate}
        edit={BannerEdit}
        show={BannerShow}
        icon={BannerIcon}
        options={{ label: "배너" }}
      />

      {/* 이벤트 관리 */}
      <Resource
        name="events"
        list={EventList}
        create={EventCreate}
        edit={EventEdit}
        show={EventShow}
        icon={EventIcon}
        options={{ label: "이벤트" }}
      />

      {/* 푸시 템플릿 */}
      <Resource
        name="push-templates"
        list={PushTemplateList}
        create={PushTemplateCreate}
        edit={PushTemplateEdit}
        show={PushTemplateShow}
        icon={PushIcon}
        options={{ label: "푸시 템플릿" }}
      />

      {/* 푸시 스케줄 */}
      <Resource
        name="push-schedules"
        list={PushScheduleList}
        create={PushScheduleCreate}
        show={PushScheduleShow}
        icon={ScheduleIcon}
        options={{ label: "푸시 스케줄" }}
      />

      {/* 상품 관리 */}
      <Resource
        name="products"
        list={ProductList}
        create={ProductCreate}
        edit={ProductEdit}
        show={ProductShow}
        icon={ProductIcon}
        options={{ label: "상품" }}
      />

      {/* 결제 이력 */}
      <Resource
        name="payments"
        list={PaymentList}
        show={PaymentShow}
        icon={PaymentIcon}
        options={{ label: "결제" }}
      />

      {/* 우편 관리 */}
      <Resource
        name="mails"
        list={MailList}
        create={MailCreate}
        show={MailShow}
        icon={MailIcon}
        options={{ label: "우편" }}
      />

      {/* 쿠폰 관리 */}
      <Resource
        name="coupons"
        list={CouponList}
        create={CouponCreate}
        edit={CouponEdit}
        show={CouponShow}
        icon={CouponIcon}
        options={{ label: "쿠폰" }}
      />

      {/* 리더보드 관리 */}
      <Resource
        name="leaderboards"
        list={LeaderboardList}
        create={LeaderboardCreate}
        edit={LeaderboardEdit}
        show={LeaderboardShow}
        icon={LeaderboardIcon}
        options={{ label: "리더보드" }}
      />

      {/* 원격 설정 관리 */}
      <Resource
        name="configs"
        list={RemoteConfigList}
        create={RemoteConfigCreate}
        edit={RemoteConfigEdit}
        show={RemoteConfigShow}
        icon={ConfigIcon}
        options={{ label: "원격 설정" }}
      />

      {/* 통계 */}
      <Resource
        name="statistics"
        list={Statistics}
        icon={StatsIcon}
        options={{ label: "통계" }}
      />

      {/* 점검 관리 */}
      <Resource
        name="maintenances"
        list={MaintenanceList}
        create={MaintenanceCreate}
        edit={MaintenanceEdit}
        show={MaintenanceShow}
        icon={MaintenanceIcon}
        options={{ label: "점검" }}
      />

      {/* 감사 로그 */}
      <Resource
        name="audit-logs"
        list={AuditLogList}
        show={AuditLogShow}
        icon={AuditLogIcon}
        options={{ label: "감사 로그" }}
      />
    </Admin>
  </GameProvider>
);

export default App;
