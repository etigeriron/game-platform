import {
  List,
  Datagrid,
  TextField,
  DateField,
  EditButton,
  DeleteButton,
  Create,
  Edit,
  SimpleForm,
  TextInput,
  Show,
  SimpleShowLayout,
  required,
} from "react-admin";
import { JsonInput, JsonField } from "../components/JsonField";

export const PushTemplateList = () => (
  <List>
    <Datagrid rowClick="show">
      <TextField source="name" label="템플릿 이름" />
      <TextField source="title" label="제목" />
      <TextField source="body" label="내용" />
      <DateField source="created_at" label="생성일" showTime />
      <EditButton />
      <DeleteButton />
    </Datagrid>
  </List>
);

export const PushTemplateCreate = () => (
  <Create redirect="list">
    <SimpleForm>
      <TextInput source="name" label="템플릿 이름" validate={required()} />
      <TextInput source="title" label="푸시 제목" validate={required()} fullWidth />
      <TextInput source="body" label="푸시 내용" validate={required()} multiline rows={3} fullWidth />
      <JsonInput source="data" label="추가 데이터 (JSON)" />
    </SimpleForm>
  </Create>
);

export const PushTemplateEdit = () => (
  <Edit redirect="list">
    <SimpleForm>
      <TextInput source="name" label="템플릿 이름" />
      <TextInput source="title" label="푸시 제목" fullWidth />
      <TextInput source="body" label="푸시 내용" multiline rows={3} fullWidth />
      <JsonInput source="data" label="추가 데이터 (JSON)" />
    </SimpleForm>
  </Edit>
);

export const PushTemplateShow = () => (
  <Show>
    <SimpleShowLayout>
      <TextField source="id" label="ID" />
      <TextField source="name" label="템플릿 이름" />
      <TextField source="title" label="푸시 제목" />
      <TextField source="body" label="푸시 내용" />
      <JsonField source="data" label="추가 데이터" />
      <DateField source="created_at" label="생성일" showTime />
      <DateField source="updated_at" label="수정일" showTime />
    </SimpleShowLayout>
  </Show>
);
