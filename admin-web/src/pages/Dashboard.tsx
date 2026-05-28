import { useState, useEffect } from "react";
import { Card, CardContent, Typography, Grid, Box, Chip, Avatar } from "@mui/material";
import {
  SportsEsports as GameIcon,
  People as PeopleIcon,
  AttachMoney as MoneyIcon,
  TrendingUp as TrendingUpIcon,
} from "@mui/icons-material";
import {
  AreaChart,
  Area,
  XAxis,
  YAxis,
  CartesianGrid,
  Tooltip,
  ResponsiveContainer,
} from "recharts";
import { useGame } from "../providers/gameContext";
import { Title } from "react-admin";
import dataProvider from "../providers/dataProvider";
import type { StatsOverviewResponse } from "../types";

const StatCard = ({
  title,
  value,
  icon,
  color,
  bgColor,
  sub,
}: {
  title: string;
  value: string;
  icon: React.ReactNode;
  color: string;
  bgColor: string;
  sub?: string;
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
          sx={{
            bgcolor: bgColor,
            color: color,
            width: 44,
            height: 44,
            borderRadius: "12px",
          }}
          variant="rounded"
        >
          {icon}
        </Avatar>
      </Box>
      {sub && (
        <Box sx={{ display: "flex", alignItems: "center", mt: 1.5, gap: 0.5 }}>
          <TrendingUpIcon sx={{ fontSize: 16, color: "success.main" }} />
          <Typography variant="body2" color="text.secondary">
            {sub}
          </Typography>
        </Box>
      )}
    </CardContent>
  </Card>
);

const Dashboard = () => {
  const { games, selectedGame, gameVersion } = useGame();
  const [overview, setOverview] = useState<StatsOverviewResponse | null>(null);

  useEffect(() => {
    if (!selectedGame) return;
    const dp = dataProvider as Record<string, unknown>;
    const end = new Date().toISOString().slice(0, 10);
    const start = new Date(Date.now() - 14 * 86400000).toISOString().slice(0, 10);

    (dp.getStatsOverview as (g: string, s: string, e: string) => Promise<StatsOverviewResponse>)(
      selectedGame.id, start, end
    )
      .then(setOverview)
      .catch(() => setOverview(null));
  }, [selectedGame, gameVersion]);

  const summary = overview?.summary;
  const daily = overview?.daily || [];

  return (
    <Box>
      <Title title="대시보드" />

      <Box sx={{ mb: 3 }}>
        <Typography variant="h5" sx={{ fontWeight: 600, mb: 0.5 }}>
          대시보드
        </Typography>
        {selectedGame && (
          <Typography variant="body2" color="text.secondary">
            현재 게임: <Chip label={selectedGame.name} size="small" color="primary" variant="filled" sx={{ ml: 0.5, height: 24 }} />
          </Typography>
        )}
      </Box>

      <Grid container spacing={3} sx={{ mb: 4 }}>
        <Grid size={{ xs: 12, sm: 6, md: 3 }}>
          <StatCard
            title="등록된 게임"
            value={String(games.length)}
            icon={<GameIcon sx={{ fontSize: 24 }} />}
            color="#1677ff"
            bgColor="#e6f4ff"
          />
        </Grid>
        <Grid size={{ xs: 12, sm: 6, md: 3 }}>
          <StatCard
            title="DAU (오늘)"
            value={summary ? String(summary.dau) : "-"}
            icon={<PeopleIcon sx={{ fontSize: 24 }} />}
            color="#52c41a"
            bgColor="#f6ffed"
            sub={summary ? `MAU: ${summary.mau}` : undefined}
          />
        </Grid>
        <Grid size={{ xs: 12, sm: 6, md: 3 }}>
          <StatCard
            title="신규 유저"
            value={summary ? String(summary.new_users) : "-"}
            icon={<TrendingUpIcon sx={{ fontSize: 24 }} />}
            color="#faad14"
            bgColor="#fffbe6"
          />
        </Grid>
        <Grid size={{ xs: 12, sm: 6, md: 3 }}>
          <StatCard
            title="매출 (오늘)"
            value={summary ? `$${summary.total_revenue.toFixed(0)}` : "-"}
            icon={<MoneyIcon sx={{ fontSize: 24 }} />}
            color="#722ed1"
            bgColor="#f9f0ff"
            sub={summary ? `ARPU: $${summary.arpu.toFixed(2)}` : undefined}
          />
        </Grid>
      </Grid>

      {/* DAU 미니 차트 */}
      {daily.length > 0 && (
        <Card sx={{ mb: 4 }}>
          <CardContent>
            <Typography variant="h6" sx={{ fontWeight: 600, mb: 2, fontSize: "0.875rem" }}>
              최근 14일 DAU
            </Typography>
            <ResponsiveContainer width="100%" height={200}>
              <AreaChart data={daily}>
                <CartesianGrid strokeDasharray="3 3" stroke="#f0f0f0" />
                <XAxis dataKey="date" tick={{ fontSize: 11 }} tickFormatter={(v) => v.slice(5)} />
                <YAxis tick={{ fontSize: 11 }} />
                <Tooltip />
                <Area
                  type="monotone"
                  dataKey="dau"
                  stroke="#1677ff"
                  fill="rgba(22, 119, 255, 0.1)"
                  strokeWidth={2}
                  name="DAU"
                />
              </AreaChart>
            </ResponsiveContainer>
          </CardContent>
        </Card>
      )}

      <Typography variant="h6" sx={{ fontWeight: 600, mb: 2 }}>
        게임 목록
      </Typography>
      <Grid container spacing={2}>
        {games.map((game) => (
          <Grid size={{ xs: 12, sm: 6, md: 4 }} key={game.id}>
            <Card
              sx={{
                cursor: "pointer",
                transition: "all 0.2s ease-in-out",
                border: selectedGame?.id === game.id ? "2px solid" : "1px solid",
                borderColor: selectedGame?.id === game.id ? "primary.main" : "divider",
                "&:hover": {
                  transform: "translateY(-2px)",
                  boxShadow: "0px 4px 20px rgba(32, 40, 45, 0.12)",
                },
              }}
            >
              <CardContent sx={{ p: "20px 24px !important" }}>
                <Box sx={{ display: "flex", alignItems: "center", gap: 1.5, mb: 1 }}>
                  <Avatar
                    variant="rounded"
                    sx={{
                      bgcolor: selectedGame?.id === game.id ? "#e6f4ff" : "#f5f5f5",
                      color: selectedGame?.id === game.id ? "primary.main" : "text.secondary",
                      width: 40,
                      height: 40,
                      borderRadius: "10px",
                      fontWeight: 700,
                      fontSize: "0.875rem",
                    }}
                  >
                    {game.name.charAt(0)}
                  </Avatar>
                  <Box>
                    <Typography variant="subtitle1" sx={{ fontWeight: 600, lineHeight: 1.3 }}>
                      {game.name}
                    </Typography>
                    <Typography variant="body2" color="text.secondary">
                      {game.package_name}
                    </Typography>
                  </Box>
                </Box>
                <Box sx={{ display: "flex", justifyContent: "space-between", alignItems: "center", mt: 1.5 }}>
                  <Chip
                    label={game.status}
                    size="small"
                    color={game.status === "active" ? "success" : "default"}
                    sx={{ height: 22, fontSize: "0.7rem" }}
                  />
                  {selectedGame?.id === game.id && (
                    <Chip label="선택됨" size="small" color="primary" variant="outlined" sx={{ height: 22, fontSize: "0.7rem" }} />
                  )}
                </Box>
              </CardContent>
            </Card>
          </Grid>
        ))}
      </Grid>
    </Box>
  );
};

export default Dashboard;
