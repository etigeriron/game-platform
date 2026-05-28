import { defaultTheme } from "react-admin";
import { createTheme } from "@mui/material/styles";

// Mantis 스타일 컬러 팔레트 (Ant Design 기반)
const mantisColors = {
  primary: {
    lighter: "#e6f4ff",
    light: "#69b1ff",
    main: "#1677ff",
    dark: "#0958d9",
    darker: "#003eb3",
    contrastText: "#fff",
  },
  secondary: {
    lighter: "#f0f0f0",
    light: "#bfbfbf",
    main: "#8c8c8c",
    dark: "#595959",
    darker: "#262626",
    contrastText: "#fff",
  },
  success: {
    lighter: "#f6ffed",
    light: "#95de64",
    main: "#52c41a",
    dark: "#389e0d",
    contrastText: "#fff",
  },
  warning: {
    lighter: "#fffbe6",
    light: "#ffd666",
    main: "#faad14",
    dark: "#d48806",
    contrastText: "#fff",
  },
  error: {
    lighter: "#fff2f0",
    light: "#ff7875",
    main: "#ff4d4f",
    dark: "#cf1322",
    contrastText: "#fff",
  },
  info: {
    lighter: "#e6f4ff",
    light: "#69b1ff",
    main: "#1677ff",
    dark: "#0958d9",
    contrastText: "#fff",
  },
};

