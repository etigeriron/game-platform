import { useState, useEffect, useCallback } from "react";
import {
  Box,
  Card,
  CardContent,
  Typography,
  Grid,
  Tabs,
  Tab,
  Table,
  TableBody,
  TableCell,
  TableContainer,
  TableHead,
  TableRow,
  TextField,
  Avatar,
  CircularProgress,
  Alert,
} from "@mui/material";
import {
  TrendingUp as TrendingUpIcon,
  People as PeopleIcon,
  AttachMoney as MoneyIcon,
  Loyalty as LoyaltyIcon,
} from "@mui/icons-material";
import {
  LineChart,
  Line,
  BarChart,
  Bar,
  XAxis,
  YAxis,
  CartesianGrid,
  Tooltip,
  ResponsiveContainer,
  Area,
  AreaChart,
} from "recharts";
import { Title } from "react-admin";
import { useGame } from "../providers/gameContext";
import dataProvider from "../providers/dataProvider";
import type {
  StatsOverviewResponse,
  RetentionResponse,
  RevenueResponse,
  EventStatsResponse,
} from "../types";

// 날짜 헬퍼: 기본 30일
const getDefaultDates = () => {
  const end = new Date();
  const start = new Date();
  start.setDate(start.getDate() - 30);
  return {
    startDate: start.toISOString().slice(0, 10),
    endDate: end.toISOString().slice(0, 10),
  };
};

const formatNumber = (n: number) =>
  n >= 1000 ? `${(n / 1000).toFixed(1)}K` : String(n);
const formatCurrency = (n: number) =>
  n >= 1000 ? `$${(n / 1000).toFixed(1)}K` : `$${n.toFixed(0)}`;

// --- Summary Card ---
const SummaryCard = ({
  title,
  value,
  icon,
  color,
  bgColor,
}: {
  title: string;
  value: string;
  icon: React.ReactNode;
  color: string;
  bgColor: string;
}) => (
  <Card sx={{ height: "100%" }}>
    <CardContent sx={{ p: "20px 24px !important" }}>
      <Box sx={{ display: "flex", justifyContent: "space-between", alignItems: "flex-start" }}>
        <Box>
          <Typography color="text.secondary" variant="body2" sx={{ mb: 0.5 }}>
            {title}
          </Typography>
          <Typography variant="h4" sx={{ fontWeight: 700, fontSize: "1.75rem" }}>
            {value}
          </Typography>
        </Box>
        <Avatar
          sx={{ bgcolor: bgColor, color, width: 44, height: 44, borderRadius: "12px" }}
          variant="rounded"
        >
          {icon}
        </Avatar>
      </Box>
    </CardContent>
  </Card>
);

// --- Tab Panel ---
const TabPanel = ({ children, value, index }: { children: React.ReactNode; value: number; index: number }) => (
  <Box sx={{ display: value === index ? "block" : "none", mt: 3 }}>{children}</Box>
);

