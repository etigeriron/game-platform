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
  SelectInput,
  Show,
  SimpleShowLayout,
  required,
  email,
  minLength,
} from "react-admin";

const roleChoices = [
  { id: "super_admin", name: "Super Admin" },
  { id: "admin", name: "Admin" },
  { id: "operator", name: "Operator" },
  { id: "viewer", name: "Viewer" },
];

const statusChoices = [
  { id: "active", name: "Active" },
  { id: "inactive", name: "Inactive" },
];

export const AdminList = () => (
  <List>
    <Datagrid rowClick="show">
      <TextField source="name" label="이름" />
      <TextField source="email" label="이메일" />
      <TextField source="role" label="역할" />
      <TextField source="status" label="상태" />
      <DateField source="created_at" label="생성일" showTime />
      <EditButton />
      <DeleteButton />
    </Datagrid>
  </List>
);

export const AdminCreate = () => (
  <Create redirect="list">
    <SimpleForm>
      <TextInput source="email" label="이메일" validate={[required(), email()]} />
      <TextInput source="password" label="비밀번호" type="password" validate={[required(), minLength(8)]} />
      <TextInput source="name" label="이름" validate={required()} />
      <SelectInput source="role" label="역할" choices={roleChoices} validate={required()} />
    </SimpleForm>
  </Create>
);

export const AdminEdit = () => (
  <Edit redirect="list">
    <SimpleForm>
      <TextInput source="name" label="이름" />
      <SelectInput source="role" label="역할" choices={roleChoices} />
      <SelectInput source="status" label="상태" choices={statusChoices} />
      <TextInput source="password" label="새 비밀번호 (변경 시)" type="password" />
    </SimpleForm>
  </Edit>
);

export const AdminShow = () => (
  <Show>
    <SimpleShowLayout>
      <TextField source="id" label="ID" />
      <TextField source="name" label="이름" />
      <TextField source="email" label="이메일" />
      <TextField source="role" label="역할" />
      <TextField source="status" label="상태" />
      <DateField source="created_at" label="생성일" showTime />
      <DateField source="updated_at" label="수정일" showTime />
    </SimpleShowLayout>
  </Show>
);
