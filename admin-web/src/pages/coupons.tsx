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

const couponTypeChoices = [
  { id: "single", name: "일회용" },
  { id: "multi", name: "다회용" },
];

const statusChoices = [
  { id: "active", name: "Active" },
  { id: "inactive", name: "Inactive" },
  { id: "expired", name: "Expired" },
  { id: "deleted", name: "Deleted" },
];

export const CouponList = () => (
  <List>
    <Datagrid rowClick="show">
      <TextField source="code" label="쿠폰 코드" />
      <TextField source="coupon_type" label="타입" />
      <TextField source="status" label="상태" />
      <NumberField source="max_uses" label="최대 사용" />
      <NumberField source="current_uses" label="사용됨" />
      <DateField source="start_at" label="시작일" showTime />
      <DateField source="end_at" label="종료일" showTime />
      <EditButton />
      <DeleteButton />
    </Datagrid>
  </List>
);

export const CouponCreate = () => (
  <Create redirect="list">
    <SimpleForm>
      <TextInput source="code" label="쿠폰 코드" validate={required()} fullWidth />
      <SelectInput source="coupon_type" label="쿠폰 타입" choices={couponTypeChoices} validate={required()} />
      <JsonInput source="rewards" label="보상 설정 (JSON) - [{type, item_id, amount}]" />
      <NumberInput source="max_uses" label="최대 사용 횟수 (0 = 무제한)" defaultValue={1} />
      <JsonInput source="conditions" label="사용 조건 (JSON)" />
      <DateTimeInput source="start_at" label="시작일" validate={required()} />
      <DateTimeInput source="end_at" label="종료일" validate={required()} />
    </SimpleForm>
  </Create>
);

export const CouponEdit = () => (
  <Edit redirect="list">
    <SimpleForm>
      <TextInput source="code" label="쿠폰 코드" disabled fullWidth />
      <SelectInput source="status" label="상태" choices={statusChoices} />
      <JsonInput source="rewards" label="보상 설정 (JSON)" />
      <NumberInput source="max_uses" label="최대 사용 횟수" />
      <JsonInput source="conditions" label="사용 조건 (JSON)" />
      <DateTimeInput source="start_at" label="시작일" />
      <DateTimeInput source="end_at" label="종료일" />
    </SimpleForm>
  </Edit>
);

export const CouponShow = () => (
  <Show>
    <SimpleShowLayout>
      <TextField source="id" label="ID" />
      <TextField source="code" label="쿠폰 코드" />
      <TextField source="coupon_type" label="쿠폰 타입" />
      <TextField source="status" label="상태" />
      <JsonField source="rewards" label="보상 설정" />
      <NumberField source="max_uses" label="최대 사용 횟수" />
      <NumberField source="current_uses" label="현재 사용 횟수" />
      <JsonField source="conditions" label="사용 조건" />
      <DateField source="start_at" label="시작일" showTime />
      <DateField source="end_at" label="종료일" showTime />
      <DateField source="created_at" label="생성일" showTime />
      <DateField source="updated_at" label="수정일" showTime />
    </SimpleShowLayout>
  </Show>
);
