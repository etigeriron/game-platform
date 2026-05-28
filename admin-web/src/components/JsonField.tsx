import { useRecordContext, useInput } from "react-admin";
import { TextField as MuiTextField, Typography, Box } from "@mui/material";

// JSON 표시 필드
export const JsonField = ({ source, label }: { source: string; label?: string }) => {
  const record = useRecordContext();
  if (!record || !record[source]) return null;

  return (
    <Box sx={{ my: 1 }}>
      {label && (
        <Typography variant="caption" color="text.secondary">
          {label}
        </Typography>
      )}
      <pre
        style={{
          backgroundColor: "#f5f5f5",
          padding: "8px",
          borderRadius: "4px",
          overflow: "auto",
          maxHeight: "200px",
          fontSize: "12px",
        }}
      >
        {JSON.stringify(record[source], null, 2)}
      </pre>
    </Box>
  );
};

// JSON 입력 필드
export const JsonInput = ({
  source,
  label,
}: {
  source: string;
  label?: string;
}) => {
  const {
    field,
    fieldState: { error },
  } = useInput({
    source,
    validate: (value) => {
      if (!value || value === "") return undefined;
      try {
        if (typeof value === "string") JSON.parse(value);
        return undefined;
      } catch {
        return "올바른 JSON 형식이 아닙니다";
      }
    },
  });

  const displayValue =
    typeof field.value === "object"
      ? JSON.stringify(field.value, null, 2)
      : field.value || "";

  return (
    <MuiTextField
      label={label}
      multiline
      rows={4}
      fullWidth
      value={displayValue}
      onChange={(e) => {
        const val = e.target.value;
        try {
          field.onChange(JSON.parse(val));
        } catch {
          field.onChange(val);
        }
      }}
      error={!!error}
      helperText={error?.message}
      sx={{ mb: 1 }}
    />
  );
};
