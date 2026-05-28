import { useEffect } from "react";
import {
  Select,
  MenuItem,
  Box,
  CircularProgress,
  Typography,
} from "@mui/material";
import { useQueryClient } from "@tanstack/react-query";
import { useGame } from "../providers/gameContext";
import type { Game } from "../types";

const API_URL = import.meta.env.VITE_API_URL || "http://localhost:51311";

// 게임 변경 시 캐시를 무효화할 리소스 목록
const gameResources = [
  "banners", "events", "maintenances", "versions",
  "push-templates", "push-schedules", "products", "payments",
];

const GameSelector = () => {
  const { selectedGame, games, setSelectedGame, setGames, loading, setLoading } =
    useGame();
  const queryClient = useQueryClient();

  useEffect(() => {
    const fetchGames = async () => {
      const token = localStorage.getItem("token");
      if (!token) return;

      try {
        const response = await fetch(`${API_URL}/v1/admin/games`, {
          headers: { Authorization: `Bearer ${token}` },
        });
        if (response.ok) {
          const result = await response.json();
          const gameList: Game[] = result.data || [];
          setGames(gameList);
          if (gameList.length > 0 && !selectedGame) {
            const savedId = localStorage.getItem("selectedGameId");
            const found = savedId
              ? gameList.find((g) => g.id === savedId)
              : null;
            setSelectedGame(found || gameList[0]);
          }
        }
      } catch (e) {
        console.error("게임 목록 로딩 실패:", e);
      } finally {
        setLoading(false);
      }
    };

    fetchGames();
  }, []); // eslint-disable-line react-hooks/exhaustive-deps

  if (loading) {
    return (
      <Box sx={{ display: "flex", alignItems: "center", px: 2 }}>
        <CircularProgress size={20} />
      </Box>
    );
  }

  if (games.length === 0) {
    return (
      <Box sx={{ px: 2 }}>
        <Typography variant="body2" color="text.secondary">
          게임 없음
        </Typography>
      </Box>
    );
  }

  return (
    <Select
      size="small"
      value={selectedGame?.id || ""}
      displayEmpty
      onChange={(e) => {
        const game = games.find((g) => g.id === e.target.value);
        if (game) {
          setSelectedGame(game);
          // 게임별 리소스 캐시 무효화 → 자동 리페치
          gameResources.forEach((resource) => {
            queryClient.invalidateQueries({ queryKey: [resource] });
          });
        }
      }}
      sx={{
        minWidth: 200,
        mx: 2,
        backgroundColor: "rgba(255,255,255,0.1)",
        color: "inherit",
        "& .MuiSelect-icon": { color: "inherit" },
        "& .MuiOutlinedInput-notchedOutline": { borderColor: "rgba(0,0,0,0.12)" },
      }}
      renderValue={(value) => {
        const game = games.find((g) => g.id === value);
        return game ? game.name : "게임 선택";
      }}
    >
      {games.map((game) => (
        <MenuItem key={game.id} value={game.id}>
          {game.name}
        </MenuItem>
      ))}
    </Select>
  );
};

export default GameSelector;
