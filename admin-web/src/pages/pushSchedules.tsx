import {
  List,
  Datagrid,
  TextField,
  DateField,
  NumberField,
  DeleteButton,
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

const targetTypeChoices = [
  { id: "all", name: "전체 발송" },
  { id: "segment", name: "세그먼트" },
  { id: "user_list", name: "특정 유저" },
  { id: "topic", name: "토픽" },
];

export const PushScheduleList = () => (
  <List>
    <Datagrid rowClick="show">
      <TextField source="title" label="제목" />
      <TextField source="target_type" label="대상" />
      <TextField source="status" label="상태" />
      <DateField source="scheduled_at" label="예약 시간" showTime />
      <NumberField source="total_count" label="전체" />
      <NumberField source="success_count" label="성공" />
      <NumberField source="fail_count" label="실패" />
      <DeleteButton label="취소" />
    </Datagrid>
  </List>
);

export const PushScheduleCreate = () => (
  <Create redirect="list">
    <SimpleForm>
      <TextInput source="title" label="푸시 제목" validate={required()} fullWidth />
      <TextInput source="body" label="푸시 내용" validate={required()} multiline rows={3} fullWidth />
      <SelectInput source="target_type" label="발송 대상" choices={targetTypeChoices} validate={required()} />
      <JsonInput source="target_value" label="대상 값 (JSON)" />
      <DateTimeInput source="scheduled_at" label="예약 시간" validate={required()} />
    </SimpleForm>
  </Create>
);

export const PushScheduleShow = () => (
  <Show>
    <SimpleShowLayout>
      <TextField source="id" label="ID" />
      <TextField source="title" label="제목" />
      <TextField source="body" label="내용" />
      <TextField source="target_type" label="발송 대상" />
      <JsonField source="target_value" label="대상 값" />
      <TextField source="status" label="상태" />
      <DateField source="scheduled_at" label="예약 시간" showTime />
      <NumberField source="total_count" label="전체" />
      <NumberField source="success_count" label="성공" />
      <NumberField source="fail_count" label="실패" />
      <DateField source="created_at" label="생성일" showTime />
    </SimpleShowLayout>
  </Show>
);
