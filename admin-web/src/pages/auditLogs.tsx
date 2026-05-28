import {
  List,
  Datagrid,
  TextField,
  DateField,
  NumberField,
  Show,
  SimpleShowLayout,
  TextInput,
  FunctionField,
} from "react-admin";
import { JsonField } from "../components/JsonField";
import { Chip } from "@mui/material";

const auditLogFilters = [
  <TextInput key="search" source="search" label="관리자 검색 (이름/이메일)" alwaysOn resettable />,
];

// HTTP 메서드에 색상 매핑
const methodColor = (method: string | undefined): "success" | "warning" | "error" | "info" | "default" => {
  switch (method) {
    case "POST": return "success";
    case "PATCH":
    case "PUT": return "warning";
    case "DELETE": return "error";
    default: return "default";
  }
};

export const AuditLogList = () => (
  <List
    sort={{ field: "created_at", order: "DESC" }}
    filters={auditLogFilters}
  >
    <Datagrid rowClick="show" bulkActionButtons={false}>
      <TextField source="admin_name" label="관리자명" />
      <TextField source="admin_email" label="이메일" />
      <TextField source="action" label="작업" />
      <TextField source="resource_type" label="리소스 타입" />
      <TextField source="resource_id" label="리소스 ID" />
      <FunctionField
        label="HTTP"
        render={(record: { http_method?: string }) =>
          record.http_method ? (
            <Chip
              label={record.http_method}
              size="small"
              color={methodColor(record.http_method)}
              variant="outlined"
            />
          ) : null
        }
      />
      <NumberField source="status_code" label="상태 코드" />
      <TextField source="ip_address" label="IP 주소" />
      <DateField source="created_at" label="일시" showTime />
    </Datagrid>
  </List>
);

export const AuditLogShow = () => (
  <Show>
    <SimpleShowLayout>
      <TextField source="id" label="ID" />
      <TextField source="admin_id" label="관리자 ID" />
      <TextField source="admin_name" label="관리자명" />
      <TextField source="admin_email" label="관리자 이메일" />
      <TextField source="action" label="작업" />
      <TextField source="resource_type" label="리소스 타입" />
      <TextField source="resource_id" label="리소스 ID" />
      <TextField source="http_method" label="HTTP 메서드" />
      <TextField source="request_path" label="요청 경로" />
      <NumberField source="status_code" label="상태 코드" />
      <JsonField source="details" label="상세 내용" />
      <TextField source="ip_address" label="IP 주소" />
      <DateField source="created_at" label="일시" showTime />
    </SimpleShowLayout>
  </Show>
);