// --- Overview Tab ---
const OverviewTab = ({ data }: { data: StatsOverviewResponse | null }) => {
  if (!data) return null;
  const { summary, daily } = data;

  return (
    <Box>
      <Grid container spacing={3} sx={{ mb: 4 }}>
        <Grid size={{ xs: 12, sm: 6, md: 3 }}>
          <SummaryCard
            title="DAU (오늘)"
            value={formatNumber(summary.dau)}
            icon={<PeopleIcon sx={{ fontSize: 24 }} />}
            color="#1677ff"
            bgColor="#e6f4ff"
          />
        </Grid>
        <Grid size={{ xs: 12, sm: 6, md: 3 }}>
          <SummaryCard
            title="MAU"
            value={formatNumber(summary.mau)}
            icon={<TrendingUpIcon sx={{ fontSize: 24 }} />}
            color="#52c41a"
            bgColor="#f6ffed"
          />
        </Grid>
        <Grid size={{ xs: 12, sm: 6, md: 3 }}>
          <SummaryCard
            title="신규 유저 (오늘)"
            value={formatNumber(summary.new_users)}
            icon={<LoyaltyIcon sx={{ fontSize: 24 }} />}
            color="#faad14"
            bgColor="#fffbe6"
          />
        </Grid>
        <Grid size={{ xs: 12, sm: 6, md: 3 }}>
          <SummaryCard
            title="매출 (오늘)"
            value={formatCurrency(summary.total_revenue)}
            icon={<MoneyIcon sx={{ fontSize: 24 }} />}
            color="#722ed1"
            bgColor="#f9f0ff"
          />
        </Grid>
      </Grid>

      <Grid container spacing={3}>
        <Grid size={{ xs: 12, md: 6 }}>
          <Card>
            <CardContent>
              <Typography variant="h6" sx={{ fontWeight: 600, mb: 2, fontSize: "0.875rem" }}>
                DAU 추이
              </Typography>
              <ResponsiveContainer width="100%" height={300}>
                <LineChart data={daily}>
                  <CartesianGrid strokeDasharray="3 3" stroke="#f0f0f0" />
                  <XAxis dataKey="date" tick={{ fontSize: 11 }} tickFormatter={(v) => v.slice(5)} />
                  <YAxis tick={{ fontSize: 11 }} />
                  <Tooltip />
                  <Line
                    type="monotone"
                    dataKey="dau"
                    stroke="#1677ff"
                    strokeWidth={2}
                    dot={false}
                    name="DAU"
                  />
                </LineChart>
              </ResponsiveContainer>
            </CardContent>
          </Card>
        </Grid>
        <Grid size={{ xs: 12, md: 6 }}>
          <Card>
            <CardContent>
              <Typography variant="h6" sx={{ fontWeight: 600, mb: 2, fontSize: "0.875rem" }}>
                매출 추이
              </Typography>
              <ResponsiveContainer width="100%" height={300}>
                <AreaChart data={daily}>
                  <CartesianGrid strokeDasharray="3 3" stroke="#f0f0f0" />
                  <XAxis dataKey="date" tick={{ fontSize: 11 }} tickFormatter={(v) => v.slice(5)} />
                  <YAxis tick={{ fontSize: 11 }} />
                  <Tooltip />
                  <Area
                    type="monotone"
                    dataKey="revenue"
                    stroke="#722ed1"
                    fill="rgba(114, 46, 209, 0.1)"
                    strokeWidth={2}
                    name="Revenue"
                  />
                </AreaChart>
              </ResponsiveContainer>
            </CardContent>
          </Card>
        </Grid>
      </Grid>
    </Box>
  );
};

// --- Retention Tab ---
const RetentionTab = ({ data }: { data: RetentionResponse | null }) => {
  if (!data) return null;
  const cohorts = data.cohorts || [];

  const getCellColor = (val: number) => {
    if (val >= 50) return "rgba(82, 196, 26, 0.2)";
    if (val >= 30) return "rgba(250, 173, 20, 0.15)";
    if (val >= 10) return "rgba(255, 77, 79, 0.1)";
    return "transparent";
  };

  return (
    <Card>
      <CardContent>
        <Typography variant="h6" sx={{ fontWeight: 600, mb: 2, fontSize: "0.875rem" }}>
          리텐션 코호트 분석
        </Typography>
        <TableContainer>
          <Table size="small">
            <TableHead>
              <TableRow>
                <TableCell>코호트 날짜</TableCell>
                <TableCell align="right">코호트 수</TableCell>
                <TableCell align="right">D1</TableCell>
                <TableCell align="right">D3</TableCell>
                <TableCell align="right">D7</TableCell>
                <TableCell align="right">D14</TableCell>
                <TableCell align="right">D30</TableCell>
              </TableRow>
            </TableHead>
            <TableBody>
              {cohorts.length === 0 ? (
                <TableRow>
                  <TableCell colSpan={7} align="center">
                    <Typography variant="body2" color="text.secondary">데이터 없음</Typography>
                  </TableCell>
                </TableRow>
              ) : (
                cohorts.map((c) => (
                  <TableRow key={c.cohort_date}>
                    <TableCell>{c.cohort_date}</TableCell>
                    <TableCell align="right">{c.cohort_size}</TableCell>
                    {[c.d1, c.d3, c.d7, c.d14, c.d30].map((val, i) => (
                      <TableCell
                        key={i}
                        align="right"
                        sx={{ backgroundColor: getCellColor(val), fontWeight: 500 }}
                      >
                        {val.toFixed(1)}%
                      </TableCell>
                    ))}
                  </TableRow>
                ))
              )}
            </TableBody>
          </Table>
        </TableContainer>
      </CardContent>
    </Card>
  );
};

