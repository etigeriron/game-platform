import {
  List,
  Datagrid,
  TextField,
  DateField,
  EditButton,
  Create,
  Edit,
  SimpleForm,
  TextInput,
  SelectInput,
  DateTimeInput,
  Show,
  SimpleShowLayout,
  required,
} from "react-admin";

const statusChoices = [
  { id: "scheduled", name: "예약됨" },
  { id: "active", name: "진행중" },
  { id: "ended", name: "완료" },
];

export const MaintenanceList = () => (
  <List>
    <Datagrid rowClick="show">
      <TextField source="title.ko" label="제목 (한국어)" />
      <TextField source="status" label="상태" />
      <DateField source="start_at" label="시작일" showTime />
      <DateField source="end_at" label="종료일" showTime />
      <EditButton />
    </Datagrid>
  </List>
);

export const MaintenanceCreate = () => (
  <Create redirect="list">
    <SimpleForm>
      <TextInput source="title.ko" label="제목 (한국어)" validate={required()} fullWidth />
      <TextInput source="title.en" label="제목 (영어)" fullWidth />
      <TextInput source="message.ko" label="메시지 (한국어)" validate={required()} multiline rows={3} fullWidth />
      <TextInput source="message.en" label="메시지 (영어)" multiline rows={3} fullWidth />
      <DateTimeInput source="start_at" label="시작일" validate={required()} />
      <DateTimeInput source="end_at" label="종료일" validate={required()} />
    </SimpleForm>
  </Create>
);

export const MaintenanceEdit = () => (
  <Edit redirect="list">
    <SimpleForm>
      <TextInput source="title.ko" label="제목 (한국어)" fullWidth />
      <TextInput source="title.en" label="제목 (영어)" fullWidth />
      <TextInput source="message.ko" label="메시지 (한국어)" multiline rows={3} fullWidth />
      <TextInput source="message.en" label="메시지 (영어)" multiline rows={3} fullWidth />
      <SelectInput source="status" label="상태" choices={statusChoices} />
      <DateTimeInput source="start_at" label="시작일" />
      <DateTimeInput source="end_at" label="종료일" />
    </SimpleForm>
  </Edit>
);

export const MaintenanceShow = () => (
  <Show>
    <SimpleShowLayout>
      <TextField source="id" label="ID" />
      <TextField source="title.ko" label="제목 (한국어)" />
      <TextField source="title.en" label="제목 (영어)" />
      <TextField source="message.ko" label="메시지 (한국어)" />
      <TextField source="message.en" label="메시지 (영어)" />
      <TextField source="status" label="상태" />
      <DateField source="start_at" label="시작일" showTime />
      <DateField source="end_at" label="종료일" showTime />
      <DateField source="created_at" label="생성일" showTime />
    </SimpleShowLayout>
  </Show>
);