export const lightTheme = createTheme({
  ...defaultTheme,
  palette: {
    mode: "light",
    primary: mantisColors.primary,
    secondary: mantisColors.secondary,
    success: mantisColors.success,
    warning: mantisColors.warning,
    error: mantisColors.error,
    info: mantisColors.info,
    background: {
      default: "#f5f5f5",
      paper: "#ffffff",
    },
    text: {
      primary: "#262626",
      secondary: "#8c8c8c",
    },
    divider: "#f0f0f0",
  },
  typography: {
    fontFamily: "'Inter', 'Public Sans', -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif",
    h1: { fontSize: "2.375rem", fontWeight: 600 },
    h2: { fontSize: "1.875rem", fontWeight: 600 },
    h3: { fontSize: "1.5rem", fontWeight: 600 },
    h4: { fontSize: "1.25rem", fontWeight: 600 },
    h5: { fontSize: "1rem", fontWeight: 600 },
    h6: { fontSize: "0.875rem", fontWeight: 400 },
    body1: { fontSize: "0.875rem" },
    body2: { fontSize: "0.75rem" },
    button: { textTransform: "none", fontWeight: 500 },
  },
  shape: {
    borderRadius: 8,
  },
  components: {
    // AppBar
    MuiAppBar: {
      styleOverrides: {
        colorSecondary: {
          backgroundColor: "#ffffff",
          color: "#262626",
          boxShadow: "0px 1px 4px rgba(0, 0, 0, 0.08)",
        },
      },
    },
    // 사이드바 (Drawer)
    MuiDrawer: {
      styleOverrides: {
        paper: {
          backgroundColor: "#ffffff",
          borderRight: "1px solid #f0f0f0",
          boxShadow: "none",
        },
      },
    },
    // 카드
    MuiCard: {
      styleOverrides: {
        root: {
          borderRadius: 12,
          boxShadow: "0px 2px 14px 0px rgba(32, 40, 45, 0.08)",
          border: "1px solid #f0f0f0",
        },
      },
    },
    MuiCardHeader: {
      styleOverrides: {
        root: {
          padding: "20px 24px",
        },
        title: {
          fontSize: "1rem",
          fontWeight: 600,
        },
      },
    },
    MuiCardContent: {
      styleOverrides: {
        root: {
          padding: "20px 24px",
        },
      },
    },
    // Paper
    MuiPaper: {
      styleOverrides: {
        root: {
          boxShadow: "0px 2px 14px 0px rgba(32, 40, 45, 0.08)",
        },
        rounded: {
          borderRadius: 12,
        },
      },
    },
    // 버튼
    MuiButton: {
      styleOverrides: {
        root: {
          borderRadius: 8,
          textTransform: "none" as const,
          fontWeight: 500,
          boxShadow: "none",
          "&:hover": {
            boxShadow: "none",
          },
        },
        containedPrimary: {
          "&:hover": {
            backgroundColor: mantisColors.primary.dark,
          },
        },
      },
    },
    MuiFab: {
      styleOverrides: {
        root: {
          boxShadow: "0px 2px 14px 0px rgba(32, 40, 45, 0.12)",
        },
      },
    },
    // 테이블
    MuiTableHead: {
      styleOverrides: {
        root: {
          backgroundColor: "#fafafa",
          "& .MuiTableCell-head": {
            fontWeight: 600,
            fontSize: "0.75rem",
            textTransform: "uppercase" as const,
            letterSpacing: "0.5px",
            color: "#8c8c8c",
            borderBottom: "1px solid #f0f0f0",
          },
        },
      },
    },
    MuiTableRow: {
      styleOverrides: {
        root: {
          "&:hover": {
            backgroundColor: "#fafafa !important",
          },
        },
      },
    },
    MuiTableCell: {
      styleOverrides: {
        root: {
          borderBottom: "1px solid #f0f0f0",
          padding: "12px 16px",
          fontSize: "0.875rem",
        },
      },
    },
    // 인풋
    MuiOutlinedInput: {
      styleOverrides: {
        root: {
          borderRadius: 8,
          "&:hover .MuiOutlinedInput-notchedOutline": {
            borderColor: mantisColors.primary.main,
          },
        },
        notchedOutline: {
          borderColor: "#d9d9d9",
        },
      },
    },
    MuiInputLabel: {
      styleOverrides: {
        root: {
          fontSize: "0.875rem",
        },
      },
    },
    // 칩
    MuiChip: {
      styleOverrides: {
        root: {
          borderRadius: 6,
          fontWeight: 500,
        },
      },
    },
    // 리스트 아이템 (사이드바 메뉴)
    MuiListItemButton: {
      styleOverrides: {
        root: {
          borderRadius: 8,
          marginBottom: 4,
          marginLeft: 8,
          marginRight: 8,
          paddingLeft: 12,
          paddingRight: 12,
          "&.Mui-selected": {
            backgroundColor: mantisColors.primary.lighter,
            color: mantisColors.primary.main,
            "&:hover": {
              backgroundColor: mantisColors.primary.lighter,
            },
            "& .MuiListItemIcon-root": {
              color: mantisColors.primary.main,
            },
          },
          "&:hover": {
            backgroundColor: "#fafafa",
          },
        },
      },
    },
    MuiListItemIcon: {
      styleOverrides: {
        root: {
          minWidth: 36,
          color: "#8c8c8c",
        },
      },
    },
    MuiListItemText: {
      styleOverrides: {
        primary: {
          fontSize: "0.875rem",
          fontWeight: 500,
        },
      },
    },
    // 툴팁
    MuiTooltip: {
      styleOverrides: {
        tooltip: {
          borderRadius: 6,
          fontSize: "0.75rem",
        },
      },
    },
    // React Admin 기본 테마 오버라이드
    RaMenuItemLink: {
      styleOverrides: {
        root: {
          borderRadius: 8,
          marginLeft: 8,
          marginRight: 8,
          paddingLeft: 12,
          "&.RaMenuItemLink-active": {
            backgroundColor: mantisColors.primary.lighter,
            color: mantisColors.primary.main,
            "& .MuiListItemIcon-root": {
              color: mantisColors.primary.main,
            },
          },
        },
      },
    },
    RaDatagrid: {
      styleOverrides: {
        root: {
          "& .RaDatagrid-headerCell": {
            backgroundColor: "#fafafa",
            fontWeight: 600,
            fontSize: "0.75rem",
            textTransform: "uppercase" as const,
            letterSpacing: "0.5px",
            color: "#8c8c8c",
          },
        },
      },
    },
  },
});