// --- Revenue Tab ---
const RevenueTab = ({ data }: { data: RevenueResponse | null }) => {
  if (!data) return null;
  const daily = data.daily || [];

  return (
    <Box>
      <Grid container spacing={3} sx={{ mb: 4 }}>
        <Grid size={{ xs: 12, sm: 4 }}>
          <SummaryCard
            title="총 매출"
            value={formatCurrency(data.total_revenue)}
            icon={<MoneyIcon sx={{ fontSize: 24 }} />}
            color="#722ed1"
            bgColor="#f9f0ff"
          />
        </Grid>
        <Grid size={{ xs: 12, sm: 4 }}>
          <SummaryCard
            title="평균 ARPU"
            value={`$${data.avg_arpu.toFixed(2)}`}
            icon={<PeopleIcon sx={{ fontSize: 24 }} />}
            color="#1677ff"
            bgColor="#e6f4ff"
          />
        </Grid>
        <Grid size={{ xs: 12, sm: 4 }}>
          <SummaryCard
            title="평균 ARPPU"
            value={`$${data.avg_arppu.toFixed(2)}`}
            icon={<LoyaltyIcon sx={{ fontSize: 24 }} />}
            color="#52c41a"
            bgColor="#f6ffed"
          />
        </Grid>
      </Grid>

      <Card>
        <CardContent>
          <Typography variant="h6" sx={{ fontWeight: 600, mb: 2, fontSize: "0.875rem" }}>
            일별 매출
          </Typography>
          <ResponsiveContainer width="100%" height={350}>
            <BarChart data={daily}>
              <CartesianGrid strokeDasharray="3 3" stroke="#f0f0f0" />
              <XAxis dataKey="date" tick={{ fontSize: 11 }} tickFormatter={(v) => v.slice(5)} />
              <YAxis tick={{ fontSize: 11 }} />
              <Tooltip />
              <Bar dataKey="revenue" fill="#722ed1" radius={[4, 4, 0, 0]} name="매출" />
            </BarChart>
          </ResponsiveContainer>
        </CardContent>
      </Card>
    </Box>
  );
};

// --- Events Tab ---
const EventsTab = ({ data }: { data: EventStatsResponse | null }) => {
  if (!data) return null;
  const events = data.events || [];

  return (
    <Grid container spacing={3}>
      <Grid size={{ xs: 12, md: 6 }}>
        <Card>
          <CardContent>
            <Typography variant="h6" sx={{ fontWeight: 600, mb: 2, fontSize: "0.875rem" }}>
              이벤트별 발생 횟수
            </Typography>
            <ResponsiveContainer width="100%" height={350}>
              <BarChart data={events} layout="vertical">
                <CartesianGrid strokeDasharray="3 3" stroke="#f0f0f0" />
                <XAxis type="number" tick={{ fontSize: 11 }} />
                <YAxis dataKey="event_name" type="category" tick={{ fontSize: 11 }} width={120} />
                <Tooltip />
                <Bar dataKey="total_count" fill="#1677ff" radius={[0, 4, 4, 0]} name="총 횟수" />
              </BarChart>
            </ResponsiveContainer>
          </CardContent>
        </Card>
      </Grid>
      <Grid size={{ xs: 12, md: 6 }}>
        <Card>
          <CardContent>
            <Typography variant="h6" sx={{ fontWeight: 600, mb: 2, fontSize: "0.875rem" }}>
              이벤트별 고유 유저
            </Typography>
            <ResponsiveContainer width="100%" height={350}>
              <BarChart data={events} layout="vertical">
                <CartesianGrid strokeDasharray="3 3" stroke="#f0f0f0" />
                <XAxis type="number" tick={{ fontSize: 11 }} />
                <YAxis dataKey="event_name" type="category" tick={{ fontSize: 11 }} width={120} />
                <Tooltip />
                <Bar dataKey="unique_users" fill="#52c41a" radius={[0, 4, 4, 0]} name="고유 유저" />
              </BarChart>
            </ResponsiveContainer>
          </CardContent>
        </Card>
      </Grid>
    </Grid>
  );
};

