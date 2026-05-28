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
  ImageField,
  UrlField,
  required,
} from "react-admin";

const linkTypeChoices = [
  { id: "internal", name: "Internal" },
  { id: "external", name: "External" },
  { id: "webview", name: "Webview" },
];

const positionChoices = [
  { id: "main", name: "Main" },
  { id: "popup", name: "Popup" },
  { id: "bottom", name: "Bottom" },
];

const platformChoices = [
  { id: "all", name: "All" },
  { id: "ios", name: "iOS" },
  { id: "android", name: "Android" },
];

const statusChoices = [
  { id: "draft", name: "Draft" },
  { id: "active", name: "Active" },
  { id: "inactive", name: "Inactive" },
];

export const BannerList = () => (
  <List>
    <Datagrid rowClick="show">
      <TextField source="title" label="제목" />
      <TextField source="position" label="위치" />
      <TextField source="platform" label="플랫폼" />
      <NumberField source="priority" label="우선순위" />
      <TextField source="status" label="상태" />
      <DateField source="start_at" label="시작일" showTime />
      <DateField source="end_at" label="종료일" showTime />
      <EditButton />
      <DeleteButton />
    </Datagrid>
  </List>
);

export const BannerCreate = () => (
  <Create redirect="list">
    <SimpleForm>
      <TextInput source="title" label="제목" validate={required()} />
      <TextInput source="image_url" label="이미지 URL" validate={required()} fullWidth />
      <TextInput source="link_url" label="링크 URL" fullWidth />
      <SelectInput source="link_type" label="링크 타입" choices={linkTypeChoices} defaultValue="internal" />
      <SelectInput source="position" label="위치" choices={positionChoices} defaultValue="main" />
      <SelectInput source="platform" label="플랫폼" choices={platformChoices} defaultValue="all" />
      <NumberInput source="priority" label="우선순위" defaultValue={0} />
      <DateTimeInput source="start_at" label="시작일" validate={required()} />
      <DateTimeInput source="end_at" label="종료일" validate={required()} />
    </SimpleForm>
  </Create>
);

export const BannerEdit = () => (
  <Edit redirect="list">
    <SimpleForm>
      <TextInput source="title" label="제목" />
      <TextInput source="image_url" label="이미지 URL" fullWidth />
      <TextInput source="link_url" label="링크 URL" fullWidth />
      <SelectInput source="link_type" label="링크 타입" choices={linkTypeChoices} />
      <SelectInput source="position" label="위치" choices={positionChoices} />
      <SelectInput source="platform" label="플랫폼" choices={platformChoices} />
      <NumberInput source="priority" label="우선순위" />
      <SelectInput source="status" label="상태" choices={statusChoices} />
      <DateTimeInput source="start_at" label="시작일" />
      <DateTimeInput source="end_at" label="종료일" />
    </SimpleForm>
  </Edit>
);

export const BannerShow = () => (
  <Show>
    <SimpleShowLayout>
      <TextField source="id" label="ID" />
      <TextField source="title" label="제목" />
      <ImageField source="image_url" label="이미지" />
      <UrlField source="link_url" label="링크 URL" />
      <TextField source="link_type" label="링크 타입" />
      <TextField source="position" label="위치" />
      <TextField source="platform" label="플랫폼" />
      <NumberField source="priority" label="우선순위" />
      <TextField source="status" label="상태" />
      <DateField source="start_at" label="시작일" showTime />
      <DateField source="end_at" label="종료일" showTime />
      <DateField source="created_at" label="생성일" showTime />
    </SimpleShowLayout>
  </Show>
);
