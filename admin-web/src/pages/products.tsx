import {
  List,
  Datagrid,
  TextField,
  DateField,
  NumberField,
  BooleanField,
  EditButton,
  Create,
  Edit,
  SimpleForm,
  TextInput,
  SelectInput,
  NumberInput,
  BooleanInput,
  Show,
  SimpleShowLayout,
  required,
} from "react-admin";
import { JsonInput, JsonField } from "../components/JsonField";

const productTypeChoices = [
  { id: "consumable", name: "소모품" },
  { id: "non_consumable", name: "비소모품" },
  { id: "subscription", name: "구독" },
];

export const ProductList = () => (
  <List>
    <Datagrid rowClick="show">
      <TextField source="name" label="상품명" />
      <TextField source="product_type" label="타입" />
      <TextField source="store_product_id" label="스토어 상품 ID" />
      <NumberField source="price" label="가격" />
      <TextField source="currency" label="통화" />
      <BooleanField source="is_active" label="활성" />
      <NumberField source="sort_order" label="정렬" />
      <EditButton />
    </Datagrid>
  </List>
);

export const ProductCreate = () => (
  <Create redirect="list">
    <SimpleForm>
      <TextInput source="name" label="상품명" validate={required()} />
      <TextInput source="description" label="설명" multiline rows={2} fullWidth />
      <SelectInput source="product_type" label="상품 타입" choices={productTypeChoices} validate={required()} />
      <TextInput source="store_product_id" label="스토어 상품 ID" validate={required()} />
      <NumberInput source="price" label="가격" validate={required()} />
      <TextInput source="currency" label="통화" defaultValue="KRW" />
      <JsonInput source="rewards" label="보상 설정 (JSON)" />
      <NumberInput source="sort_order" label="정렬 순서" defaultValue={0} />
    </SimpleForm>
  </Create>
);

export const ProductEdit = () => (
  <Edit redirect="list">
    <SimpleForm>
      <TextInput source="name" label="상품명" />
      <TextInput source="description" label="설명" multiline rows={2} fullWidth />
      <SelectInput source="product_type" label="상품 타입" choices={productTypeChoices} />
      <TextInput source="store_product_id" label="스토어 상품 ID" />
      <NumberInput source="price" label="가격" />
      <TextInput source="currency" label="통화" />
      <JsonInput source="rewards" label="보상 설정 (JSON)" />
      <BooleanInput source="is_active" label="활성" />
      <NumberInput source="sort_order" label="정렬 순서" />
    </SimpleForm>
  </Edit>
);

export const ProductShow = () => (
  <Show>
    <SimpleShowLayout>
      <TextField source="id" label="ID" />
      <TextField source="name" label="상품명" />
      <TextField source="description" label="설명" />
      <TextField source="product_type" label="상품 타입" />
      <TextField source="store_product_id" label="스토어 상품 ID" />
      <NumberField source="price" label="가격" />
      <TextField source="currency" label="통화" />
      <JsonField source="rewards" label="보상 설정" />
      <BooleanField source="is_active" label="활성" />
      <NumberField source="sort_order" label="정렬 순서" />
      <DateField source="created_at" label="생성일" showTime />
      <DateField source="updated_at" label="수정일" showTime />
    </SimpleShowLayout>
  </Show>
);
