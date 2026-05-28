import {
  List,
  Datagrid,
  TextField,
  DateField,
  Create,
  SimpleForm,
  TextInput,
  SelectInput,
  DateTimeInput,
  Show,
  SimpleShowLayout,
  required,
} from "react-admin";
import { JsonInput, JsonField } from "../components/JsonField";

const senderTypeChoices = [
  { id: "system", name: "시스템" },
  { id: "admin", name: "관리자" },
];

const targetTypeChoices = [
  { id: "all", name: "전체 발송" },
  { id: "segment", name: "세그먼트" },
  { id: "user", name: "특정 유저" },
];

export const MailList = () => (
  <List>
    <Datagrid rowClick="show">
      <TextField source="title" label="제목" />
      <TextField source="sender_type" label="발송자" />
      <TextField source="target_type" label="대상" />
      <DateField source="expires_at" label="만료일" showTime />
      <DateField source="created_at" label="발송일" showTime />
    </Datagrid>
  </List>
);

export const MailCreate = () => (
  <Create redirect="list">
    <SimpleForm>
      <SelectInput source="sender_type" label="발송자 타입" choices={senderTypeChoices} defaultValue="admin" />
      <SelectInput source="target_type" label="발송 대상" choices={targetTypeChoices} validate={required()} />
      <JsonInput source="target_value" label='대상 값 (JSON) - user: {"user_ids": [...]}' />
      <TextInput source="title" label="제목" validate={required()} fullWidth />
      <TextInput source="body" label="내용" validate={required()} multiline rows={4} fullWidth />
      <JsonInput source="attachments" label="첨부 보상 (JSON) - [{type, item_id, amount}]" />
      <DateTimeInput source="expires_at" label="만료일 (비워두면 무제한)" />
    </SimpleForm>
  </Create>
);

export const MailShow = () => (
  <Show>
    <SimpleShowLayout>
      <TextField source="id" label="ID" />
      <TextField source="title" label="제목" />
      <TextField source="body" label="내용" />
      <TextField source="sender_type" label="발송자 타입" />
      <TextField source="target_type" label="발송 대상" />
      <JsonField source="target_value" label="대상 값" />
      <JsonField source="attachments" label="첨부 보상" />
      <DateField source="expires_at" label="만료일" showTime />
      <DateField source="created_at" label="발송일" showTime />
    </SimpleShowLayout>
  </Show>
);