export const darkTheme = createTheme({
  ...defaultTheme,
  palette: {
    mode: "dark",
    primary: mantisColors.primary,
    secondary: {
      ...mantisColors.secondary,
      main: "#bfbfbf",
    },
    success: mantisColors.success,
    warning: mantisColors.warning,
    error: mantisColors.error,
    info: mantisColors.info,
    background: {
      default: "#141414",
      paper: "#1f1f1f",
    },
    text: {
      primary: "#e6e6e6",
      secondary: "#8c8c8c",
    },
    divider: "#303030",
  },
  typography: {
    fontFamily: "'Inter', 'Public Sans', -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif",
    h1: { fontSize: "2.375rem", fontWeight: 600 },
    h2: { fontSize: "1.875rem", fontWeight: 600 },
    h3: { fontSize: "1.5rem", fontWeight: 600 },
    h4: { fontSize: "1.25rem", fontWeight: 600 },
    h5: { fontSize: "1rem", fontWeight: 600 },
    h6: { fontSize: "0.875rem", fontWeight: 400 },
    body1: { fontSize: "0.875rem" },
    body2: { fontSize: "0.75rem" },
    button: { textTransform: "none", fontWeight: 500 },
  },
  shape: {
    borderRadius: 8,
  },
  components: {
    MuiAppBar: {
      styleOverrides: {
        colorSecondary: {
          backgroundColor: "#1f1f1f",
          color: "#e6e6e6",
          boxShadow: "0px 1px 4px rgba(0, 0, 0, 0.3)",
        },
      },
    },
    MuiDrawer: {
      styleOverrides: {
        paper: {
          backgroundColor: "#1f1f1f",
          borderRight: "1px solid #303030",
        },
      },
    },
    MuiCard: {
      styleOverrides: {
        root: {
          borderRadius: 12,
          boxShadow: "0px 2px 14px 0px rgba(0, 0, 0, 0.2)",
          border: "1px solid #303030",
          backgroundColor: "#1f1f1f",
        },
      },
    },
    MuiCardHeader: {
      styleOverrides: {
        root: { padding: "20px 24px" },
        title: { fontSize: "1rem", fontWeight: 600 },
      },
    },
    MuiCardContent: {
      styleOverrides: {
        root: { padding: "20px 24px" },
      },
    },
    MuiPaper: {
      styleOverrides: {
        root: {
          boxShadow: "0px 2px 14px 0px rgba(0, 0, 0, 0.2)",
          backgroundImage: "none",
        },
        rounded: { borderRadius: 12 },
      },
    },
    MuiButton: {
      styleOverrides: {
        root: {
          borderRadius: 8,
          textTransform: "none" as const,
          fontWeight: 500,
          boxShadow: "none",
          "&:hover": { boxShadow: "none" },
        },
      },
    },
    MuiTableHead: {
      styleOverrides: {
        root: {
          backgroundColor: "#262626",
          "& .MuiTableCell-head": {
            fontWeight: 600,
            fontSize: "0.75rem",
            textTransform: "uppercase" as const,
            letterSpacing: "0.5px",
            color: "#8c8c8c",
            borderBottom: "1px solid #303030",
          },
        },
      },
    },
    MuiTableRow: {
      styleOverrides: {
        root: {
          "&:hover": {
            backgroundColor: "#262626 !important",
          },
        },
      },
    },
    MuiTableCell: {
      styleOverrides: {
        root: {
          borderBottom: "1px solid #303030",
          padding: "12px 16px",
          fontSize: "0.875rem",
        },
      },
    },
    MuiOutlinedInput: {
      styleOverrides: {
        root: {
          borderRadius: 8,
          "&:hover .MuiOutlinedInput-notchedOutline": {
            borderColor: mantisColors.primary.main,
          },
        },
        notchedOutline: {
          borderColor: "#434343",
        },
      },
    },
    MuiChip: {
      styleOverrides: {
        root: { borderRadius: 6, fontWeight: 500 },
      },
    },
    MuiListItemButton: {
      styleOverrides: {
        root: {
          borderRadius: 8,
          marginBottom: 4,
          marginLeft: 8,
          marginRight: 8,
          "&.Mui-selected": {
            backgroundColor: "rgba(22, 119, 255, 0.15)",
            color: mantisColors.primary.light,
            "& .MuiListItemIcon-root": {
              color: mantisColors.primary.light,
            },
          },
        },
      },
    },
    MuiListItemIcon: {
      styleOverrides: {
        root: { minWidth: 36, color: "#8c8c8c" },
      },
    },
    RaMenuItemLink: {
      styleOverrides: {
        root: {
          borderRadius: 8,
          marginLeft: 8,
          marginRight: 8,
          paddingLeft: 12,
          "&.RaMenuItemLink-active": {
            backgroundColor: "rgba(22, 119, 255, 0.15)",
            color: mantisColors.primary.light,
            "& .MuiListItemIcon-root": {
              color: mantisColors.primary.light,
            },
          },
        },
      },
    },
    RaDatagrid: {
      styleOverrides: {
        root: {
          "& .RaDatagrid-headerCell": {
            backgroundColor: "#262626",
            fontWeight: 600,
            fontSize: "0.75rem",
            textTransform: "uppercase" as const,
            letterSpacing: "0.5px",
            color: "#8c8c8c",
          },
        },
      },
    },
  },
});
