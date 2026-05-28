import { Layout, AppBar } from "react-admin";
import type { LayoutProps, AppBarProps } from "react-admin";
import { Box, Typography } from "@mui/material";
import GameSelector from "./GameSelector";

const CustomAppBar = (props: AppBarProps) => (
  <AppBar
    {...props}
    elevation={0}
    sx={{
      "& .RaAppBar-toolbar": {
        minHeight: 56,
      },
    }}
  >
    <Box sx={{ flex: 1, display: "flex", alignItems: "center" }}>
      <Box
        sx={{
          display: "flex",
          alignItems: "center",
          gap: 1,
          mr: 3,
        }}
      >
        <Box
          sx={{
            width: 32,
            height: 32,
            borderRadius: "8px",
            background: "linear-gradient(135deg, #1677ff 0%, #0958d9 100%)",
            display: "flex",
            alignItems: "center",
            justifyContent: "center",
            color: "#fff",
            fontWeight: 700,
            fontSize: "0.875rem",
          }}
        >
          IP
        </Box>
        <Typography
          variant="h6"
          sx={{
            fontWeight: 600,
            fontSize: "1rem",
            letterSpacing: "-0.01em",
          }}
        >
          Game Platform
        </Typography>
      </Box>
      <GameSelector />
    </Box>
  </AppBar>
);

const CustomLayout = (props: LayoutProps) => (
  <Layout
    {...props}
    appBar={CustomAppBar}
    sx={{
      "& .RaLayout-content": {
        padding: "24px",
      },
      "& .RaSidebar-fixed": {
        paddingTop: "12px",
      },
    }}
  />
);

export default CustomLayout;
