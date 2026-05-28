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
  Show,
  SimpleShowLayout,
  required,
} from "react-admin";

const statusChoices = [
  { id: "active", name: "Active" },
  { id: "inactive", name: "Inactive" },
  { id: "maintenance", name: "Maintenance" },
];

export const GameList = () => (
  <List>
    <Datagrid rowClick="show">
      <TextField source="name" label="게임명" />
      <TextField source="package_name" label="패키지명" />
      <TextField source="status" label="상태" />
      <DateField source="created_at" label="생성일" showTime />
      <EditButton />
    </Datagrid>
  </List>
);

export const GameCreate = () => (
  <Create redirect="list">
    <SimpleForm>
      <TextInput source="name" label="게임명" validate={required()} />
      <TextInput source="package_name" label="패키지명" validate={required()} />
    </SimpleForm>
  </Create>
);

export const GameEdit = () => (
  <Edit redirect="list">
    <SimpleForm>
      <TextInput source="name" label="게임명" />
      <TextInput source="package_name" label="패키지명" />
      <SelectInput source="status" label="상태" choices={statusChoices} />
    </SimpleForm>
  </Edit>
);

export const GameShow = () => (
  <Show>
    <SimpleShowLayout>
      <TextField source="id" label="ID" />
      <TextField source="name" label="게임명" />
      <TextField source="package_name" label="패키지명" />
      <TextField source="api_key" label="API Key" />
      <TextField source="api_secret" label="API Secret" />
      <TextField source="status" label="상태" />
      <DateField source="created_at" label="생성일" showTime />
      <DateField source="updated_at" label="수정일" showTime />
    </SimpleShowLayout>
  </Show>
);
