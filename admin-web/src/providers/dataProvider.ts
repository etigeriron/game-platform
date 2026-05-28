import type { DataProvider } from "react-admin";
import { fetchUtils } from "react-admin";

const API_URL = import.meta.env.VITE_API_URL || "http://localhost:51311";

const httpClient = (url: string, options: fetchUtils.Options = {}) => {
  const token = localStorage.getItem("token");
  const headers = new Headers(options.headers);
  if (token) {
    headers.set("Authorization", `Bearer ${token}`);
  }
  return fetchUtils.fetchJson(url, { ...options, headers });
};

// 현재 선택된 게임 ID를 가져온다
const getGameId = (): string => {
  return localStorage.getItem("selectedGameId") || "";
};

// 리소스별 API URL 매핑
const getResourceUrl = (resource: string, id?: string): string => {
  const gameId = getGameId();
  const base = `${API_URL}/v1/admin`;

  const resourceMap: Record<string, string> = {
    admins: `${base}/admins`,
    games: `${base}/games`,
    "audit-logs": `${base}/audit-logs`,
    banners: `${base}/games/${gameId}/banners`,
    events: `${base}/games/${gameId}/events`,
    maintenances: `${base}/games/${gameId}/maintenances`,
    versions: `${base}/games/${gameId}/versions`,
    "push-templates": `${base}/games/${gameId}/push/templates`,
    "push-schedules": `${base}/games/${gameId}/push/schedules`,
    products: `${base}/games/${gameId}/products`,
    payments: `${base}/games/${gameId}/payments`,
    mails: `${base}/games/${gameId}/mails`,
    coupons: `${base}/games/${gameId}/coupons`,
    leaderboards: `${base}/games/${gameId}/leaderboards`,
    configs: `${base}/games/${gameId}/configs`,
  };

  const url = resourceMap[resource] || `${base}/${resource}`;
  return id ? `${url}/${id}` : url;
};

// 날짜 필드 키 목록
const dateFields = ["start_at", "end_at", "scheduled_at", "verified_at", "expires_at", "season_start", "season_end"];

// 데이터 내 날짜 문자열을 ISO 8601로 변환
const convertDates = (data: Record<string, unknown>): Record<string, unknown> => {
  const converted = { ...data };
  for (const key of dateFields) {
    if (converted[key] && typeof converted[key] === "string") {
      const d = new Date(converted[key] as string);
      if (!isNaN(d.getTime())) {
        converted[key] = d.toISOString();
      }
    }
  }
  return converted;
};

