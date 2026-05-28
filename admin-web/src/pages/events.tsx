import {
  List,
  Datagrid,
  TextField,
  DateField,
  NumberField,
  EditButton,
  DeleteButton,
  Create,
  Edit,
  SimpleForm,
  TextInput,
  SelectInput,
  NumberInput,
  DateTimeInput,
  Show,
  SimpleShowLayout,
  required,
} from "react-admin";
import { JsonInput, JsonField } from "../components/JsonField";

const typeChoices = [
  { id: "attendance", name: "출석체크" },
  { id: "mission", name: "미션" },
  { id: "collect", name: "수집" },
  { id: "custom", name: "커스텀" },
];

const statusChoices = [
  { id: "draft", name: "Draft" },
  { id: "active", name: "Active" },
  { id: "ended", name: "Ended" },
  { id: "inactive", name: "Inactive" },
];

export const EventList = () => (
  <List>
    <Datagrid rowClick="show">
      <TextField source="title" label="제목" />
      <TextField source="event_type" label="타입" />
      <TextField source="status" label="상태" />
      <NumberField source="max_participants" label="최대 참여수" />
      <DateField source="start_at" label="시작일" showTime />
      <DateField source="end_at" label="종료일" showTime />
      <EditButton />
      <DeleteButton />
    </Datagrid>
  </List>
);

export const EventCreate = () => (
  <Create redirect="list">
    <SimpleForm>
      <TextInput source="title" label="제목" validate={required()} fullWidth />
      <TextInput source="description" label="설명" multiline rows={3} fullWidth />
      <SelectInput source="event_type" label="이벤트 타입" choices={typeChoices} validate={required()} />
      <NumberInput source="max_participants" label="최대 참여수 (0 = 무제한)" />
      <JsonInput source="rewards" label="보상 설정 (JSON)" />
      <JsonInput source="conditions" label="참여 조건 (JSON)" />
      <DateTimeInput source="start_at" label="시작일" validate={required()} />
      <DateTimeInput source="end_at" label="종료일" validate={required()} />
    </SimpleForm>
  </Create>
);

export const EventEdit = () => (
  <Edit redirect="list">
    <SimpleForm>
      <TextInput source="title" label="제목" fullWidth />
      <TextInput source="description" label="설명" multiline rows={3} fullWidth />
      <SelectInput source="event_type" label="이벤트 타입" choices={typeChoices} />
      <SelectInput source="status" label="상태" choices={statusChoices} />
      <NumberInput source="max_participants" label="최대 참여수" />
      <JsonInput source="rewards" label="보상 설정 (JSON)" />
      <JsonInput source="conditions" label="참여 조건 (JSON)" />
      <DateTimeInput source="start_at" label="시작일" />
      <DateTimeInput source="end_at" label="종료일" />
    </SimpleForm>
  </Edit>
);

export const EventShow = () => (
  <Show>
    <SimpleShowLayout>
      <TextField source="id" label="ID" />
      <TextField source="title" label="제목" />
      <TextField source="description" label="설명" />
      <TextField source="event_type" label="이벤트 타입" />
      <TextField source="status" label="상태" />
      <NumberField source="max_participants" label="최대 참여수" />
      <JsonField source="rewards" label="보상 설정" />
      <JsonField source="conditions" label="참여 조건" />
      <DateField source="start_at" label="시작일" showTime />
      <DateField source="end_at" label="종료일" showTime />
      <DateField source="created_at" label="생성일" showTime />
    </SimpleShowLayout>
  </Show>
);
