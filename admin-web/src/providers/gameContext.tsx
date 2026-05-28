import { createContext, useContext, useState, useEffect, useCallback, type ReactNode } from "react";
import type { Game } from "../types";

interface GameContextType {
  selectedGame: Game | null;
  games: Game[];
  setSelectedGame: (game: Game) => void;
  setGames: (games: Game[]) => void;
  loading: boolean;
  setLoading: (loading: boolean) => void;
  gameVersion: number;
}

const GameContext = createContext<GameContextType>({
  selectedGame: null,
  games: [],
  setSelectedGame: () => {},
  setGames: () => {},
  loading: true,
  setLoading: () => {},
  gameVersion: 0,
});

export const useGame = () => useContext(GameContext);

export const GameProvider = ({ children }: { children: ReactNode }) => {
  const [selectedGame, setSelectedGameState] = useState<Game | null>(null);
  const [games, setGames] = useState<Game[]>([]);
  const [loading, setLoading] = useState(true);
  const [gameVersion, setGameVersion] = useState(0);

  useEffect(() => {
    const savedId = localStorage.getItem("selectedGameId");
    if (savedId && games.length > 0) {
      const found = games.find((g) => g.id === savedId);
      if (found) setSelectedGameState(found);
    }
  }, [games]);

  const setSelectedGame = useCallback((game: Game) => {
    setSelectedGameState(game);
    localStorage.setItem("selectedGameId", game.id);
    setGameVersion((v) => v + 1);
  }, []);

  return (
    <GameContext.Provider
      value={{ selectedGame, games, setSelectedGame, setGames, loading, setLoading, gameVersion }}
    >
      {children}
    </GameContext.Provider>
  );
};