// --- Main Statistics Component ---
const Statistics = () => {
  const { selectedGame, gameVersion } = useGame();
  const [tab, setTab] = useState(0);
  const [startDate, setStartDate] = useState(getDefaultDates().startDate);
  const [endDate, setEndDate] = useState(getDefaultDates().endDate);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const [overview, setOverview] = useState<StatsOverviewResponse | null>(null);
  const [retention, setRetention] = useState<RetentionResponse | null>(null);
  const [revenue, setRevenue] = useState<RevenueResponse | null>(null);
  const [eventStats, setEventStats] = useState<EventStatsResponse | null>(null);

  const fetchData = useCallback(async () => {
    if (!selectedGame) return;
    setLoading(true);
    setError(null);
    const dp = dataProvider as Record<string, unknown>;
    try {
      const [ov, ret, rev, ev] = await Promise.all([
        (dp.getStatsOverview as (g: string, s?: string, e?: string) => Promise<StatsOverviewResponse>)(
          selectedGame.id, startDate, endDate
        ),
        (dp.getStatsRetention as (g: string, s?: string, e?: string) => Promise<RetentionResponse>)(
          selectedGame.id, startDate, endDate
        ),
        (dp.getStatsRevenue as (g: string, s?: string, e?: string) => Promise<RevenueResponse>)(
          selectedGame.id, startDate, endDate
        ),
        (dp.getStatsEvents as (g: string, s?: string, e?: string) => Promise<EventStatsResponse>)(
          selectedGame.id, startDate, endDate
        ),
      ]);
      setOverview(ov);
      setRetention(ret);
      setRevenue(rev);
      setEventStats(ev);
    } catch (e) {
      console.error("Statistics fetch error:", e);
      setError("통계 데이터를 불러오는데 실패했습니다. 데이터가 아직 없을 수 있습니다.");
    } finally {
      setLoading(false);
    }
  }, [selectedGame, startDate, endDate]);

  useEffect(() => {
    fetchData();
  }, [fetchData, gameVersion]);

  if (!selectedGame) {
    return (
      <Box sx={{ p: 3 }}>
        <Alert severity="info">게임을 먼저 선택해주세요.</Alert>
      </Box>
    );
  }

  return (
    <Box>
      <Title title="통계" />

      <Box sx={{ display: "flex", justifyContent: "space-between", alignItems: "center", mb: 3 }}>
        <Typography variant="h5" sx={{ fontWeight: 600 }}>
          통계
        </Typography>
        <Box sx={{ display: "flex", gap: 2 }}>
          <TextField
            type="date"
            label="시작일"
            size="small"
            value={startDate}
            onChange={(e) => setStartDate(e.target.value)}
            slotProps={{ inputLabel: { shrink: true } }}
          />
          <TextField
            type="date"
            label="종료일"
            size="small"
            value={endDate}
            onChange={(e) => setEndDate(e.target.value)}
            slotProps={{ inputLabel: { shrink: true } }}
          />
        </Box>
      </Box>

      {error && (
        <Alert severity="warning" sx={{ mb: 3 }}>{error}</Alert>
      )}

      <Tabs
        value={tab}
        onChange={(_, v) => setTab(v)}
        sx={{
          mb: 1,
          "& .MuiTab-root": { textTransform: "none", fontWeight: 500, minHeight: 44 },
        }}
      >
        <Tab label="개요" />
        <Tab label="리텐션" />
        <Tab label="매출" />
        <Tab label="이벤트" />
      </Tabs>

      {loading ? (
        <Box sx={{ display: "flex", justifyContent: "center", py: 8 }}>
          <CircularProgress />
        </Box>
      ) : (
        <>
          <TabPanel value={tab} index={0}>
            <OverviewTab data={overview} />
          </TabPanel>
          <TabPanel value={tab} index={1}>
            <RetentionTab data={retention} />
          </TabPanel>
          <TabPanel value={tab} index={2}>
            <RevenueTab data={revenue} />
          </TabPanel>
          <TabPanel value={tab} index={3}>
            <EventsTab data={eventStats} />
          </TabPanel>
        </>
      )}
    </Box>
  );
};

export default Statistics;
