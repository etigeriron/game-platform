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
  useRecordContext,
  Button,
  useNotify,
  useRefresh,
} from "react-admin";
import { JsonInput, JsonField } from "../components/JsonField";
import RestartAltIcon from "@mui/icons-material/RestartAlt";
import { useGame } from "../providers/gameContext";
import dataProvider from "../providers/dataProvider";

const sortOrderChoices = [
  { id: "desc", name: "높은 점수 우선 (DESC)" },
  { id: "asc", name: "낮은 점수 우선 (ASC)" },
];

const resetScheduleChoices = [
  { id: "none", name: "리셋 없음" },
  { id: "daily", name: "매일" },
  { id: "weekly", name: "매주" },
  { id: "monthly", name: "매월" },
  { id: "season", name: "시즌" },
];

const statusChoices = [
  { id: "active", name: "Active" },
  { id: "inactive", name: "Inactive" },
  { id: "archived", name: "Archived" },
];

const ResetButton = () => {
  const record = useRecordContext();
  const { selectedGame } = useGame();
  const notify = useNotify();
  const refresh = useRefresh();
  if (!record || !selectedGame) return null;

  const handleReset = async () => {
    if (!window.confirm("리더보드 랭킹을 초기화하시겠습니까? 이 작업은 되돌릴 수 없습니다.")) return;
    try {
      const dp = dataProvider as Record<string, unknown>;
      await (dp.resetLeaderboard as (g: string, id: string) => Promise<unknown>)(selectedGame.id, record.id as string);
      notify("리더보드 초기화 완료", { type: "success" });
      refresh();
    } catch {
      notify("초기화 실패", { type: "error" });
    }
  };

  return <Button label="초기화" onClick={handleReset}><RestartAltIcon /></Button>;
};

export const LeaderboardList = () => (
  <List>
    <Datagrid rowClick="show">
      <TextField source="name" label="이름" />
      <TextField source="display_name" label="표시 이름" />
      <TextField source="sort_order" label="정렬" />
      <TextField source="reset_schedule" label="리셋 주기" />
      <TextField source="status" label="상태" />
      <DateField source="created_at" label="생성일" showTime />
      <EditButton />
      <DeleteButton />
      <ResetButton />
    </Datagrid>
  </List>
);

export const LeaderboardCreate = () => (
  <Create redirect="list">
    <SimpleForm>
      <TextInput source="name" label="리더보드 이름 (영문, 고유)" validate={required()} fullWidth />
      <TextInput source="display_name" label="표시 이름" validate={required()} fullWidth />
      <SelectInput source="sort_order" label="정렬 방향" choices={sortOrderChoices} validate={required()} />
      <SelectInput source="reset_schedule" label="리셋 주기" choices={resetScheduleChoices} validate={required()} />
      <DateTimeInput source="season_start" label="시즌 시작일" />
      <DateTimeInput source="season_end" label="시즌 종료일" />
      <NumberInput source="max_entries" label="최대 엔트리 수 (0=무제한)" defaultValue={0} />
      <JsonInput source="metadata" label="메타데이터 (JSON)" />
    </SimpleForm>
  </Create>
);

export const LeaderboardEdit = () => (
  <Edit redirect="list">
    <SimpleForm>
      <TextInput source="name" label="이름" disabled fullWidth />
      <TextInput source="display_name" label="표시 이름" fullWidth />
      <SelectInput source="sort_order" label="정렬 방향" choices={sortOrderChoices} />
      <SelectInput source="reset_schedule" label="리셋 주기" choices={resetScheduleChoices} />
      <SelectInput source="status" label="상태" choices={statusChoices} />
      <DateTimeInput source="season_start" label="시즌 시작일" />
      <DateTimeInput source="season_end" label="시즌 종료일" />
      <NumberInput source="max_entries" label="최대 엔트리 수" />
      <JsonInput source="metadata" label="메타데이터 (JSON)" />
    </SimpleForm>
  </Edit>
);

export const LeaderboardShow = () => (
  <Show>
    <SimpleShowLayout>
      <TextField source="id" label="ID" />
      <TextField source="name" label="이름" />
      <TextField source="display_name" label="표시 이름" />
      <TextField source="sort_order" label="정렬 방향" />
      <TextField source="reset_schedule" label="리셋 주기" />
      <TextField source="status" label="상태" />
      <NumberField source="max_entries" label="최대 엔트리 수" />
      <DateField source="season_start" label="시즌 시작일" showTime />
      <DateField source="season_end" label="시즌 종료일" showTime />
      <JsonField source="metadata" label="메타데이터" />
      <DateField source="created_at" label="생성일" showTime />
      <DateField source="updated_at" label="수정일" showTime />
    </SimpleShowLayout>
  </Show>
);
