import {
  List,
  Datagrid,
  TextField,
  NumberField,
  DateField,
  EditButton,
  DeleteButton,
  Create,
  Edit,
  SimpleForm,
  TextInput,
  SelectInput,
  Show,
  SimpleShowLayout,
  required,
  FunctionField,
} from "react-admin";
import { JsonInput, JsonField } from "../components/JsonField";

const valueTypeChoices = [
  { id: "string", name: "String" },
  { id: "number", name: "Number" },
  { id: "boolean", name: "Boolean" },
  { id: "json", name: "JSON" },
];

const statusChoices = [
  { id: "active", name: "Active" },
  { id: "inactive", name: "Inactive" },
];

export const RemoteConfigList = () => (
  <List>
    <Datagrid rowClick="show">
      <TextField source="key" label="키" />
      <FunctionField
        label="값"
        render={(record: Record<string, unknown>) => {
          const val = record?.value;
          if (typeof val === "object") return JSON.stringify(val);
          return String(val ?? "");
        }}
      />
      <TextField source="value_type" label="타입" />
      <NumberField source="version" label="버전" />
      <TextField source="status" label="상태" />
      <DateField source="updated_at" label="수정일" showTime />
      <EditButton />
      <DeleteButton />
    </Datagrid>
  </List>
);

export const RemoteConfigCreate = () => (
  <Create redirect="list">
    <SimpleForm>
      <TextInput source="key" label="설정 키" validate={required()} fullWidth />
      <SelectInput source="value_type" label="값 타입" choices={valueTypeChoices} validate={required()} />
      <JsonInput source="value" label="설정 값 (JSON 형식으로 입력)" />
      <TextInput source="description" label="설명" multiline fullWidth />
      <JsonInput source="conditions" label="조건부 배포 조건 (JSON)" />
    </SimpleForm>
  </Create>
);

export const RemoteConfigEdit = () => (
  <Edit redirect="list">
    <SimpleForm>
      <TextInput source="key" label="설정 키" disabled fullWidth />
      <SelectInput source="value_type" label="값 타입" choices={valueTypeChoices} />
      <JsonInput source="value" label="설정 값 (JSON)" />
      <TextInput source="description" label="설명" multiline fullWidth />
      <SelectInput source="status" label="상태" choices={statusChoices} />
      <JsonInput source="conditions" label="조건부 배포 조건 (JSON)" />
    </SimpleForm>
  </Edit>
);

export const RemoteConfigShow = () => (
  <Show>
    <SimpleShowLayout>
      <TextField source="id" label="ID" />
      <TextField source="key" label="설정 키" />
      <JsonField source="value" label="설정 값" />
      <TextField source="value_type" label="값 타입" />
      <TextField source="description" label="설명" />
      <NumberField source="version" label="버전" />
      <TextField source="status" label="상태" />
      <JsonField source="conditions" label="조건부 배포 조건" />
      <DateField source="created_at" label="생성일" showTime />
      <DateField source="updated_at" label="수정일" showTime />
    </SimpleShowLayout>
  </Show>
);