const dataProvider: DataProvider = {
  getList: async (resource, params) => {
    const { page, perPage } = params.pagination || { page: 1, perPage: 25 };
    const { field, order } = params.sort || { field: "id", order: "ASC" };

    const query: Record<string, string> = {};
    if (params.filter) {
      Object.entries(params.filter).forEach(([key, value]) => {
        if (value !== undefined && value !== null && value !== "") {
          query[key] = String(value);
        }
      });
    }

    const url = getResourceUrl(resource);
    const queryString = new URLSearchParams(query).toString();
    const fullUrl = queryString ? `${url}?${queryString}` : url;

    const { json } = await httpClient(fullUrl);

    let data = json.data || [];
    if (!Array.isArray(data)) {
      data = [data];
    }

    // 클라이언트 사이드 정렬
    data.sort((a: Record<string, unknown>, b: Record<string, unknown>) => {
      const aVal = a[field];
      const bVal = b[field];
      if (aVal === bVal) return 0;
      const result = aVal! > bVal! ? 1 : -1;
      return order === "ASC" ? result : -result;
    });

    // 클라이언트 사이드 페이지네이션
    const start = (page - 1) * perPage;
    const paginatedData = data.slice(start, start + perPage);

    return {
      data: paginatedData,
      total: data.length,
    };
  },

  getOne: async (resource, params) => {
    const url = getResourceUrl(resource, String(params.id));
    const { json } = await httpClient(url);
    return { data: json.data };
  },

  create: async (resource, params) => {
    const url = getResourceUrl(resource);
    const { json } = await httpClient(url, {
      method: "POST",
      body: JSON.stringify(convertDates(params.data)),
    });
    return { data: json.data };
  },

  update: async (resource, params) => {
    const url = getResourceUrl(resource, String(params.id));
    const { json } = await httpClient(url, {
      method: "PATCH",
      body: JSON.stringify(convertDates(params.data)),
    });
    return { data: json.data };
  },

  delete: async (resource, params) => {
    const url = getResourceUrl(resource, String(params.id));
    await httpClient(url, { method: "DELETE" });
    return { data: { id: params.id, ...params.previousData } as never };
  },

  updateMany: async (resource, params) => {
    await Promise.all(
      params.ids.map((id) =>
        httpClient(getResourceUrl(resource, String(id)), {
          method: "PATCH",
          body: JSON.stringify(params.data),
        })
      )
    );
    return { data: params.ids };
  },

  deleteMany: async (resource, params) => {
    await Promise.all(
      params.ids.map((id) =>
        httpClient(getResourceUrl(resource, String(id)), { method: "DELETE" })
      )
    );
    return { data: params.ids };
  },

  getMany: async (resource, params) => {
    const results = await Promise.all(
      params.ids.map(async (id) => {
        try {
          const url = getResourceUrl(resource, String(id));
          const { json } = await httpClient(url);
          return json.data;
        } catch {
          return null;
        }
      })
    );
    return { data: results.filter(Boolean) };
  },

  getManyReference: async (resource, params) => {
    const { page, perPage } = params.pagination || { page: 1, perPage: 25 };
    const url = getResourceUrl(resource);
    const query: Record<string, string> = {
      [params.target]: String(params.id),
    };
    const queryString = new URLSearchParams(query).toString();
    const fullUrl = queryString ? `${url}?${queryString}` : url;

    const { json } = await httpClient(fullUrl);
    let data = json.data || [];
    if (!Array.isArray(data)) data = [data];

    const start = (page - 1) * perPage;
    const paginatedData = data.slice(start, start + perPage);

    return {
      data: paginatedData,
      total: data.length,
    };
  },

  // 푸시 발송 등 커스텀 액션용
  sendPush: async (gameId: string, data: Record<string, unknown>) => {
    const url = `${API_URL}/v1/admin/games/${gameId}/push/send`;
    const { json } = await httpClient(url, {
      method: "POST",
      body: JSON.stringify(data),
    });
    return json;
  },

  // 환불 처리
  refundPayment: async (
    gameId: string,
    paymentId: string,
    reason: string
  ) => {
    const url = `${API_URL}/v1/admin/games/${gameId}/payments/${paymentId}/refund`;
    const { json } = await httpClient(url, {
      method: "POST",
      body: JSON.stringify({ reason }),
    });
    return json;
  },

  // --- 통계 API ---

  getStatsOverview: async (gameId: string, startDate?: string, endDate?: string) => {
    const params = new URLSearchParams();
    if (startDate) params.set("start_date", startDate);
    if (endDate) params.set("end_date", endDate);
    const qs = params.toString();
    const url = `${API_URL}/v1/admin/games/${gameId}/stats/overview${qs ? `?${qs}` : ""}`;
    const { json } = await httpClient(url);
    return json.data;
  },

  getStatsRetention: async (gameId: string, startDate?: string, endDate?: string) => {
    const params = new URLSearchParams();
    if (startDate) params.set("start_date", startDate);
    if (endDate) params.set("end_date", endDate);
    const qs = params.toString();
    const url = `${API_URL}/v1/admin/games/${gameId}/stats/retention${qs ? `?${qs}` : ""}`;
    const { json } = await httpClient(url);
    return json.data;
  },

  getStatsRevenue: async (gameId: string, startDate?: string, endDate?: string) => {
    const params = new URLSearchParams();
    if (startDate) params.set("start_date", startDate);
    if (endDate) params.set("end_date", endDate);
    const qs = params.toString();
    const url = `${API_URL}/v1/admin/games/${gameId}/stats/revenue${qs ? `?${qs}` : ""}`;
    const { json } = await httpClient(url);
    return json.data;
  },

  getStatsEvents: async (gameId: string, startDate?: string, endDate?: string) => {
    const params = new URLSearchParams();
    if (startDate) params.set("start_date", startDate);
    if (endDate) params.set("end_date", endDate);
    const qs = params.toString();
    const url = `${API_URL}/v1/admin/games/${gameId}/stats/events${qs ? `?${qs}` : ""}`;
    const { json } = await httpClient(url);
    return json.data;
  },

  // 리더보드 초기화
  resetLeaderboard: async (gameId: string, leaderboardId: string) => {
    const url = `${API_URL}/v1/admin/games/${gameId}/leaderboards/${leaderboardId}/reset`;
    const { json } = await httpClient(url, { method: "POST" });
    return json;
  },
};

export default dataProvider;
